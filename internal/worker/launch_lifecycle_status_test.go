package worker

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/config"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestSandboxLaunchStatusTracksAdmissionAndRetirement(t *testing.T) {
	dir := t.TempDir()
	requestPath := filepath.Join(dir, "launch-requests.jsonl")
	registryPath := filepath.Join(dir, "worker-registry.json")
	statusPath := filepath.Join(dir, "launch-status.json")
	now := time.Date(2026, 6, 9, 16, 0, 0, 0, time.UTC)
	req := WorkerLaunchRequest{
		ID:              "req-sandbox-lifecycle",
		Backend:         types.BackendSandbox,
		NodeID:          "sandbox_node",
		SandboxTemplate: "tpl-live",
		CreatedAt:       now,
	}
	if err := NewJSONLWorkerLaunchRequestStore(requestPath).Append(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	status := NewWorkerLaunchStatusStore(statusPath).WithClock(func() time.Time {
		return now
	})
	launcher := NewSandboxRegistryLauncher(registryPath, &sandboxProvisionProbe{sandboxID: "sandbox-live-1"}).WithClock(func() time.Time {
		return now
	})
	launchController := NewWorkerLaunchController(requestPath, 0, launcher, WithWorkerLaunchStatusStore(status))

	if err := launchController.Refresh(context.Background()); err != nil {
		t.Fatalf("launch refresh: %v", err)
	}
	workerName := launchWorkerName(req)
	assertLaunchStatus(t, status, req.ID, "launched", workerName)

	launchedWorker := &backendAwarePoolTestWorker{name: workerName, backend: types.BackendSandbox}
	pool := NewPool([]orchestrator.Worker{}, PoolConfig{Size: 1})
	var destroyed []string
	lifecycle := NewWorkerLifecycleController(pool, lifecycleTestBuilder{
		workers: map[string]orchestrator.Worker{
			workerName: launchedWorker,
		},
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
	if workers := pool.Workers(); len(workers) != 1 || workers[0].Name() != workerName {
		t.Fatalf("expected launched worker admitted to pool, got %#v", workers)
	}
	assertLaunchStatus(t, status, req.ID, "admitted", workerName)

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

func TestGoroutineLaunchStatusTracksAdmissionAndRetirement(t *testing.T) {
	dir := t.TempDir()
	requestPath := filepath.Join(dir, "launch-requests.jsonl")
	registryPath := filepath.Join(dir, "worker-registry.json")
	statusPath := filepath.Join(dir, "launch-status.json")
	now := time.Date(2026, 6, 9, 17, 0, 0, 0, time.UTC)
	req := WorkerLaunchRequest{
		ID:        "req-goroutine-lifecycle",
		Backend:   types.BackendGoroutine,
		NodeID:    "code_node",
		CreatedAt: now,
	}
	if err := NewJSONLWorkerLaunchRequestStore(requestPath).Append(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	status := NewWorkerLaunchStatusStore(statusPath).WithClock(func() time.Time {
		return now
	})
	launcher := NewRegistryHeartbeatLauncher(registryPath).WithClock(func() time.Time {
		return now
	})
	launchController := NewWorkerLaunchController(requestPath, 0, launcher, WithWorkerLaunchStatusStore(status))

	if err := launchController.Refresh(context.Background()); err != nil {
		t.Fatalf("launch refresh: %v", err)
	}
	workerName := launchWorkerName(req)
	assertLaunchStatusForBackend(t, status, req.ID, "launched", workerName, types.BackendGoroutine)

	launchedWorker := &backendAwarePoolTestWorker{name: workerName, backend: types.BackendGoroutine}
	pool := NewPool([]orchestrator.Worker{}, PoolConfig{Size: 1})
	var destroyed []string
	lifecycle := NewWorkerLifecycleController(pool, lifecycleTestBuilder{
		workers: map[string]orchestrator.Worker{
			workerName: launchedWorker,
		},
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
	if workers := pool.Workers(); len(workers) != 1 || workers[0].Name() != workerName {
		t.Fatalf("expected launched goroutine worker admitted to pool, got %#v", workers)
	}
	assertLaunchStatusForBackend(t, status, req.ID, "admitted", workerName, types.BackendGoroutine)

	now = now.Add(time.Minute)
	if err := registrationController.Refresh(context.Background()); err != nil {
		t.Fatalf("expired registration refresh: %v", err)
	}
	if workers := pool.Workers(); len(workers) != 0 {
		t.Fatalf("expired goroutine registration should retire worker, got %#v", workers)
	}
	if len(destroyed) != 1 || destroyed[0] != workerName {
		t.Fatalf("expected retired goroutine worker destroy hook, got %#v", destroyed)
	}
	assertLaunchStatusForBackend(t, status, req.ID, "retired", workerName, types.BackendGoroutine)
}

func TestLaunchStatusTracksPendingRetirementForBusyWorker(t *testing.T) {
	dir := t.TempDir()
	requestPath := filepath.Join(dir, "launch-requests.jsonl")
	registryPath := filepath.Join(dir, "worker-registry.json")
	statusPath := filepath.Join(dir, "launch-status.json")
	now := time.Date(2026, 6, 9, 18, 0, 0, 0, time.UTC)
	req := WorkerLaunchRequest{
		ID:        "req-busy-retire",
		Backend:   types.BackendGoroutine,
		NodeID:    "busy_node",
		CreatedAt: now,
	}
	if err := NewJSONLWorkerLaunchRequestStore(requestPath).Append(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	status := NewWorkerLaunchStatusStore(statusPath).WithClock(func() time.Time {
		return now
	})
	launcher := NewRegistryHeartbeatLauncher(registryPath).WithClock(func() time.Time {
		return now
	})
	launchController := NewWorkerLaunchController(requestPath, 0, launcher, WithWorkerLaunchStatusStore(status))
	if err := launchController.Refresh(context.Background()); err != nil {
		t.Fatalf("launch refresh: %v", err)
	}
	workerName := launchWorkerName(req)

	launchedWorker := &backendAwarePoolTestWorker{name: workerName, backend: types.BackendGoroutine}
	pool := NewPool([]orchestrator.Worker{}, PoolConfig{Size: 1})
	lifecycle := NewWorkerLifecycleController(pool, lifecycleTestBuilder{
		workers: map[string]orchestrator.Worker{
			workerName: launchedWorker,
		},
	}, WithWorkerLifecycleDrainTimeout(15*time.Millisecond))
	registrationController := NewFileWorkerRegistrationController(lifecycle, config.WorkerRegistrySettings{
		Path: registryPath,
		TTL:  30 * time.Second,
	}, WithWorkerRegistrationClock(func() time.Time {
		return now
	}), WithWorkerRegistrationLaunchStatusStore(status))

	if err := registrationController.Refresh(context.Background()); err != nil {
		t.Fatalf("registration refresh: %v", err)
	}
	assertLaunchStatusForBackend(t, status, req.ID, "admitted", workerName, types.BackendGoroutine)
	pool.inflight[workerName].Store(1)

	now = now.Add(time.Minute)
	if err := registrationController.Refresh(context.Background()); err == nil {
		t.Fatal("expected busy worker retirement to remain pending")
	}
	entries, err := status.LoadEntries(context.Background())
	if err != nil {
		t.Fatalf("load launch status entries: %v", err)
	}
	entry := entries[req.ID]
	if entry.State != "retiring" || entry.WorkerName != workerName ||
		entry.Backend != types.BackendGoroutine || entry.RetiringAt == nil ||
		!strings.Contains(entry.LastError, "did not drain before timeout") {
		t.Fatalf("expected busy worker launch status to record pending retirement, got %#v", entry)
	}
}

func assertLaunchStatus(t *testing.T, store *WorkerLaunchStatusStore, requestID, state, workerName string) {
	t.Helper()
	assertLaunchStatusForBackend(t, store, requestID, state, workerName, types.BackendSandbox)
}

func assertLaunchStatusForBackend(t *testing.T, store *WorkerLaunchStatusStore, requestID, state, workerName string, backend types.BackendType) {
	t.Helper()
	entries, err := store.LoadEntries(context.Background())
	if err != nil {
		t.Fatalf("load launch status entries: %v", err)
	}
	entry, ok := entries[requestID]
	if !ok {
		t.Fatalf("missing status entry for %s in %#v", requestID, entries)
	}
	if entry.State != state || entry.WorkerName != workerName || entry.Backend != backend {
		t.Fatalf("expected %s/%s %s status, got %#v", state, workerName, backend, entry)
	}
	if entry.Attempts != 1 {
		t.Fatalf("expected one launch attempt to be retained, got %#v", entry)
	}
}
