package worker

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/config"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type lifecycleTestBuilder struct {
	workers map[string]orchestrator.Worker
	err     error
}

func (b lifecycleTestBuilder) BuildWorkers(settings []config.WorkerSettings) ([]orchestrator.Worker, error) {
	if b.err != nil {
		return nil, b.err
	}
	var workers []orchestrator.Worker
	for _, setting := range settings {
		worker := b.workers[setting.Name]
		if worker == nil {
			return nil, fmt.Errorf("missing test worker %s", setting.Name)
		}
		workers = append(workers, worker)
	}
	return workers, nil
}

func TestWorkerLifecycleControllerAppliesRosterAndDestroysRetiredWorkers(t *testing.T) {
	workerA := &backendAwarePoolTestWorker{name: "worker-a", backend: types.BackendGoroutine}
	workerB := &backendAwarePoolTestWorker{name: "worker-b", backend: types.BackendGoroutine}
	pool := NewPool([]orchestrator.Worker{workerA}, PoolConfig{Size: 1})
	var destroyed []string
	controller := NewWorkerLifecycleController(pool, lifecycleTestBuilder{
		workers: map[string]orchestrator.Worker{
			"worker-b": workerB,
		},
	}, WithWorkerDestroyFunc(func(worker orchestrator.Worker) error {
		destroyed = append(destroyed, worker.Name())
		return nil
	}))

	events, err := controller.Apply(context.Background(), []config.WorkerSettings{{Name: "worker-b", Type: "goroutine"}})
	if err != nil {
		t.Fatalf("Apply returned error: %v", err)
	}
	workers := pool.Workers()
	if len(workers) != 1 || workers[0].Name() != "worker-b" {
		t.Fatalf("expected worker-b active, got %#v", workers)
	}
	if len(destroyed) != 1 || destroyed[0] != "worker-a" {
		t.Fatalf("expected worker-a destroyed after retirement, got %#v", destroyed)
	}
	if !hasLifecycleEvent(events, "applied", "") || !hasLifecycleEvent(events, "retired", "worker-a") {
		t.Fatalf("expected applied and retired events, got %#v", events)
	}
}

func TestWorkerLifecycleControllerBadRosterDoesNotChangePool(t *testing.T) {
	workerA := &backendAwarePoolTestWorker{name: "worker-a", backend: types.BackendGoroutine}
	pool := NewPool([]orchestrator.Worker{workerA}, PoolConfig{Size: 1})
	controller := NewWorkerLifecycleController(pool, lifecycleTestBuilder{err: fmt.Errorf("bad desired roster")})

	events, err := controller.Apply(context.Background(), []config.WorkerSettings{{Name: "worker-b"}})
	if err == nil {
		t.Fatalf("expected bad roster to fail")
	}
	workers := pool.Workers()
	if len(workers) != 1 || workers[0].Name() != "worker-a" {
		t.Fatalf("bad roster must not change active pool, got %#v", workers)
	}
	if len(events) != 1 || events[0].Kind != "error" {
		t.Fatalf("expected error event, got %#v", events)
	}
}

func TestWorkerLifecycleControllerRetirePendingWhenWorkerIsBusy(t *testing.T) {
	workerA := &backendAwarePoolTestWorker{name: "worker-a", backend: types.BackendGoroutine}
	workerB := &backendAwarePoolTestWorker{name: "worker-b", backend: types.BackendGoroutine}
	pool := NewPool([]orchestrator.Worker{workerA}, PoolConfig{Size: 1})
	pool.inflight["worker-a"].Store(1)
	var destroyed []string
	controller := NewWorkerLifecycleController(pool, lifecycleTestBuilder{
		workers: map[string]orchestrator.Worker{
			"worker-b": workerB,
		},
	}, WithWorkerLifecycleDrainTimeout(15*time.Millisecond), WithWorkerDestroyFunc(func(worker orchestrator.Worker) error {
		destroyed = append(destroyed, worker.Name())
		return nil
	}))

	events, err := controller.Apply(context.Background(), []config.WorkerSettings{{Name: "worker-b", Type: "goroutine"}})
	if err == nil {
		t.Fatalf("expected busy retire timeout")
	}
	if len(destroyed) != 0 {
		t.Fatalf("busy retired worker must not be destroyed yet, got %#v", destroyed)
	}
	if !hasLifecycleEvent(events, "retire_pending", "worker-a") {
		t.Fatalf("expected retire_pending event, got %#v", events)
	}
	workers := pool.Workers()
	if len(workers) != 1 || workers[0].Name() != "worker-b" {
		t.Fatalf("busy retired worker should be removed from dispatch roster, got %#v", workers)
	}
	if pool.InFlight()["worker-a"] != 1 {
		t.Fatalf("busy removed worker should remain observable, got %#v", pool.InFlight())
	}
}

func TestWorkerLifecycleControllerRetriesPendingRetirementsOnNextApply(t *testing.T) {
	workerA := &backendAwarePoolTestWorker{name: "worker-a", backend: types.BackendGoroutine}
	workerB := &backendAwarePoolTestWorker{name: "worker-b", backend: types.BackendGoroutine}
	pool := NewPool([]orchestrator.Worker{workerA}, PoolConfig{Size: 1})
	pool.inflight["worker-a"].Store(1)
	var destroyed []string
	controller := NewWorkerLifecycleController(pool, lifecycleTestBuilder{
		workers: map[string]orchestrator.Worker{
			"worker-b": workerB,
		},
	}, WithWorkerLifecycleDrainTimeout(15*time.Millisecond), WithWorkerDestroyFunc(func(worker orchestrator.Worker) error {
		destroyed = append(destroyed, worker.Name())
		return nil
	}))

	if _, err := controller.Apply(context.Background(), []config.WorkerSettings{{Name: "worker-b", Type: "goroutine"}}); err == nil {
		t.Fatalf("expected first apply to leave worker-a pending retirement")
	}
	pool.inflight["worker-a"].Store(0)

	events, err := controller.Apply(context.Background(), []config.WorkerSettings{{Name: "worker-b", Type: "goroutine"}})
	if err != nil {
		t.Fatalf("second Apply returned error: %v", err)
	}
	if len(destroyed) != 1 || destroyed[0] != "worker-a" {
		t.Fatalf("expected pending worker-a destroyed on next apply, got %#v", destroyed)
	}
	if !hasLifecycleEvent(events, "retired", "worker-a") {
		t.Fatalf("expected retired event for pending worker-a, got %#v", events)
	}
}

func TestWorkerLifecycleControllerKeepsActiveWorkerForSameName(t *testing.T) {
	active := &backendAwarePoolTestWorker{name: "worker-a", backend: types.BackendGoroutine}
	replacement := &backendAwarePoolTestWorker{name: "worker-a", backend: types.BackendGoroutine}
	pool := NewPool([]orchestrator.Worker{active}, PoolConfig{Size: 1})
	controller := NewWorkerLifecycleController(pool, lifecycleTestBuilder{
		workers: map[string]orchestrator.Worker{
			"worker-a": replacement,
		},
	})

	if _, err := controller.Apply(context.Background(), []config.WorkerSettings{{Name: "worker-a", Type: "goroutine"}}); err != nil {
		t.Fatalf("Apply returned error: %v", err)
	}
	workers := pool.Workers()
	if len(workers) != 1 || workers[0] != active {
		t.Fatalf("same-name desired worker should preserve active identity, got %#v", workers)
	}
}

func TestWorkerLifecycleControllerRejectsNameReuseWhileRetirementPending(t *testing.T) {
	workerA := &backendAwarePoolTestWorker{name: "worker-a", backend: types.BackendGoroutine}
	workerB := &backendAwarePoolTestWorker{name: "worker-b", backend: types.BackendGoroutine}
	pool := NewPool([]orchestrator.Worker{workerA}, PoolConfig{Size: 1})
	pool.inflight["worker-a"].Store(1)
	controller := NewWorkerLifecycleController(pool, lifecycleTestBuilder{
		workers: map[string]orchestrator.Worker{
			"worker-a": &backendAwarePoolTestWorker{name: "worker-a", backend: types.BackendGoroutine},
			"worker-b": workerB,
		},
	}, WithWorkerLifecycleDrainTimeout(15*time.Millisecond))

	if _, err := controller.Apply(context.Background(), []config.WorkerSettings{{Name: "worker-b", Type: "goroutine"}}); err == nil {
		t.Fatalf("expected first apply to leave worker-a pending retirement")
	}
	events, err := controller.Apply(context.Background(), []config.WorkerSettings{{Name: "worker-a", Type: "goroutine"}, {Name: "worker-b", Type: "goroutine"}})
	if err == nil {
		t.Fatalf("expected busy pending worker name reuse to fail")
	}
	if !hasLifecycleEvent(events, "retire_pending", "worker-a") {
		t.Fatalf("expected retire_pending event for conflicting name reuse, got %#v", events)
	}
	workers := pool.Workers()
	if len(workers) != 1 || workers[0].Name() != "worker-b" {
		t.Fatalf("failed name reuse must not change active pool, got %#v", workers)
	}
}

func hasLifecycleEvent(events []WorkerLifecycleEvent, kind, workerName string) bool {
	for _, event := range events {
		if event.Kind == kind && event.WorkerName == workerName {
			return true
		}
	}
	return false
}
