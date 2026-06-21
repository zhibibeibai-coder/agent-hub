package worker

import (
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestPoolFleetSnapshotReportsWorkerBackendsAndMetrics(t *testing.T) {
	goroutineWorker := &backendAwarePoolTestWorker{name: "z-goroutine", backend: types.BackendGoroutine}
	sandboxWorker := &backendAwarePoolTestWorker{name: "a-sandbox", backend: types.BackendSandbox}
	legacyWorker := &backendBlindPoolTestWorker{name: "m-legacy"}
	pool := NewPool([]orchestrator.Worker{goroutineWorker, sandboxWorker, legacyWorker}, PoolConfig{Size: 3})
	pool.metrics.TotalDispatched.Store(7)
	pool.metrics.TotalCompleted.Store(5)
	pool.metrics.TotalFailed.Store(2)
	pool.metrics.PeakQueueDepth.Store(4)
	pool.inflight["a-sandbox"].Store(1)

	snapshot := pool.FleetSnapshot()

	if snapshot.PoolSize != 3 || snapshot.TotalDispatched != 7 ||
		snapshot.TotalCompleted != 5 || snapshot.TotalFailed != 2 ||
		snapshot.PeakQueueDepth != 4 {
		t.Fatalf("unexpected pool metrics snapshot: %#v", snapshot)
	}
	if len(snapshot.Workers) != 3 {
		t.Fatalf("expected three worker snapshots, got %#v", snapshot.Workers)
	}
	if snapshot.Workers[0].Name != "a-sandbox" || !snapshot.Workers[0].SupportsSandbox ||
		snapshot.Workers[0].SupportsGoroutine || snapshot.Workers[0].InFlight != 1 {
		t.Fatalf("expected sorted sandbox worker snapshot first, got %#v", snapshot.Workers[0])
	}
	if snapshot.Workers[1].Name != "m-legacy" || !snapshot.Workers[1].BackendBlind ||
		snapshot.Workers[1].BackendCapable {
		t.Fatalf("expected backend-blind legacy worker snapshot second, got %#v", snapshot.Workers[1])
	}
	if snapshot.Workers[2].Name != "z-goroutine" || !snapshot.Workers[2].SupportsGoroutine ||
		snapshot.Workers[2].SupportsSandbox {
		t.Fatalf("expected goroutine worker snapshot third, got %#v", snapshot.Workers[2])
	}
}

func TestPoolWorkersReturnsCopy(t *testing.T) {
	workerA := &backendAwarePoolTestWorker{name: "worker-a", backend: types.BackendGoroutine}
	workerB := &backendAwarePoolTestWorker{name: "worker-b", backend: types.BackendSandbox}
	pool := NewPool([]orchestrator.Worker{workerA, workerB}, PoolConfig{Size: 2})

	workers := pool.Workers()
	workers[0] = workerB

	fresh := pool.Workers()
	if fresh[0].Name() != "worker-a" {
		t.Fatalf("Workers should return a copy, got first worker %s", fresh[0].Name())
	}
}
