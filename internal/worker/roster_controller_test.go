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
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestWorkerRosterControllerAppliesFileRoster(t *testing.T) {
	dir := t.TempDir()
	rosterPath := filepath.Join(dir, "workers.json")
	if err := os.WriteFile(rosterPath, []byte(`{"workers":[{"name":"new-a","type":"goroutine"},{"name":"new-b","type":"goroutine"}]}`), 0644); err != nil {
		t.Fatal(err)
	}
	pool := NewPool([]orchestrator.Worker{
		NewGoroutineWorker("old", llm.NewClient(llm.Config{})),
	}, PoolConfig{Size: 2})
	registry := NewRegistry(llm.NewClient(llm.Config{}), RegistryConfig{
		WorkerCount:   1,
		BackendPolicy: "goroutine_only",
	})
	lifecycle := NewWorkerLifecycleController(pool, registry)
	var events []WorkerRosterEvent
	controller := NewFileWorkerRosterController(lifecycle, config.WorkerRosterSettings{
		Path:         rosterPath,
		PollInterval: time.Hour,
	}, WithWorkerRosterEvents(func(event WorkerRosterEvent) {
		events = append(events, event)
	}))

	if err := controller.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}
	workers := pool.Workers()
	if len(workers) != 2 || workers[0].Name() != "new-a" || workers[1].Name() != "new-b" {
		t.Fatalf("expected file roster workers, got %#v", workers)
	}
	if !pool.SupportsBackend(types.BackendGoroutine) {
		t.Fatalf("file roster should preserve goroutine backend support")
	}
	if len(events) < 1 || events[0].Kind != "applied" || events[0].WorkerCount != 2 {
		t.Fatalf("expected applied event, got %#v", events)
	}

	eventCount := len(events)
	if err := controller.Refresh(context.Background()); err != nil {
		t.Fatalf("unchanged Refresh returned error: %v", err)
	}
	if len(events) != eventCount {
		t.Fatalf("unchanged roster should not re-apply, got events %#v", events)
	}
}

func TestWorkerRosterControllerRejectsBadRosterWithoutClearingExistingWorkers(t *testing.T) {
	dir := t.TempDir()
	rosterPath := filepath.Join(dir, "workers.json")
	if err := os.WriteFile(rosterPath, []byte(`{"workers":[{"name":"bad","type":"unknown"}]}`), 0644); err != nil {
		t.Fatal(err)
	}
	original := NewGoroutineWorker("stable", llm.NewClient(llm.Config{}))
	pool := NewPool([]orchestrator.Worker{original}, PoolConfig{Size: 1})
	registry := NewRegistry(llm.NewClient(llm.Config{}), RegistryConfig{
		WorkerCount:   1,
		BackendPolicy: "goroutine_only",
	})
	lifecycle := NewWorkerLifecycleController(pool, registry)
	var event WorkerRosterEvent
	controller := NewFileWorkerRosterController(lifecycle, config.WorkerRosterSettings{Path: rosterPath}, WithWorkerRosterEvents(func(e WorkerRosterEvent) {
		event = e
	}))

	err := controller.Refresh(context.Background())
	if err == nil {
		t.Fatalf("expected bad roster to fail")
	}
	if event.Kind != "error" || !strings.Contains(event.Error, "unsupported worker type") {
		t.Fatalf("expected diagnostic error event, got %#v", event)
	}
	workers := pool.Workers()
	if len(workers) != 1 || workers[0].Name() != "stable" {
		t.Fatalf("bad roster must not clear existing workers, got %#v", workers)
	}
}

func TestWorkerRosterControllerEmitsRetirementEventsFromLifecycle(t *testing.T) {
	dir := t.TempDir()
	rosterPath := filepath.Join(dir, "workers.json")
	if err := os.WriteFile(rosterPath, []byte(`{"workers":[{"name":"new","type":"goroutine"}]}`), 0644); err != nil {
		t.Fatal(err)
	}
	oldWorker := NewGoroutineWorker("old", llm.NewClient(llm.Config{}))
	pool := NewPool([]orchestrator.Worker{oldWorker}, PoolConfig{Size: 1})
	registry := NewRegistry(llm.NewClient(llm.Config{}), RegistryConfig{
		WorkerCount:   1,
		BackendPolicy: "goroutine_only",
	})
	var events []WorkerRosterEvent
	lifecycle := NewWorkerLifecycleController(pool, registry)
	controller := NewFileWorkerRosterController(lifecycle, config.WorkerRosterSettings{Path: rosterPath}, WithWorkerRosterEvents(func(e WorkerRosterEvent) {
		events = append(events, e)
	}))

	if err := controller.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}
	if !hasRosterEvent(events, "applied") || !hasRosterEvent(events, "worker_retired") {
		t.Fatalf("expected applied and worker_retired events, got %#v", events)
	}
}

func TestWorkerRosterControllerDrainsPendingRetirementsForUnchangedRoster(t *testing.T) {
	dir := t.TempDir()
	rosterPath := filepath.Join(dir, "workers.json")
	if err := os.WriteFile(rosterPath, []byte(`{"workers":[{"name":"new","type":"goroutine"}]}`), 0644); err != nil {
		t.Fatal(err)
	}
	oldWorker := NewGoroutineWorker("old", llm.NewClient(llm.Config{}))
	pool := NewPool([]orchestrator.Worker{oldWorker}, PoolConfig{Size: 1})
	pool.inflight["old"].Store(1)
	registry := NewRegistry(llm.NewClient(llm.Config{}), RegistryConfig{
		WorkerCount:   1,
		BackendPolicy: "goroutine_only",
	})
	var events []WorkerRosterEvent
	lifecycle := NewWorkerLifecycleController(pool, registry, WithWorkerLifecycleDrainTimeout(15*time.Millisecond))
	controller := NewFileWorkerRosterController(lifecycle, config.WorkerRosterSettings{Path: rosterPath}, WithWorkerRosterEvents(func(e WorkerRosterEvent) {
		events = append(events, e)
	}))

	if err := controller.Refresh(context.Background()); err == nil {
		t.Fatalf("expected busy retirement to return an error")
	}
	workers := pool.Workers()
	if len(workers) != 1 || workers[0].Name() != "new" {
		t.Fatalf("expected new worker active after first refresh, got %#v", workers)
	}
	activeWorker, ok := workers[0].(*GoroutineWorker)
	if !ok {
		t.Fatalf("expected active worker to be GoroutineWorker, got %T", workers[0])
	}
	pool.inflight["old"].Store(0)

	if err := controller.Refresh(context.Background()); err != nil {
		t.Fatalf("unchanged roster should drain pending worker without rebuilding active workers: %v", err)
	}
	workers = pool.Workers()
	if len(workers) != 1 || workers[0] != activeWorker {
		t.Fatalf("unchanged roster must not rebuild active workers, got %#v", workers)
	}
	if !hasRosterEvent(events, "worker_retire_pending") || !hasRosterEvent(events, "worker_retired") {
		t.Fatalf("expected pending retirement then retired events, got %#v", events)
	}
}

func TestWorkerRosterControllerReturnsNilWhenUnconfigured(t *testing.T) {
	pool := NewPool([]orchestrator.Worker{NewGoroutineWorker("stable", nil)}, PoolConfig{Size: 1})
	registry := NewRegistry(llm.NewClient(llm.Config{}), RegistryConfig{WorkerCount: 1})
	lifecycle := NewWorkerLifecycleController(pool, registry)

	if controller := NewFileWorkerRosterController(lifecycle, config.WorkerRosterSettings{}); controller != nil {
		t.Fatalf("empty worker roster settings should not create a controller")
	}
}

func hasRosterEvent(events []WorkerRosterEvent, kind string) bool {
	for _, event := range events {
		if event.Kind == kind {
			return true
		}
	}
	return false
}
