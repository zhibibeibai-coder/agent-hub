package worker

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/config"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestWorkerRegistrationControllerPreservesWorkerProcessContractInPool(t *testing.T) {
	now := time.Date(2026, 6, 11, 10, 0, 0, 0, time.UTC)
	registryPath := filepath.Join(t.TempDir(), "worker-registry.json")
	registryJSON := `{"workers":[{"name":"remote-process","type":"goroutine","last_heartbeat":"2026-06-11T10:00:00Z","contract_version":"agent-hub-worker-process-v1","health":"healthy","readiness":"ready"}]}`
	if err := os.WriteFile(registryPath, []byte(registryJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	pool := NewPool(nil, PoolConfig{Size: 1})
	registry := NewRegistry(llm.NewClient(llm.Config{}), RegistryConfig{WorkerCount: 1, BackendPolicy: "goroutine_only"})
	lifecycle := NewWorkerLifecycleController(pool, registry)
	controller := NewFileWorkerRegistrationController(lifecycle, config.WorkerRegistrySettings{
		Path: registryPath,
		TTL:  time.Minute,
	}, WithWorkerRegistrationClock(func() time.Time {
		return now
	}))

	if err := controller.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}
	workers := pool.Workers()
	if len(workers) != 1 {
		t.Fatalf("expected one admitted worker-process worker, got %#v", workers)
	}
	if _, ok := workers[0].(*WorkerProcessContractWorker); !ok {
		t.Fatalf("declared v1 worker must remain behind contract adapter, got %T", workers[0])
	}
	_, err := pool.Dispatch(context.Background(), types.ExecutionSpec{
		TaskID:  "task-missing-session",
		NodeID:  "node-missing-session",
		Backend: types.BackendGoroutine,
	})
	if err == nil || !strings.Contains(err.Error(), "session_id") {
		t.Fatalf("expected worker-process task envelope to fail closed, got %v", err)
	}
}
