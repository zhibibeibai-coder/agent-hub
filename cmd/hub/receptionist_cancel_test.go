package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
)

func TestReceptionistHelpShowsCancelCommand(t *testing.T) {
	shell := &receptionistShell{}
	if !strings.Contains(shell.renderHelp(), "/cancel <id>") {
		t.Fatalf("help should advertise cancel command:\n%s", shell.renderHelp())
	}
}

func TestReceptionistCancelQueuedTaskFromTaskHall(t *testing.T) {
	shell := &receptionistShell{
		store: receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json")),
	}
	task := shell.store.Create("queued task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/cancel 1") {
			t.Fatal("expected /cancel to be handled")
		}
	})
	if !strings.Contains(out, "canceled before execution") {
		t.Fatalf("cancel output missing queued cancellation evidence:\n%s", out)
	}
	stored, _ := shell.store.Get(task.ID)
	if stored.Status != "interrupted" || stored.Err == "" {
		t.Fatalf("queued cancel should mark task interrupted, got %#v", stored)
	}
}

func TestReceptionistCancelRunningTaskPropagatesToRunner(t *testing.T) {
	store := receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json"))
	task := store.Create("running task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})
	started := make(chan struct{})
	runner := receptionistpolicy.NewWorkOrderRunner(store, nil, nil, receptionistpolicy.WithWorkOrderExecutor(func(ctx context.Context, task *receptionistpolicy.WorkOrder) (*orchestrator.RunResult, error) {
		close(started)
		<-ctx.Done()
		return nil, ctx.Err()
	}))
	shell := &receptionistShell{store: store, runner: runner}

	done := make(chan error, 1)
	go func() {
		done <- runner.Run(context.Background(), task.ID)
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("runner did not start")
	}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/cancel 1") {
			t.Fatal("expected /cancel to be handled")
		}
	})
	if !strings.Contains(out, "cancellation requested") {
		t.Fatalf("running cancel output missing request confirmation:\n%s", out)
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("runner did not stop after CLI cancellation")
	}
	stored, _ := store.Get(task.ID)
	if stored.Status != "interrupted" {
		t.Fatalf("running cancel should mark interrupted, got %#v", stored)
	}
}
