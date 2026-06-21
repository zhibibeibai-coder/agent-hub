package worker

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestPoolDispatchRunsTwoRequiredSandboxWorkersConcurrently(t *testing.T) {
	runtime := newParallelSandboxRuntime(2)
	workers := []orchestrator.Worker{
		sandboxWorkerWithRuntime("sandbox-a", runtime),
		sandboxWorkerWithRuntime("sandbox-b", runtime),
	}
	pool := NewPool(workers, PoolConfig{
		Size:     2,
		Strategy: LBRoundRobin,
		HarnessResolver: func(role string) harness.Harness {
			return parallelHarness{runtime: runtime}
		},
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		i := i
		go func() {
			workspace := t.TempDir()
			_, err := pool.Dispatch(ctx, types.ExecutionSpec{
				TaskID:            fmt.Sprintf("task-%d", i),
				NodeID:            fmt.Sprintf("node-%d", i),
				WorkspaceDir:      workspace,
				ArtifactDir:       filepath.Join(workspace, "artifacts"),
				ArtifactNamespace: fmt.Sprintf("node-%d", i),
				Agent:             types.AgentSpec{Role: "researcher"},
				Backend:           types.BackendSandbox,
				RequireSandbox:    true,
			})
			errs <- err
		}()
	}
	for i := 0; i < 2; i++ {
		if err := <-errs; err != nil {
			t.Fatalf("sandbox dispatch %d failed: %v", i, err)
		}
	}

	if runtime.peakHarnessConcurrency() != 2 {
		t.Fatalf("expected two sandbox harnesses to overlap, got peak=%d events=%v", runtime.peakHarnessConcurrency(), runtime.events())
	}
	if runtime.uniqueAcquiredHandles() != 2 {
		t.Fatalf("expected two distinct sandbox handles, got events=%v", runtime.events())
	}
	if !runtime.sawWorkers("sandbox-a", "sandbox-b") {
		t.Fatalf("expected both sandbox workers to acquire handles, got events=%v", runtime.events())
	}
	if runtime.releaseCount() != 2 {
		t.Fatalf("expected each sandbox handle to be released, got releases=%d events=%v", runtime.releaseCount(), runtime.events())
	}
	if runtime.activeHandles() != 0 {
		t.Fatalf("expected no active sandbox handles after dispatch, got %d", runtime.activeHandles())
	}
}

func sandboxWorkerWithRuntime(name string, runtime *parallelSandboxRuntime) *SandboxWorker {
	w := NewSandboxWorker(name, llm.NewClient(llm.Config{}), SandboxConfig{})
	w.runtime = namedParallelSandboxRuntime{name: name, runtime: runtime}
	return w
}

type namedParallelSandboxRuntime struct {
	name    string
	runtime *parallelSandboxRuntime
}

func (r namedParallelSandboxRuntime) Acquire(ctx context.Context) (sandboxSession, error) {
	return r.runtime.acquireForWorker(ctx, r.name)
}

func (r namedParallelSandboxRuntime) Release(handle sandboxSession) {
	r.runtime.Release(handle)
}

func (r namedParallelSandboxRuntime) HealthCheck(ctx context.Context) error { return nil }
func (r namedParallelSandboxRuntime) Stats() map[string]any                 { return nil }

type parallelSandboxRuntime struct {
	mu              sync.Mutex
	nextHandle      int
	eventsLog       []string
	acquiredHandles map[string]bool
	seenWorkers     map[string]bool
	active          map[string]bool
	releases        int
	harnessActive   int
	harnessPeak     int
	harnessStarted  int
	expectedHarness int
	allHarnessReady chan struct{}
	releasedReady   bool
}

func newParallelSandboxRuntime(expectedHarness int) *parallelSandboxRuntime {
	return &parallelSandboxRuntime{
		acquiredHandles: make(map[string]bool),
		seenWorkers:     make(map[string]bool),
		active:          make(map[string]bool),
		expectedHarness: expectedHarness,
		allHarnessReady: make(chan struct{}),
	}
}

func (r *parallelSandboxRuntime) Acquire(ctx context.Context) (sandboxSession, error) {
	return r.acquireForWorker(ctx, "unknown")
}

func (r *parallelSandboxRuntime) acquireForWorker(ctx context.Context, workerName string) (sandboxSession, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextHandle++
	id := fmt.Sprintf("sandbox-%d", r.nextHandle)
	r.acquiredHandles[id] = true
	r.seenWorkers[workerName] = true
	r.active[id] = true
	r.eventsLog = append(r.eventsLog, "acquire:"+workerName+":"+id)
	return &parallelSandboxSession{id: id, runtime: r}, nil
}

func (r *parallelSandboxRuntime) Release(handle sandboxSession) {
	session, _ := handle.(*parallelSandboxSession)
	id := "unknown"
	if session != nil {
		id = session.id
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.active, id)
	r.releases++
	r.eventsLog = append(r.eventsLog, "release:"+id)
}

func (r *parallelSandboxRuntime) HealthCheck(ctx context.Context) error { return nil }
func (r *parallelSandboxRuntime) Stats() map[string]any                 { return nil }

func (r *parallelSandboxRuntime) enterHarness(ctx context.Context, handleID string) error {
	r.mu.Lock()
	r.harnessActive++
	if r.harnessActive > r.harnessPeak {
		r.harnessPeak = r.harnessActive
	}
	r.harnessStarted++
	if r.harnessStarted == r.expectedHarness && !r.releasedReady {
		close(r.allHarnessReady)
		r.releasedReady = true
	}
	r.eventsLog = append(r.eventsLog, "harness-enter:"+handleID)
	ready := r.allHarnessReady
	r.mu.Unlock()

	select {
	case <-ready:
	case <-ctx.Done():
		return ctx.Err()
	}
	return nil
}

func (r *parallelSandboxRuntime) exitHarness(handleID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.harnessActive--
	r.eventsLog = append(r.eventsLog, "harness-exit:"+handleID)
}

func (r *parallelSandboxRuntime) peakHarnessConcurrency() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.harnessPeak
}

func (r *parallelSandboxRuntime) uniqueAcquiredHandles() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.acquiredHandles)
}

func (r *parallelSandboxRuntime) sawWorkers(names ...string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, name := range names {
		if !r.seenWorkers[name] {
			return false
		}
	}
	return true
}

func (r *parallelSandboxRuntime) releaseCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.releases
}

func (r *parallelSandboxRuntime) activeHandles() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.active)
}

func (r *parallelSandboxRuntime) events() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.eventsLog...)
}

type parallelSandboxSession struct {
	id      string
	runtime *parallelSandboxRuntime
}

func (s *parallelSandboxSession) Execute(ctx context.Context, cmd string, args []string) (string, error) {
	return "ok\n", nil
}

func (s *parallelSandboxSession) UploadWorkspace(ctx context.Context, localDir, remoteDir string) error {
	s.runtime.mu.Lock()
	defer s.runtime.mu.Unlock()
	s.runtime.eventsLog = append(s.runtime.eventsLog, "upload:"+s.id+":"+remoteDir)
	return nil
}

func (s *parallelSandboxSession) DownloadWorkspace(ctx context.Context, remoteDir, localDir string) error {
	s.runtime.mu.Lock()
	defer s.runtime.mu.Unlock()
	s.runtime.eventsLog = append(s.runtime.eventsLog, "download:"+s.id+":"+remoteDir)
	return nil
}

type parallelHarness struct {
	runtime *parallelSandboxRuntime
}

func (h parallelHarness) Name() string { return "parallel-sandbox" }

func (h parallelHarness) Run(ctx context.Context, input harness.Input, env harness.Env) (harness.Output, error) {
	handleID := "unknown"
	if runner, ok := env.CommandRunner.(sandboxCommandRunner); ok {
		if session, ok := runner.handle.(*parallelSandboxSession); ok {
			handleID = session.id
		}
	}
	if err := h.runtime.enterHarness(ctx, handleID); err != nil {
		return harness.Output{}, err
	}
	defer h.runtime.exitHarness(handleID)
	return harness.Output{Content: "parallel sandbox ok", Model: "fake", TokensUsed: 1}, nil
}
