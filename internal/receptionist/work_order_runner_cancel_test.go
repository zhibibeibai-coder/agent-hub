package receptionist

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
)

func TestWorkOrderRunnerCancelInterruptsRunningExecutor(t *testing.T) {
	store := NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json"))
	task := store.Create("long running task", "E:\\repo", RouteDecision{TaskType: "general", Route: "hub:auto"})
	started := make(chan struct{})
	canceled := make(chan struct{})

	runner := NewWorkOrderRunner(store, nil, nil, WithWorkOrderHeartbeatInterval(time.Millisecond), WithWorkOrderExecutor(func(ctx context.Context, task *WorkOrder) (*orchestrator.RunResult, error) {
		close(started)
		<-ctx.Done()
		close(canceled)
		return nil, ctx.Err()
	}))

	done := make(chan error, 1)
	go func() {
		done <- runner.Run(context.Background(), task.ID)
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("executor did not start")
	}

	if !runner.Cancel(task.ID, "Canceled from task hall.") {
		t.Fatal("expected running task to be cancelable")
	}
	select {
	case <-canceled:
	case <-time.After(time.Second):
		t.Fatal("executor did not observe context cancellation")
	}
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("runner did not finish after cancellation")
	}

	stored, _ := store.Get(task.ID)
	if stored.Status != "interrupted" || stored.Err != context.Canceled.Error() || stored.FinishedAt.IsZero() {
		t.Fatalf("canceled task should be marked interrupted with evidence, got %#v", stored)
	}
	if runner.Cancel(task.ID, "again") {
		t.Fatal("completed interrupted task should not remain cancelable")
	}
}
