package receptionist

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
)

func TestWorkOrderDaemonDispatchesOnlyQueuedSafeTasks(t *testing.T) {
	store := NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json"))
	queued := store.Create("queued task", "E:\\repo", RouteDecision{TaskType: "general", Route: "hub:auto"})
	waiting := store.Create("waiting task", "E:\\repo", RouteDecision{TaskType: "general", Route: "hub:auto"})
	store.Update(waiting.ID, func(task *WorkOrder) {
		task.Status = "waiting"
		task.WaitingOn = "approval"
	})

	done := make(chan int, 1)
	runner := NewWorkOrderRunner(store, nil, nil, WithWorkOrderExecutor(func(ctx context.Context, task *WorkOrder) (*orchestrator.RunResult, error) {
		done <- task.ID
		return &orchestrator.RunResult{
			Goal:        task.Goal,
			NodeOutput:  map[string]string{"n1": "done"},
			FinalOutput: "done",
		}, nil
	}))
	daemon := NewWorkOrderDaemon(store, runner)

	started := daemon.DispatchQueued(context.Background())
	if len(started) != 1 || started[0] != queued.ID {
		t.Fatalf("expected only queued task to dispatch, got %#v", started)
	}

	select {
	case id := <-done:
		if id != queued.ID {
			t.Fatalf("unexpected executed task id: %d", id)
		}
	case <-time.After(time.Second):
		t.Fatal("queued task was not executed")
	}

	queuedTask := waitForTaskStatus(t, store, queued.ID, "completed")
	if queuedTask.Status != "completed" {
		t.Fatalf("queued task was not completed: %#v", queuedTask)
	}
	waitingTask, _ := store.Get(waiting.ID)
	if waitingTask.Status != "waiting" {
		t.Fatalf("waiting task should not be dispatched: %#v", waitingTask)
	}
}

func waitForTaskStatus(t *testing.T, store *WorkOrderStore, taskID int, status string) *WorkOrder {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		task, _ := store.Get(taskID)
		if task != nil && task.Status == status {
			return task
		}
		time.Sleep(10 * time.Millisecond)
	}
	task, _ := store.Get(taskID)
	t.Fatalf("timed out waiting for task #%d status %q, got %#v", taskID, status, task)
	return nil
}

func TestWorkOrderDaemonReloadsAndResumesStaleRunningTasks(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "state.json")
	data, err := json.Marshal(workOrderPersist{
		NextTaskID: 1,
		Foreground: 1,
		Tasks: []*WorkOrder{{
			ID:            1,
			Goal:          "stale running task",
			Status:        "running",
			LastHeartbeat: time.Now().Add(-3 * time.Minute),
			StartedAt:     time.Now().Add(-10 * time.Minute),
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath, data, 0644); err != nil {
		t.Fatal(err)
	}

	store := NewWorkOrderStore(statePath)
	done := make(chan int, 1)
	runner := NewWorkOrderRunner(store, nil, nil, WithWorkOrderExecutor(func(ctx context.Context, task *WorkOrder) (*orchestrator.RunResult, error) {
		done <- task.ID
		return &orchestrator.RunResult{
			Goal:        task.Goal,
			NodeOutput:  map[string]string{"n1": "resumed"},
			FinalOutput: "resumed",
		}, nil
	}))
	daemon := NewWorkOrderDaemon(store, runner, WithWorkOrderDaemonHeartbeatTTL(time.Minute))

	report := daemon.Load()
	if report.Resumed != 1 {
		t.Fatalf("expected stale running task to be queued on load, got %#v", report)
	}
	started := daemon.DispatchQueued(context.Background())
	if len(started) != 1 || started[0] != 1 {
		t.Fatalf("expected resumed task to dispatch, got %#v", started)
	}

	select {
	case id := <-done:
		if id != 1 {
			t.Fatalf("unexpected executed task id: %d", id)
		}
	case <-time.After(time.Second):
		t.Fatal("resumed task was not executed")
	}
}

func TestWorkOrderDaemonDispatchesHigherPriorityQueuedTasksFirst(t *testing.T) {
	store := NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json"))
	low := store.Create("low priority", "E:\\repo", RouteDecision{TaskType: "general", Route: "hub:auto"})
	high := store.Create("high priority", "E:\\repo", RouteDecision{TaskType: "general", Route: "hub:auto"})
	if _, ok := store.Focus(low.ID); !ok {
		t.Fatal("expected low task to be focusable")
	}

	done := make(chan int, 2)
	runner := NewWorkOrderRunner(store, nil, nil, WithWorkOrderExecutor(func(ctx context.Context, task *WorkOrder) (*orchestrator.RunResult, error) {
		done <- task.ID
		return &orchestrator.RunResult{
			Goal:        task.Goal,
			NodeOutput:  map[string]string{"n1": "done"},
			FinalOutput: "done",
		}, nil
	}))
	daemon := NewWorkOrderDaemon(store, runner)

	started := daemon.DispatchQueued(context.Background())
	if len(started) != 2 || started[0] != low.ID || started[1] != high.ID {
		t.Fatalf("expected focused task to dispatch first, got %#v", started)
	}
}

func TestWorkOrderDaemonDispatchHonorsMaxInFlight(t *testing.T) {
	store := NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json"))
	first := store.Create("first queued task", "E:\\repo", RouteDecision{TaskType: "general", Route: "hub:auto"})
	second := store.Create("second queued task", "E:\\repo", RouteDecision{TaskType: "general", Route: "hub:auto"})
	third := store.Create("third queued task", "E:\\repo", RouteDecision{TaskType: "general", Route: "hub:auto"})

	startedExec := make(chan int, 3)
	release := make(chan struct{})
	runner := NewWorkOrderRunner(store, nil, nil, WithWorkOrderExecutor(func(ctx context.Context, task *WorkOrder) (*orchestrator.RunResult, error) {
		startedExec <- task.ID
		select {
		case <-release:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		return &orchestrator.RunResult{
			Goal:        task.Goal,
			NodeOutput:  map[string]string{"n1": "done"},
			FinalOutput: "done",
		}, nil
	}))
	daemon := NewWorkOrderDaemon(store, runner, WithWorkOrderDaemonMaxInFlight(2))

	started := daemon.DispatchQueued(context.Background())
	if len(started) != 2 || started[0] != third.ID || started[1] != second.ID {
		t.Fatalf("expected only the two highest-priority tasks to dispatch under max-in-flight, got %#v", started)
	}
	waitForExecutedTaskIDSet(t, startedExec, third.ID, second.ID)

	if again := daemon.DispatchQueued(context.Background()); len(again) != 0 {
		t.Fatalf("expected capacity guard to hold remaining task while two are in flight, got %#v", again)
	}

	close(release)
	waitForTaskStatus(t, store, second.ID, "completed")
	waitForTaskStatus(t, store, third.ID, "completed")

	started = daemon.DispatchQueued(context.Background())
	if len(started) != 1 || started[0] != first.ID {
		t.Fatalf("expected remaining task to dispatch after capacity frees, got %#v", started)
	}
	waitForExecutedTaskIDSet(t, startedExec, first.ID)
}

func TestWorkOrderDaemonRecoversTaskPanicAndMarksFailed(t *testing.T) {
	store := NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json"))
	queued := store.Create("panic task", "E:\\repo", RouteDecision{TaskType: "general", Route: "hub:auto"})
	events := make(chan WorkOrderDaemonEvent, 4)
	runner := NewWorkOrderRunner(store, nil, nil, WithWorkOrderExecutor(func(ctx context.Context, task *WorkOrder) (*orchestrator.RunResult, error) {
		panic("boom")
	}))
	daemon := NewWorkOrderDaemon(store, runner, WithWorkOrderDaemonEvents(func(event WorkOrderDaemonEvent) {
		events <- event
	}))

	started := daemon.DispatchQueued(context.Background())
	if len(started) != 1 || started[0] != queued.ID {
		t.Fatalf("expected panic task to dispatch, got %#v", started)
	}

	foundPanic := false
	deadline := time.After(time.Second)
	for !foundPanic {
		select {
		case event := <-events:
			foundPanic = event.TaskID == queued.ID && event.Kind == "panic"
		case <-deadline:
			t.Fatal("daemon did not emit panic recovery event")
		}
	}
	task, _ := store.Get(queued.ID)
	if task.Status != "failed" || !strings.Contains(task.Err, "boom") {
		t.Fatalf("expected panic task to be marked failed, got %#v", task)
	}
}

func waitForExecutedTaskIDSet(t *testing.T, ch <-chan int, want ...int) {
	t.Helper()
	remaining := make(map[int]struct{}, len(want))
	for _, expected := range want {
		remaining[expected] = struct{}{}
	}
	for range want {
		select {
		case got := <-ch:
			if _, ok := remaining[got]; !ok {
				t.Fatalf("unexpected executed task #%d, remaining expected=%#v", got, remaining)
			}
			delete(remaining, got)
		case <-time.After(time.Second):
			t.Fatalf("timed out waiting for executed task set %#v", remaining)
		}
	}
}
