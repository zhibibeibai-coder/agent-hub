package worker

import (
	"context"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/config"
	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestPoolDispatchWaitsForLaunchRequestToBecomeRunnableWorker(t *testing.T) {
	dir := t.TempDir()
	requestPath := filepath.Join(dir, "launch-requests.jsonl")
	registryPath := filepath.Join(dir, "worker-registry.json")
	now := time.Date(2026, 6, 9, 12, 0, 0, 0, time.UTC)
	pool := NewPool([]orchestrator.Worker{}, PoolConfig{
		Size:           1,
		LaunchRequests: NewJSONLWorkerLaunchRequestStore(requestPath),
		LaunchWait:     500 * time.Millisecond,
		HarnessResolver: func(role string) harness.Harness {
			return launchWaitHarness{}
		},
	})
	registry := NewRegistry(llm.NewClient(llm.Config{}), RegistryConfig{BackendPolicy: "goroutine_only"})
	lifecycle := NewWorkerLifecycleController(pool, registry)
	launcher := &registryWritingLauncher{path: registryPath, now: now}
	launchController := NewWorkerLaunchController(requestPath, 0, launcher)
	registrationController := NewFileWorkerRegistrationController(lifecycle, config.WorkerRegistrySettings{
		Path: registryPath,
		TTL:  30 * time.Second,
	}, WithWorkerRegistrationClock(func() time.Time {
		return now
	}))

	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			default:
				_ = launchController.Refresh(ctx)
				_ = registrationController.Refresh(ctx)
				time.Sleep(10 * time.Millisecond)
			}
		}
	}()

	res, err := pool.Dispatch(ctx, types.ExecutionSpec{
		TaskID:        "task-launch-wait",
		NodeID:        "code_a",
		Backend:       types.BackendGoroutine,
		Agent:         types.AgentSpec{Role: "coder"},
		ModelOverride: "lean-model",
		WorkspaceDir:  dir,
	})
	if err != nil {
		t.Fatalf("Dispatch should wait for launched worker and execute: %v", err)
	}
	if res.Output != "launched worker ran with model lean-model" || res.Backend != types.BackendGoroutine {
		t.Fatalf("expected launched worker execution result, got %#v", res)
	}
	cancel()
	wg.Wait()
	if len(launcher.requests) != 1 || launcher.requests[0].Backend != types.BackendGoroutine {
		t.Fatalf("expected one launch request consumed, got %#v", launcher.requests)
	}
	workers := pool.Workers()
	if len(workers) != 1 || !strings.HasPrefix(workers[0].Name(), "launch-") {
		t.Fatalf("expected registry-launched worker in pool, got %#v", workers)
	}
}

type launchWaitHarness struct{}

func (launchWaitHarness) Name() string { return "launch-wait-harness" }

func (launchWaitHarness) Run(ctx context.Context, input harness.Input, env harness.Env) (harness.Output, error) {
	if err := ctx.Err(); err != nil {
		return harness.Output{}, err
	}
	return harness.Output{
		Content:    "launched worker ran with model " + env.Model,
		Model:      env.Model,
		TokensUsed: 7,
	}, nil
}
