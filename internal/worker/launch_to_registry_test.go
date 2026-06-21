package worker

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/config"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestWorkerLaunchRequestCanFeedRegistryAndLifecyclePool(t *testing.T) {
	dir := t.TempDir()
	requestPath := filepath.Join(dir, "launch-requests.jsonl")
	registryPath := filepath.Join(dir, "worker-registry.json")
	store := NewJSONLWorkerLaunchRequestStore(requestPath)
	if err := store.Append(context.Background(), WorkerLaunchRequest{
		ID:      "req-code-a",
		Backend: types.BackendGoroutine,
		NodeID:  "code_a",
	}); err != nil {
		t.Fatal(err)
	}

	pool := NewPool([]orchestrator.Worker{}, PoolConfig{Size: 1})
	registry := NewRegistry(llm.NewClient(llm.Config{}), RegistryConfig{WorkerCount: 1, BackendPolicy: "goroutine_only"})
	lifecycle := NewWorkerLifecycleController(pool, registry)
	launcher := &registryWritingLauncher{path: registryPath, now: time.Date(2026, 6, 9, 12, 0, 0, 0, time.UTC)}
	launchController := NewWorkerLaunchController(requestPath, 0, launcher)
	registrationController := NewFileWorkerRegistrationController(lifecycle, config.WorkerRegistrySettings{
		Path: registryPath,
		TTL:  30 * time.Second,
	}, WithWorkerRegistrationClock(func() time.Time {
		return launcher.now
	}))

	if err := launchController.Refresh(context.Background()); err != nil {
		t.Fatalf("launch refresh: %v", err)
	}
	if err := registrationController.Refresh(context.Background()); err != nil {
		t.Fatalf("registration refresh: %v", err)
	}
	workers := pool.Workers()
	if len(workers) != 1 || workers[0].Name() != "launch-code_a-goroutine-req-code-a" || !pool.SupportsBackend(types.BackendGoroutine) {
		t.Fatalf("expected launched registration to update pool, workers=%#v supports_goroutine=%v", workers, pool.SupportsBackend(types.BackendGoroutine))
	}
	if len(launcher.requests) != 1 || launcher.requests[0].ID != "req-code-a" {
		t.Fatalf("expected launcher to consume original request, got %#v", launcher.requests)
	}
}

type registryWritingLauncher struct {
	path     string
	now      time.Time
	requests []WorkerLaunchRequest
}

func (l *registryWritingLauncher) LaunchWorker(ctx context.Context, req WorkerLaunchRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	l.requests = append(l.requests, req)
	doc := fileWorkerRegistry{Workers: []fileWorkerRegistration{{
		Name:          launchWorkerName(req),
		Type:          "goroutine",
		LastHeartbeat: l.now.Format(time.RFC3339),
	}}}
	data, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(l.path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(l.path, data, 0o644)
}
