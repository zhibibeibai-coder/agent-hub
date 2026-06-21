package worker

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/config"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestSandboxProvisioningVerticalSliceAdmitsExecutesAndRetiresWorker(t *testing.T) {
	dir := t.TempDir()
	requestPath := filepath.Join(dir, "launch-requests.jsonl")
	registryPath := filepath.Join(dir, "worker-registry.json")
	statusPath := filepath.Join(dir, "launch-status.json")
	now := time.Date(2026, 6, 10, 9, 0, 0, 0, time.UTC)
	req := WorkerLaunchRequest{
		ID:              "req-sandbox-vertical",
		TaskID:          "task-provisioning",
		NodeID:          "sandbox_node",
		Backend:         types.BackendSandbox,
		SandboxTemplate: "tpl-live",
		CreatedAt:       now,
	}
	if err := NewJSONLWorkerLaunchRequestStore(requestPath).Append(context.Background(), req); err != nil {
		t.Fatal(err)
	}

	status := NewWorkerLaunchStatusStore(statusPath).WithClock(func() time.Time {
		return now
	})
	probe := &sandboxProvisionProbe{sandboxID: "sandbox-live-1"}
	launcher := NewSandboxRegistryLauncher(registryPath, probe).WithClock(func() time.Time {
		return now
	})
	launchController := NewWorkerLaunchController(requestPath, 0, launcher, WithWorkerLaunchStatusStore(status))
	if err := launchController.Refresh(context.Background()); err != nil {
		t.Fatalf("launch refresh: %v", err)
	}
	if probe.provisions != 1 {
		t.Fatalf("expected sandbox provisioning before heartbeat, got provisions=%d", probe.provisions)
	}
	workerName := launchWorkerName(req)
	assertLaunchStatus(t, status, req.ID, "launched", workerName)
	registration := readRegistryDoc(t, registryPath).Workers[0]
	if registration.LastSandboxID != "sandbox-live-1" || registration.LaunchRequestID != req.ID {
		t.Fatalf("expected provision metadata in registry heartbeat, got %#v", registration)
	}

	launchedWorker := &backendAwarePoolTestWorker{name: workerName, backend: types.BackendSandbox}
	pool := NewPool([]orchestrator.Worker{}, PoolConfig{Size: 1})
	var destroyed []string
	lifecycle := NewWorkerLifecycleController(pool, lifecycleTestBuilder{
		workers: map[string]orchestrator.Worker{workerName: launchedWorker},
	}, WithWorkerDestroyFunc(func(worker orchestrator.Worker) error {
		destroyed = append(destroyed, worker.Name())
		return nil
	}))
	registrationController := NewFileWorkerRegistrationController(lifecycle, config.WorkerRegistrySettings{
		Path: registryPath,
		TTL:  30 * time.Second,
	}, WithWorkerRegistrationClock(func() time.Time {
		return now
	}), WithWorkerRegistrationLaunchStatusStore(status))

	if err := registrationController.Refresh(context.Background()); err != nil {
		t.Fatalf("registration refresh: %v", err)
	}
	assertLaunchStatus(t, status, req.ID, "admitted", workerName)
	result, err := pool.Dispatch(context.Background(), types.ExecutionSpec{
		TaskID:  req.TaskID,
		NodeID:  req.NodeID,
		Backend: types.BackendSandbox,
	})
	if err != nil {
		t.Fatalf("dispatch through admitted sandbox worker: %v", err)
	}
	if result.Output != workerName || result.Backend != types.BackendSandbox || launchedWorker.calls != 1 {
		t.Fatalf("expected admitted sandbox worker execution, result=%#v calls=%d", result, launchedWorker.calls)
	}

	now = now.Add(time.Minute)
	if err := registrationController.Refresh(context.Background()); err != nil {
		t.Fatalf("expired registration refresh: %v", err)
	}
	if workers := pool.Workers(); len(workers) != 0 {
		t.Fatalf("expired registration should retire worker, got %#v", workers)
	}
	if len(destroyed) != 1 || destroyed[0] != workerName {
		t.Fatalf("expected retired worker destroy hook, got %#v", destroyed)
	}
	assertLaunchStatus(t, status, req.ID, "retired", workerName)
}

func TestSandboxProvisioningVerticalSliceFailsClosedBeforeAdmission(t *testing.T) {
	dir := t.TempDir()
	requestPath := filepath.Join(dir, "launch-requests.jsonl")
	registryPath := filepath.Join(dir, "worker-registry.json")
	statusPath := filepath.Join(dir, "launch-status.json")
	req := WorkerLaunchRequest{ID: "req-sandbox-fail", NodeID: "sandbox_node", Backend: types.BackendSandbox}
	if err := NewJSONLWorkerLaunchRequestStore(requestPath).Append(context.Background(), req); err != nil {
		t.Fatal(err)
	}

	status := NewWorkerLaunchStatusStore(statusPath)
	launcher := NewSandboxRegistryLauncher(registryPath, &sandboxProvisionProbe{err: context.DeadlineExceeded})
	controller := NewWorkerLaunchController(requestPath, 0, launcher, WithWorkerLaunchStatusStore(status))
	if err := controller.Refresh(context.Background()); err == nil {
		t.Fatal("expected provisioning failure")
	}
	if len(readLaunchStatusEntries(t, status)) != 1 {
		t.Fatalf("expected failed launch status entry")
	}
	assertLaunchStatus(t, status, req.ID, "failed", launchWorkerName(req))

	pool := NewPool([]orchestrator.Worker{}, PoolConfig{Size: 1})
	lifecycle := NewWorkerLifecycleController(pool, lifecycleTestBuilder{workers: map[string]orchestrator.Worker{}})
	registrationController := NewFileWorkerRegistrationController(lifecycle, config.WorkerRegistrySettings{Path: registryPath})
	if err := registrationController.Refresh(context.Background()); err == nil {
		t.Fatal("missing registry should fail closed before pool admission")
	}
	if len(pool.Workers()) != 0 {
		t.Fatalf("failed provisioning must not admit workers, got %#v", pool.Workers())
	}
}

func readLaunchStatusEntries(t *testing.T, status *WorkerLaunchStatusStore) map[string]WorkerLaunchStatusEntry {
	t.Helper()
	entries, err := status.LoadEntries(context.Background())
	if err != nil {
		t.Fatalf("load launch status: %v", err)
	}
	return entries
}
