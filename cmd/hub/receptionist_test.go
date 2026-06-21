package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func TestReceptionistNaturalLanguageDeskActionsRenderTaskState(t *testing.T) {
	shell := &receptionistShell{
		store: receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json")),
	}
	task1 := shell.store.Create("completed research", "E:\\claude skill\\agent-hub", receptionistpolicy.RouteDecision{TaskType: "deep-research", Route: "dag:three-way-research"})
	shell.store.Update(task1.ID, func(task *workOrder) {
		task.Status = "completed"
		task.CreatedAt = time.Now()
		task.Summary = "done"
		task.SessionID = "session-1"
		task.Artifacts = map[string]string{"report": filepath.Join("outputs", "report.md")}
		task.ResumeCount = 1
	})
	task2 := shell.store.Create("waiting deploy", "E:\\claude skill\\agent-hub", receptionistpolicy.RouteDecision{TaskType: "software-development", Route: "dag:software-watch"})
	shell.store.Update(task2.ID, func(task *workOrder) {
		task.Status = "waiting"
		task.CreatedAt = time.Now()
		task.WaitingOn = "push has external side effects"
		task.Summary = "needs approval"
	})

	hall := captureStdout(t, func() {
		if !shell.handleBuiltIn("show tasks") {
			t.Fatal("expected natural-language task hall command to be handled")
		}
	})
	if !strings.Contains(hall, "Task Hall") || !strings.Contains(hall, "#2 [foreground]") {
		t.Fatalf("task hall output missing expected task state:\n%s", hall)
	}

	detail := captureStdout(t, func() {
		if !shell.handleBuiltIn("show progress for task 2") {
			t.Fatal("expected natural-language task detail command to be handled")
		}
	})
	if !strings.Contains(detail, "Work Order #2") || !strings.Contains(detail, "waiting_on: push has external side effects") {
		t.Fatalf("task detail output missing expected fields:\n%s", detail)
	}
}

func TestReceptionistLoadReportsRecoveredWorkOrders(t *testing.T) {
	store := receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json"))
	task := store.Create("waiting approval", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "software-development", Route: "dag:software-watch"})
	store.Update(task.ID, func(task *workOrder) {
		task.Status = "waiting"
		task.WaitingOn = "push has external side effects"
	})
	shell := &receptionistShell{store: store}

	output := captureStdout(t, func() {
		resumeIDs := shell.load()
		if len(resumeIDs) != 0 {
			t.Fatalf("waiting tasks must not auto-resume, got %#v", resumeIDs)
		}
	})
	if !strings.Contains(output, "1 task(s) are still waiting for approval") {
		t.Fatalf("load output did not mention waiting task:\n%s", output)
	}
}

func TestReceptionistNaturalLanguageTaskQuestions(t *testing.T) {
	shell := &receptionistShell{
		store: receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json")),
	}
	task := shell.store.Create("failed experiment", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "research-paper", Route: "pipeline:science-paper"})
	shell.store.Update(task.ID, func(task *workOrder) {
		task.Status = "failed"
		task.Err = "sandbox unavailable"
		task.SessionID = "session-7"
		task.BaselineCheckpointID = "ckpt-0"
		task.Artifacts = map[string]string{"report": filepath.Join("outputs", "report.md")}
		task.NodeCheckpoints = map[string]string{"experiment": "ckpt-1"}
		task.NodeSessions = map[string]string{"experiment": "session-7/experiment"}
		task.NodeBackends = map[string]types.BackendType{"experiment": types.BackendSandbox}
		task.Result = &orchestrator.RunResult{Errors: []string{"experiment: process exited 1"}}
	})

	explanation := captureStdout(t, func() {
		if !shell.handleBuiltIn("why did task 1 stop") {
			t.Fatal("expected natural-language explanation command to be handled")
		}
	})
	if !strings.Contains(explanation, "sandbox unavailable") || !strings.Contains(explanation, "recorded_errors") {
		t.Fatalf("explanation output missing expected context:\n%s", explanation)
	}

	artifacts := captureStdout(t, func() {
		if !shell.handleBuiltIn("show artifacts for task 1") {
			t.Fatal("expected natural-language artifact command to be handled")
		}
	})
	if !strings.Contains(artifacts, "Artifacts for task #1") || !strings.Contains(artifacts, "report.md") {
		t.Fatalf("artifact output missing expected refs:\n%s", artifacts)
	}
}

func TestReceptionistNaturalLanguageMailbox(t *testing.T) {
	shell := &receptionistShell{
		store: receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json")),
	}
	completed := shell.store.Create("completed report", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "deep-research", Route: "dag:three-way-research"})
	shell.store.Update(completed.ID, func(task *workOrder) {
		task.Status = "completed"
		task.Summary = "report ready"
		task.Artifacts = map[string]string{"report": filepath.Join("outputs", "report.md")}
	})
	waiting := shell.store.Create("deploy report", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "software-development", Route: "dag:software-watch"})
	shell.store.Update(waiting.ID, func(task *workOrder) {
		task.Status = "waiting"
		task.WaitingOn = "deployment has external side effects"
	})

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("show result mailbox") {
			t.Fatal("expected natural-language mailbox command to be handled")
		}
	})
	if !strings.Contains(out, "Result Mailbox") ||
		!strings.Contains(out, "completed: 1") ||
		!strings.Contains(out, "waiting: 1") ||
		!strings.Contains(out, "deployment has external side effects") {
		t.Fatalf("mailbox output missing expected task state:\n%s", out)
	}
}

func TestReceptionistEventsCommandRendersRecentAndCursorUpdates(t *testing.T) {
	shell := &receptionistShell{
		store: receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json")),
	}
	task := shell.store.Create("evented task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})
	created, _ := shell.store.Get(task.ID)
	if len(created.Timeline) != 1 {
		t.Fatalf("expected created timeline event, got %#v", created.Timeline)
	}
	firstCursor := receptionistpolicy.FormatNotificationCursor(created.Timeline[0].Sequence)
	shell.store.Update(task.ID, func(task *workOrder) {
		task.Status = "completed"
		task.Summary = "done"
	})

	recent := captureStdout(t, func() {
		if !shell.handleBuiltIn("/events") {
			t.Fatal("expected /events command to be handled")
		}
	})
	if !strings.Contains(recent, "Work Order Events") || !strings.Contains(recent, "status_changed") {
		t.Fatalf("recent events output missing expected state:\n%s", recent)
	}

	incremental := captureStdout(t, func() {
		if !shell.handleBuiltIn("/events " + firstCursor) {
			t.Fatal("expected cursor events command to be handled")
		}
	})
	if strings.Contains(incremental, "created") || !strings.Contains(incremental, "completed") {
		t.Fatalf("cursor events should only include newer updates:\n%s", incremental)
	}
}

func TestReceptionistNotificationOutboxWritesDaemonEvents(t *testing.T) {
	dir := t.TempDir()
	shellStore := receptionistpolicy.NewWorkOrderStore(filepath.Join(dir, "state.json"))
	shellStore.Create("outbox task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	outboxPath := filepath.Join(dir, "events.jsonl")
	startNotificationOutbox(ctx, shellStore, receptionistDaemonOptions{
		OutboxPath:       outboxPath,
		NotificationPoll: 10 * time.Millisecond,
	})

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		data, err := os.ReadFile(outboxPath)
		if err == nil && strings.Contains(string(data), `"kind":"created"`) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("notification outbox did not write created event")
}

func TestReceptionistStatusFileWritesDaemonSnapshot(t *testing.T) {
	dir := t.TempDir()
	store := receptionistpolicy.NewWorkOrderStore(filepath.Join(dir, "state.json"))
	store.Create("status task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	statusPath := filepath.Join(dir, "status.json")
	startWorkOrderStatusFile(ctx, store, nil, receptionistDaemonOptions{
		StatusPath: statusPath,
		StatusPoll: 10 * time.Millisecond,
	})

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		data, err := os.ReadFile(statusPath)
		if err == nil && strings.Contains(string(data), `"queued": 1`) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("status file did not record queued task")
}

func TestReceptionistStatusFileIncludesWorkerFleetSnapshot(t *testing.T) {
	dir := t.TempDir()
	store := receptionistpolicy.NewWorkOrderStore(filepath.Join(dir, "state.json"))
	store.Create("status task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})
	pool := worker.NewPool([]orchestrator.Worker{
		worker.NewGoroutineWorker("goroutine-1", nil),
	}, worker.PoolConfig{Size: 2})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	statusPath := filepath.Join(dir, "status.json")
	startWorkOrderStatusFile(ctx, store, pool, receptionistDaemonOptions{
		StatusPath: statusPath,
		StatusPoll: 10 * time.Millisecond,
	})

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		data, err := os.ReadFile(statusPath)
		if err == nil &&
			strings.Contains(string(data), `"worker_fleet"`) &&
			strings.Contains(string(data), `"daemon_max_in_flight": 2`) &&
			strings.Contains(string(data), `"name": "goroutine-1"`) &&
			strings.Contains(string(data), `"supports_goroutine": true`) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("status file did not record worker fleet snapshot")
}

func TestReceptionistTaskQuestionFocusesForegroundPriority(t *testing.T) {
	shell := &receptionistShell{
		store: receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json")),
	}
	task1 := shell.store.Create("first task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})
	task2 := shell.store.Create("second task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})
	before := shell.store.Snapshot()
	if before.Foreground != task2.ID {
		t.Fatalf("newest task should start foreground, got %#v", before)
	}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("show progress for task 1") {
			t.Fatal("expected natural-language task detail command to be handled")
		}
	})
	after := shell.store.Snapshot()
	if after.Foreground != task1.ID {
		t.Fatalf("task detail should focus task 1, got %#v", after)
	}
	focused, _ := shell.store.Get(task1.ID)
	previous, _ := shell.store.Get(task2.ID)
	if focused.Priority <= previous.Priority {
		t.Fatalf("focused task should outrank prior foreground: focused=%#v previous=%#v", focused, previous)
	}
	if !strings.Contains(out, "priority:") {
		t.Fatalf("task detail should show priority:\n%s", out)
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w

	fn()

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	os.Stdout = old
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}
