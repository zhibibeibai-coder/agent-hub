package receptionist

import (
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestRenderWorkOrderAnswerWithLaunchStatusesExplainsRequestState(t *testing.T) {
	task := &WorkOrder{
		ID:     9,
		Status: "completed",
		Result: &orchestrator.RunResult{Errors: []string{
			"code: no worker available; launch_request=req-1",
			"review: no worker available; launch_request=req-1",
		}},
	}

	answer := RenderWorkOrderAnswerWithLaunchStatuses(task, DeskActionExplainTask, []WorkOrderLaunchStatus{{
		RequestID:         "req-1",
		State:             "failed",
		WorkerName:        "launch-code-goroutine",
		Backend:           types.BackendGoroutine,
		AgentRole:         "coder",
		Harness:           "coder",
		CapabilityProfile: "read_fs,write_fs",
		Attempts:          2,
		LastError:         "launcher unavailable",
	}})

	for _, want := range []string{
		"completed with recorded errors",
		"launch_request=req-1",
		"worker_launch_status:",
		"req-1: state=failed | worker=launch-code-goroutine | backend=goroutine | role=coder | harness=coder | capabilities=read_fs,write_fs | attempts=2 | last_error=launcher unavailable",
	} {
		if !strings.Contains(answer, want) {
			t.Fatalf("answer missing %q:\n%s", want, answer)
		}
	}
	if strings.Count(answer, "req-1: state=failed") != 1 {
		t.Fatalf("duplicate launch requests should render once:\n%s", answer)
	}
}

func TestRenderWorkOrderAnswerWithLaunchStatusesShowsMissingHarness(t *testing.T) {
	task := &WorkOrder{
		ID:     12,
		Status: "failed",
		Result: &orchestrator.RunResult{Errors: []string{"code: no worker available; launch_request=req-mystery"}},
	}

	answer := RenderWorkOrderAnswerWithLaunchStatuses(task, DeskActionShowFailures, []WorkOrderLaunchStatus{{
		RequestID:         "req-mystery",
		State:             "launching",
		Backend:           types.BackendSandbox,
		AgentRole:         "mystery | role",
		Harness:           "missing",
		CapabilityProfile: "none",
	}})

	want := "req-mystery: state=launching | backend=sandbox | role=mystery / role | harness=missing | capabilities=none"
	if !strings.Contains(answer, want) {
		t.Fatalf("answer should show fail-closed launch contract %q:\n%s", want, answer)
	}
}

func TestRenderWorkOrderAnswerWithLaunchStatusesMatchesSafeLaunchRequestID(t *testing.T) {
	const safeID = "taskwithspacespipeunsafe-codeabranch-123-1"
	task := &WorkOrder{
		ID:     13,
		Status: "failed",
		Result: &orchestrator.RunResult{Errors: []string{
			"code/a | branch: no worker available; launch_request=" + safeID,
		}},
	}

	answer := RenderWorkOrderAnswerWithLaunchStatuses(task, DeskActionShowFailures, []WorkOrderLaunchStatus{{
		RequestID:  safeID,
		State:      "launched",
		WorkerName: "launch-codeabranch-sandbox-" + safeID,
		Backend:    types.BackendSandbox,
		AgentRole:  "coder",
		Harness:    "coder",
	}})

	want := safeID + ": state=launched | worker=launch-codeabranch-sandbox-" + safeID + " | backend=sandbox | role=coder | harness=coder"
	if !strings.Contains(answer, want) {
		t.Fatalf("answer should match safe launch request id %q:\n%s", want, answer)
	}
}

func TestRenderWorkOrderAnswerWithLaunchStatusesLeavesUnmatchedAnswerAlone(t *testing.T) {
	task := &WorkOrder{
		ID:     10,
		Status: "failed",
		Result: &orchestrator.RunResult{Errors: []string{"code: no worker available; launch_request=req-missing"}},
	}

	answer := RenderWorkOrderAnswerWithLaunchStatuses(task, DeskActionShowFailures, []WorkOrderLaunchStatus{{
		RequestID: "other-request",
		State:     "launched",
	}})

	if strings.Contains(answer, "worker_launch_status:") {
		t.Fatalf("unmatched launch statuses should not be appended:\n%s", answer)
	}
	if !strings.Contains(answer, "launch_request=req-missing") {
		t.Fatalf("base answer should still preserve recorded error:\n%s", answer)
	}
}

func TestRenderWorkOrderAnswerWithLaunchStatusesCompactsLastError(t *testing.T) {
	task := &WorkOrder{
		ID:     11,
		Status: "failed",
		Result: &orchestrator.RunResult{Errors: []string{"code: no worker available; launch_request=req-long"}},
	}
	longError := strings.Repeat("x", 220)

	answer := RenderWorkOrderAnswerWithLaunchStatuses(task, DeskActionShowFailures, []WorkOrderLaunchStatus{{
		RequestID: "req-long",
		State:     "failed",
		LastError: "first line\nsecond\tline " + longError,
	}})

	if strings.Contains(answer, "last_error=first line\n") || strings.Contains(answer, "second\tline") {
		t.Fatalf("last_error should be compacted to one line:\n%s", answer)
	}
	if !strings.Contains(answer, "last_error=first line second line ") || !strings.Contains(answer, "...") {
		t.Fatalf("last_error should retain useful prefix and be truncated:\n%s", answer)
	}
}
