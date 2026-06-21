package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestReceptionistSummaryCommandRendersCurrentResults(t *testing.T) {
	shell := &receptionistShell{
		store: receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json")),
	}
	task := shell.store.Create("research task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "deep-research", Route: "dag:three-way-research"})
	shell.store.Create("newer task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})
	shell.store.Update(task.ID, func(task *workOrder) {
		task.Status = "running"
		task.NodeRuns = map[string]orchestrator.NodeRunRecord{
			"a": {NodeID: "a", Status: "completed", Backend: types.BackendSandbox, RequireSandbox: true},
			"b": {NodeID: "b", Status: "failed", Backend: types.BackendSandbox, Error: "boom"},
		}
		task.NodeCheckpoints = map[string]string{"a": "ckpt-a"}
		task.Artifacts = map[string]string{"report": filepath.Join("outputs", "report.md")}
	})

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/summary 1") {
			t.Fatal("expected /summary to be handled")
		}
	})
	if !strings.Contains(out, "Current results for task #1") ||
		!strings.Contains(out, "node_progress: completed=1 | failed=1") ||
		!strings.Contains(out, "evidence: checkpoints=1") ||
		!strings.Contains(out, "next_action: monitor progress") {
		t.Fatalf("summary command missing current evidence:\n%s", out)
	}
	snapshot := shell.store.Snapshot()
	if snapshot.Foreground != task.ID {
		t.Fatalf("summary should focus task %d, got foreground %d", task.ID, snapshot.Foreground)
	}
}

func TestReceptionistNaturalLanguageSummaryCommand(t *testing.T) {
	shell := &receptionistShell{
		store: receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json")),
	}
	shell.store.Create("research task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "deep-research", Route: "dag:three-way-research"})

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("summarize task 1") {
			t.Fatal("expected natural-language summary to be handled")
		}
	})
	if !strings.Contains(out, "Current results for task #1") {
		t.Fatalf("natural-language summary missing output:\n%s", out)
	}
}
