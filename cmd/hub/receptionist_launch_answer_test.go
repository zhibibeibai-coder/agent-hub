package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func TestReceptionistTaskAnswerIncludesLaunchLifecycleStatus(t *testing.T) {
	dir := t.TempDir()
	statusPath := filepath.Join(dir, "launch-status.json")
	status := worker.NewWorkerLaunchStatusStore(statusPath).WithClock(func() time.Time {
		return time.Unix(20, 0)
	})
	req := worker.WorkerLaunchRequest{
		ID:        "req-answer",
		Backend:   types.BackendSandbox,
		AgentRole: "tester",
		CreatedAt: time.Unix(10, 0),
	}
	if err := status.RecordLaunchAttempt(context.Background(), req, "launch-sandbox"); err != nil {
		t.Fatal(err)
	}
	if err := status.RecordLaunchFailure(context.Background(), req, "launch-sandbox", errors.New("cube unavailable")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("WORKER_LAUNCH_STATUS_PATH", statusPath)

	shell := &receptionistShell{
		store: receptionistpolicy.NewWorkOrderStore(filepath.Join(dir, "state.json")),
	}
	task := shell.store.Create("needs sandbox worker", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "software-development", Route: "hub:auto"})
	shell.store.Update(task.ID, func(task *workOrder) {
		task.Status = "completed"
		task.Result = &orchestrator.RunResult{Errors: []string{"code: no worker available; launch_request=req-answer"}}
	})

	answer := shell.renderTaskAnswer(task.ID, receptionistpolicy.DeskActionExplainTask)

	for _, want := range []string{
		"launch_request=req-answer",
		"worker_launch_status:",
		"req-answer: state=failed | worker=launch-sandbox | backend=sandbox | role=tester | harness=test | capabilities=read_fs,execute_commands | attempts=1 | last_error=cube unavailable",
	} {
		if !strings.Contains(answer, want) {
			t.Fatalf("answer missing %q:\n%s", want, answer)
		}
	}
}
