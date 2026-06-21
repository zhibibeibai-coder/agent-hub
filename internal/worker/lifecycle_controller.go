package worker

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/config"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
)

type WorkerLifecycleController struct {
	pool         *Pool
	registry     WorkerBuilder
	drainTimeout time.Duration
	destroy      func(orchestrator.Worker) error
	mu           sync.Mutex
	retired      map[string]orchestrator.Worker
}

type WorkerBuilder interface {
	BuildWorkers(settings []config.WorkerSettings) ([]orchestrator.Worker, error)
}

type WorkerLifecycleEvent struct {
	Kind        string
	WorkerName  string
	WorkerCount int
	Error       string
}

type WorkerLifecycleControllerOption func(*WorkerLifecycleController)

func WithWorkerLifecycleDrainTimeout(timeout time.Duration) WorkerLifecycleControllerOption {
	return func(c *WorkerLifecycleController) {
		if timeout > 0 {
			c.drainTimeout = timeout
		}
	}
}

func WithWorkerDestroyFunc(destroy func(orchestrator.Worker) error) WorkerLifecycleControllerOption {
	return func(c *WorkerLifecycleController) {
		c.destroy = destroy
	}
}

func NewWorkerLifecycleController(pool *Pool, registry WorkerBuilder, opts ...WorkerLifecycleControllerOption) *WorkerLifecycleController {
	if pool == nil || registry == nil {
		return nil
	}
	controller := &WorkerLifecycleController{
		pool:         pool,
		registry:     registry,
		drainTimeout: 30 * time.Second,
		retired:      make(map[string]orchestrator.Worker),
	}
	for _, opt := range opts {
		opt(controller)
	}
	return controller
}

func (c *WorkerLifecycleController) Apply(ctx context.Context, settings []config.WorkerSettings) ([]WorkerLifecycleEvent, error) {
	if c == nil {
		return nil, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	desired, err := c.registry.BuildWorkers(settings)
	if err != nil {
		return []WorkerLifecycleEvent{{Kind: "error", Error: err.Error()}}, err
	}
	return c.applyWorkers(ctx, desired)
}

func (c *WorkerLifecycleController) ApplyDiscovered(ctx context.Context, settings []config.WorkerSettings) ([]WorkerLifecycleEvent, error) {
	if c == nil {
		return nil, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(settings) == 0 {
		return c.applyWorkers(ctx, nil)
	}
	desired, err := c.registry.BuildWorkers(settings)
	if err != nil {
		return []WorkerLifecycleEvent{{Kind: "error", Error: err.Error()}}, err
	}
	return c.applyWorkers(ctx, desired)
}

func (c *WorkerLifecycleController) applyWorkers(ctx context.Context, desired []orchestrator.Worker) ([]WorkerLifecycleEvent, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	current := workersByName(c.pool.Workers())
	desiredByName := workersByName(desired)
	conflictEvents, conflictErr := c.drainConflictingRetiredLocked(ctx, desiredByName)
	if conflictErr != nil {
		return conflictEvents, conflictErr
	}
	desired = preferCurrentWorkers(current, desired)
	desiredByName = workersByName(desired)
	events := append([]WorkerLifecycleEvent(nil), conflictEvents...)
	events = append(events, WorkerLifecycleEvent{Kind: "applied", WorkerCount: len(desired)})

	retiring := make(map[string]orchestrator.Worker, len(c.retired))
	for name, worker := range c.retired {
		retiring[name] = worker
	}
	for name, worker := range current {
		if _, keep := desiredByName[name]; keep {
			continue
		}
		c.retired[name] = worker
		retiring[name] = worker
		events = append(events, WorkerLifecycleEvent{Kind: "retiring", WorkerName: name})
	}

	c.pool.UpdateWorkers(desired)

	drainEvents, drainErr := c.drainRetiredLocked(ctx, retiring)
	events = append(events, drainEvents...)
	var err error
	if drainErr != nil && err == nil {
		err = drainErr
	}
	return events, err
}

func (c *WorkerLifecycleController) drainConflictingRetiredLocked(ctx context.Context, desired map[string]orchestrator.Worker) ([]WorkerLifecycleEvent, error) {
	var events []WorkerLifecycleEvent
	for name, worker := range c.retired {
		if _, conflict := desired[name]; !conflict {
			continue
		}
		drainEvents, err := c.drainAndDestroy(ctx, worker)
		events = append(events, drainEvents...)
		if err != nil {
			return events, fmt.Errorf("worker %s is pending retirement; cannot reuse name yet: %w", name, err)
		}
	}
	return events, nil
}

func (c *WorkerLifecycleController) DrainRetired(ctx context.Context) ([]WorkerLifecycleEvent, error) {
	if c == nil {
		return nil, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.drainRetiredLocked(ctx, c.retired)
}

func (c *WorkerLifecycleController) drainRetiredLocked(ctx context.Context, retired map[string]orchestrator.Worker) ([]WorkerLifecycleEvent, error) {
	var events []WorkerLifecycleEvent
	var err error
	for _, worker := range retired {
		drainEvents, destroyErr := c.drainAndDestroy(ctx, worker)
		events = append(events, drainEvents...)
		if destroyErr != nil && err == nil {
			err = destroyErr
		}
	}
	return events, err
}

func (c *WorkerLifecycleController) drainAndDestroy(ctx context.Context, worker orchestrator.Worker) ([]WorkerLifecycleEvent, error) {
	if worker == nil {
		return nil, nil
	}
	name := worker.Name()
	deadline := time.Now().Add(c.drainTimeout)
	for {
		if err := ctx.Err(); err != nil {
			return []WorkerLifecycleEvent{{Kind: "retire_failed", WorkerName: name, Error: err.Error()}}, err
		}
		if c.pool.InFlight()[name] == 0 {
			if err := c.destroyWorker(worker); err != nil {
				return []WorkerLifecycleEvent{{Kind: "retire_failed", WorkerName: name, Error: err.Error()}}, err
			}
			delete(c.retired, name)
			return []WorkerLifecycleEvent{{Kind: "retired", WorkerName: name}}, nil
		}
		if time.Now().After(deadline) {
			err := fmt.Errorf("worker %s did not drain before timeout", name)
			return []WorkerLifecycleEvent{{Kind: "retire_pending", WorkerName: name, Error: err.Error()}}, err
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func (c *WorkerLifecycleController) destroyWorker(worker orchestrator.Worker) error {
	if c.destroy != nil {
		return c.destroy(worker)
	}
	if destroyer, ok := worker.(interface{ Destroy() error }); ok {
		return destroyer.Destroy()
	}
	if closer, ok := worker.(interface{ Close() error }); ok {
		return closer.Close()
	}
	return nil
}

func workersByName(workers []orchestrator.Worker) map[string]orchestrator.Worker {
	result := make(map[string]orchestrator.Worker, len(workers))
	for _, worker := range workers {
		if worker == nil || worker.Name() == "" {
			continue
		}
		result[worker.Name()] = worker
	}
	return result
}

func preferCurrentWorkers(current map[string]orchestrator.Worker, desired []orchestrator.Worker) []orchestrator.Worker {
	if len(desired) == 0 || len(current) == 0 {
		return desired
	}
	result := make([]orchestrator.Worker, 0, len(desired))
	for _, worker := range desired {
		if worker == nil {
			continue
		}
		if existing := current[worker.Name()]; existing != nil {
			result = append(result, existing)
			continue
		}
		result = append(result, worker)
	}
	return result
}
