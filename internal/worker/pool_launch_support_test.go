package worker

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestPoolSupportsBackendWhenLaunchRequestStoreCanRequestWorker(t *testing.T) {
	pool := NewPool(nil, PoolConfig{
		Size:           1,
		LaunchRequests: NewJSONLWorkerLaunchRequestStore(filepath.Join(t.TempDir(), "launch.jsonl")),
	})

	if !pool.SupportsBackend(types.BackendGoroutine) {
		t.Fatalf("expected launch-capable pool to accept explicit backend dispatch")
	}
}

func TestPoolWithoutWorkersOrLaunchRequestsDoesNotSupportBackend(t *testing.T) {
	pool := NewPool(nil, PoolConfig{Size: 1})

	if pool.SupportsBackend(types.BackendGoroutine) {
		t.Fatalf("empty pool without launch requests should not report backend support")
	}
}

func TestPoolDispatchRecordsLaunchRequestAfterDAGEngineSelectsPool(t *testing.T) {
	dir := t.TempDir()
	requestPath := filepath.Join(dir, "launch.jsonl")
	pool := NewPool(nil, PoolConfig{
		Size:           1,
		LaunchRequests: NewJSONLWorkerLaunchRequestStore(requestPath),
	})

	_, err := pool.Dispatch(context.Background(), types.ExecutionSpec{
		TaskID:  "task-launch",
		NodeID:  "code",
		Backend: types.BackendGoroutine,
	})
	if err == nil {
		t.Fatalf("expected dispatch to fail without a launched worker")
	}
	requests, err := readWorkerLaunchRequests(requestPath)
	if err != nil {
		t.Fatalf("read launch requests: %v", err)
	}
	if len(requests) != 1 || requests[0].NodeID != "code" || requests[0].Backend != types.BackendGoroutine {
		t.Fatalf("expected goroutine launch request, got %#v", requests)
	}
}
