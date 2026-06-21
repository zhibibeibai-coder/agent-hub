package receptionist

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"
)

const DefaultWorkOrderDaemonPollInterval = 5 * time.Second

type WorkOrderDaemonEvent struct {
	TaskID int
	Kind   string
}

type WorkOrderDaemon struct {
	store               *WorkOrderStore
	runner              *WorkOrderRunner
	pollInterval        time.Duration
	runningHeartbeatTTL time.Duration
	maxInFlight         int
	onEvent             func(WorkOrderDaemonEvent)

	mu       sync.Mutex
	inFlight map[int]struct{}
}

type WorkOrderDaemonOption func(*WorkOrderDaemon)

func NewWorkOrderDaemon(store *WorkOrderStore, runner *WorkOrderRunner, opts ...WorkOrderDaemonOption) *WorkOrderDaemon {
	d := &WorkOrderDaemon{
		store:               store,
		runner:              runner,
		pollInterval:        DefaultWorkOrderDaemonPollInterval,
		runningHeartbeatTTL: 2 * time.Minute,
		maxInFlight:         -1,
		inFlight:            make(map[int]struct{}),
	}
	for _, opt := range opts {
		opt(d)
	}
	return d
}

func WithWorkOrderDaemonPollInterval(interval time.Duration) WorkOrderDaemonOption {
	return func(d *WorkOrderDaemon) {
		if interval > 0 {
			d.pollInterval = interval
		}
	}
}

func WithWorkOrderDaemonHeartbeatTTL(ttl time.Duration) WorkOrderDaemonOption {
	return func(d *WorkOrderDaemon) {
		d.runningHeartbeatTTL = ttl
	}
}

func WithWorkOrderDaemonEvents(onEvent func(WorkOrderDaemonEvent)) WorkOrderDaemonOption {
	return func(d *WorkOrderDaemon) {
		d.onEvent = onEvent
	}
}

func WithWorkOrderDaemonMaxInFlight(max int) WorkOrderDaemonOption {
	return func(d *WorkOrderDaemon) {
		if max >= 0 {
			d.maxInFlight = max
		}
	}
}

func (d *WorkOrderDaemon) Load() WorkOrderLoadReport {
	if d == nil || d.store == nil {
		return WorkOrderLoadReport{}
	}
	return d.store.LoadWithOptions(WorkOrderLoadOptions{
		RunningHeartbeatTTL: d.runningHeartbeatTTL,
	})
}

func (d *WorkOrderDaemon) Run(ctx context.Context) error {
	if d == nil {
		return nil
	}
	d.Load()
	d.DispatchQueued(ctx)

	ticker := time.NewTicker(d.pollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			d.Load()
			d.DispatchQueued(ctx)
		}
	}
}

func (d *WorkOrderDaemon) DispatchQueued(ctx context.Context) []int {
	if d == nil || d.store == nil || d.runner == nil {
		return nil
	}
	snapshot := d.store.Snapshot()
	sort.SliceStable(snapshot.Tasks, func(i, j int) bool {
		if snapshot.Tasks[i].Priority == snapshot.Tasks[j].Priority {
			return snapshot.Tasks[i].ID < snapshot.Tasks[j].ID
		}
		return snapshot.Tasks[i].Priority > snapshot.Tasks[j].Priority
	})
	started := make([]int, 0)
	for _, task := range snapshot.Tasks {
		if task.Status != "queued" || task.WaitingOn != "" {
			continue
		}
		if !d.markInFlight(task.ID) {
			continue
		}
		started = append(started, task.ID)
		d.emit(WorkOrderDaemonEvent{TaskID: task.ID, Kind: "dispatched"})
		go func(taskID int) {
			defer d.clearInFlight(taskID)
			defer d.recoverTaskPanic(taskID)
			_ = d.runner.Run(ctx, taskID)
		}(task.ID)
	}
	return started
}

func (d *WorkOrderDaemon) recoverTaskPanic(taskID int) {
	recovered := recover()
	if recovered == nil {
		return
	}
	message := fmt.Sprintf("work order daemon recovered panic: %v", recovered)
	if d.store != nil {
		d.store.Update(taskID, func(task *WorkOrder) {
			task.Status = "failed"
			task.Err = message
			task.Summary = "Execution panicked in the background daemon. The work order needs inspection before continuing."
			task.FinishedAt = time.Now()
			task.LastHeartbeat = time.Now()
		})
	}
	d.emit(WorkOrderDaemonEvent{TaskID: taskID, Kind: "panic"})
}

func (d *WorkOrderDaemon) markInFlight(taskID int) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, ok := d.inFlight[taskID]; ok {
		return false
	}
	if d.maxInFlight >= 0 && len(d.inFlight) >= d.maxInFlight {
		return false
	}
	d.inFlight[taskID] = struct{}{}
	return true
}

func (d *WorkOrderDaemon) clearInFlight(taskID int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.inFlight, taskID)
}

func (d *WorkOrderDaemon) emit(event WorkOrderDaemonEvent) {
	if d.onEvent != nil {
		d.onEvent(event)
	}
}
