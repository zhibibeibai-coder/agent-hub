package worker

import (
	"context"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestSandboxWorkerCancelStillReleasesAcquiredSandbox(t *testing.T) {
	runtime := newParallelSandboxRuntime(1)
	started := make(chan struct{})
	h := cancelAwareSandboxHarness{started: started}
	workspace := t.TempDir()

	worker := NewSandboxWorker("sandbox-cancel", llm.NewClient(llm.Config{}), SandboxConfig{})
	worker.runtime = runtime
	worker = worker.WithLaunch(LaunchContract{
		Backend:           types.BackendSandbox,
		RequireSandbox:    true,
		WorkspaceDir:      workspace,
		ArtifactDir:       filepath.Join(workspace, "artifacts"),
		ArtifactNamespace: "cancel_node",
	}, h, harness.Env{})

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := worker.Execute(ctx, types.ExecutionSpec{
			TaskID:         "cancel-task",
			NodeID:         "cancel-node",
			Agent:          types.AgentSpec{Role: "coder"},
			Backend:        types.BackendSandbox,
			RequireSandbox: true,
		})
		done <- err
	}()

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("sandbox harness did not start")
	}
	cancel()

	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), context.Canceled.Error()) {
			t.Fatalf("expected context cancellation error, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("sandbox worker did not return after cancellation")
	}
	if runtime.releaseCount() != 1 || runtime.activeHandles() != 0 {
		t.Fatalf("cancel should release acquired sandbox handle, releases=%d active=%d events=%v", runtime.releaseCount(), runtime.activeHandles(), runtime.events())
	}
}

type cancelAwareSandboxHarness struct {
	started chan<- struct{}
	once    *sync.Once
}

func (h cancelAwareSandboxHarness) Name() string { return "cancel-aware-sandbox" }

func (h cancelAwareSandboxHarness) Run(ctx context.Context, input harness.Input, env harness.Env) (harness.Output, error) {
	if h.once != nil {
		h.once.Do(func() { close(h.started) })
	} else {
		close(h.started)
	}
	<-ctx.Done()
	return harness.Output{}, ctx.Err()
}
