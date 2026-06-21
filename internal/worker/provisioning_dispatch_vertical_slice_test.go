package worker

import (
	"context"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/config"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestSandboxDispatchLaunchProvisionAdmitExecuteAndRetire(t *testing.T) {
	dir := t.TempDir()
	requestPath := filepath.Join(dir, "launch-requests.jsonl")
	registryPath := filepath.Join(dir, "worker-registry.json")
	statusPath := filepath.Join(dir, "launch-status.json")
	now := time.Date(2026, 6, 11, 9, 0, 0, 0, time.UTC)

	pool := NewPool(nil, PoolConfig{
		Size:           1,
		LaunchRequests: NewJSONLWorkerLaunchRequestStore(requestPath),
		LaunchWait:     900 * time.Millisecond,
	})
	status := NewWorkerLaunchStatusStore(statusPath).WithClock(func() time.Time { return now })
	probe := &sandboxProvisionProbe{sandboxID: "sandbox-dispatch-1"}
	launcher := NewSandboxRegistryLauncher(registryPath, probe).WithClock(func() time.Time { return now })
	launchController := NewWorkerLaunchController(requestPath, 0, launcher, WithWorkerLaunchStatusStore(status))

	var built sync.Map
	var destroyed []string
	lifecycle := NewWorkerLifecycleController(pool, dynamicSandboxWorkerBuilder{built: &built}, WithWorkerDestroyFunc(func(worker orchestrator.Worker) error {
		destroyed = append(destroyed, worker.Name())
		return nil
	}))
	registrationController := NewFileWorkerRegistrationController(lifecycle, config.WorkerRegistrySettings{
		Path: registryPath,
		TTL:  30 * time.Second,
	}, WithWorkerRegistrationClock(func() time.Time { return now }), WithWorkerRegistrationLaunchStatusStore(status))

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		refreshLaunchAndRegistrationUntilDone(ctx, launchController, registrationController)
	}()

	res, err := pool.Dispatch(ctx, types.ExecutionSpec{
		TaskID:          "task-dispatch-provision",
		NodeID:          "sandbox_node",
		Backend:         types.BackendSandbox,
		SandboxTemplate: "tpl-live",
	})
	if err != nil {
		t.Fatalf("dispatch should trigger sandbox provisioning and execute: %v", err)
	}
	if !strings.HasPrefix(res.Output, "launch-sandbox_node-sandbox-") || res.Backend != types.BackendSandbox {
		t.Fatalf("expected dynamically provisioned sandbox worker result, got %#v", res)
	}
	if probe.provisions != 1 || probe.healthChecks != 0 {
		t.Fatalf("expected create/destroy provisioning path before admission, provisions=%d health=%d", probe.provisions, probe.healthChecks)
	}
	requests, err := readWorkerLaunchRequests(requestPath)
	if err != nil {
		t.Fatalf("read launch requests: %v", err)
	}
	if len(requests) != 1 || requests[0].Backend != types.BackendSandbox {
		t.Fatalf("expected dispatch-recorded sandbox launch request, got %#v", requests)
	}
	assertLaunchStatus(t, status, requests[0].ID, "admitted", res.Output)
	cancel()
	<-done

	now = now.Add(time.Minute)
	if err := registrationController.Refresh(context.Background()); err != nil {
		t.Fatalf("expired registration refresh: %v", err)
	}
	if len(pool.Workers()) != 0 {
		t.Fatalf("expired registration should retire dispatch-provisioned worker, got %#v", pool.Workers())
	}
	if len(destroyed) != 1 || destroyed[0] != res.Output {
		t.Fatalf("expected dispatch-provisioned worker destroy hook, got %#v", destroyed)
	}
	assertLaunchStatus(t, status, requests[0].ID, "retired", res.Output)
}

type dynamicSandboxWorkerBuilder struct {
	built *sync.Map
}

func (b dynamicSandboxWorkerBuilder) BuildWorkers(settings []config.WorkerSettings) ([]orchestrator.Worker, error) {
	workers := make([]orchestrator.Worker, 0, len(settings))
	for _, setting := range settings {
		worker := &backendAwarePoolTestWorker{name: setting.Name, backend: types.BackendSandbox}
		if b.built != nil {
			b.built.Store(setting.Name, worker)
		}
		workers = append(workers, worker)
	}
	return workers, nil
}

func refreshLaunchAndRegistrationUntilDone(ctx context.Context, launch *WorkerLaunchController, registration *WorkerRegistrationController) {
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = launch.Refresh(ctx)
			_ = registration.Refresh(ctx)
		}
	}
}
