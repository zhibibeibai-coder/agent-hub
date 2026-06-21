package worker

import (
	"context"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type backendAwarePoolTestWorker struct {
	name    string
	backend types.BackendType
	calls   int
}

func (w *backendAwarePoolTestWorker) Name() string { return w.name }

func (w *backendAwarePoolTestWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == w.backend
}

func (w *backendAwarePoolTestWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	w.calls++
	return types.Result{
		TaskID:   spec.TaskID,
		Output:   w.name,
		Duration: time.Millisecond,
		Backend:  w.backend,
	}, nil
}

type backendBlindPoolTestWorker struct {
	name  string
	calls int
}

func (w *backendBlindPoolTestWorker) Name() string { return w.name }

func (w *backendBlindPoolTestWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	w.calls++
	return types.Result{TaskID: spec.TaskID, Output: w.name}, nil
}

func TestPoolDispatchSkipsFirstPickedWorkerWhenBackendDoesNotMatch(t *testing.T) {
	goroutineWorker := &backendAwarePoolTestWorker{name: "goroutine-worker", backend: types.BackendGoroutine}
	sandboxWorker := &backendAwarePoolTestWorker{name: "sandbox-worker", backend: types.BackendSandbox}
	pool := NewPool([]orchestrator.Worker{goroutineWorker, sandboxWorker}, PoolConfig{
		Size:     1,
		Strategy: LBFirstAvailable,
	})

	result, err := pool.Dispatch(context.Background(), types.ExecutionSpec{
		TaskID:  "node-1",
		Backend: types.BackendSandbox,
	})
	if err != nil {
		t.Fatalf("Dispatch returned error: %v", err)
	}
	if result.Output != "sandbox-worker" || result.Backend != types.BackendSandbox {
		t.Fatalf("expected sandbox worker result, got %#v", result)
	}
	if goroutineWorker.calls != 0 {
		t.Fatalf("goroutine worker should not receive sandbox task, calls=%d", goroutineWorker.calls)
	}
	if sandboxWorker.calls != 1 {
		t.Fatalf("sandbox worker should receive task once, calls=%d", sandboxWorker.calls)
	}
}

func TestPoolDispatchFailsWhenNoWorkerSupportsBackend(t *testing.T) {
	goroutineWorker := &backendAwarePoolTestWorker{name: "goroutine-worker", backend: types.BackendGoroutine}
	pool := NewPool([]orchestrator.Worker{goroutineWorker}, PoolConfig{
		Size:     1,
		Strategy: LBFirstAvailable,
	})

	_, err := pool.Dispatch(context.Background(), types.ExecutionSpec{
		TaskID:  "node-1",
		Backend: types.BackendSandbox,
	})
	if err == nil {
		t.Fatalf("expected unsupported backend dispatch to fail")
	}
	if goroutineWorker.calls != 0 {
		t.Fatalf("unsupported backend should not be executed, calls=%d", goroutineWorker.calls)
	}
}

func TestPoolDispatchDoesNotUseBackendBlindWorkerForExplicitBackend(t *testing.T) {
	legacyWorker := &backendBlindPoolTestWorker{name: "legacy"}
	pool := NewPool([]orchestrator.Worker{legacyWorker}, PoolConfig{
		Size:     1,
		Strategy: LBFirstAvailable,
	})

	if pool.SupportsBackend(types.BackendSandbox) {
		t.Fatalf("explicit sandbox backend must require declared worker support")
	}

	_, err := pool.Dispatch(context.Background(), types.ExecutionSpec{
		TaskID:  "node-1",
		Backend: types.BackendSandbox,
	})
	if err == nil {
		t.Fatalf("expected explicit backend dispatch to fail for backend-blind worker")
	}
	if legacyWorker.calls != 0 {
		t.Fatalf("backend-blind worker should not execute explicit sandbox task, calls=%d", legacyWorker.calls)
	}
}

func TestPoolUpdateWorkersRebuildsDispatchRoster(t *testing.T) {
	goroutineWorker := &backendAwarePoolTestWorker{name: "goroutine-worker", backend: types.BackendGoroutine}
	sandboxWorker := &backendAwarePoolTestWorker{name: "sandbox-worker", backend: types.BackendSandbox}
	pool := NewPool([]orchestrator.Worker{goroutineWorker}, PoolConfig{
		Size:     1,
		Strategy: LBFirstAvailable,
	})

	if _, err := pool.Dispatch(context.Background(), types.ExecutionSpec{
		TaskID:  "node-1",
		Backend: types.BackendSandbox,
	}); err == nil {
		t.Fatalf("expected sandbox dispatch to fail before roster update")
	}

	pool.UpdateWorkers([]orchestrator.Worker{sandboxWorker})
	result, err := pool.Dispatch(context.Background(), types.ExecutionSpec{
		TaskID:  "node-2",
		Backend: types.BackendSandbox,
	})
	if err != nil {
		t.Fatalf("Dispatch returned error after roster update: %v", err)
	}
	if result.Output != "sandbox-worker" || sandboxWorker.calls != 1 || goroutineWorker.calls != 0 {
		t.Fatalf("expected updated sandbox worker to run, result=%#v goroutine_calls=%d sandbox_calls=%d", result, goroutineWorker.calls, sandboxWorker.calls)
	}
	if pool.SupportsBackend(types.BackendGoroutine) {
		t.Fatalf("updated roster should no longer report goroutine support")
	}
	if !pool.SupportsBackend(types.BackendSandbox) {
		t.Fatalf("updated roster should report sandbox support")
	}
}

func TestPoolUpdateWorkersNormalizesRosterAndPreservesBusyCounters(t *testing.T) {
	workerA := &backendAwarePoolTestWorker{name: "worker-a", backend: types.BackendGoroutine}
	workerB := &backendAwarePoolTestWorker{name: "worker-b", backend: types.BackendSandbox}
	pool := NewPool([]orchestrator.Worker{workerA}, PoolConfig{Size: 1})
	pool.inflight["worker-a"].Store(1)

	pool.UpdateWorkers([]orchestrator.Worker{nil, workerB, workerB})

	workers := pool.Workers()
	if len(workers) != 1 || workers[0].Name() != "worker-b" {
		t.Fatalf("expected normalized worker-b roster, got %#v", workers)
	}
	inFlight := pool.InFlight()
	if inFlight["worker-a"] != 1 {
		t.Fatalf("busy removed worker counter should remain observable, got %#v", inFlight)
	}
	if _, ok := inFlight["worker-b"]; !ok {
		t.Fatalf("new worker counter should exist, got %#v", inFlight)
	}
}
