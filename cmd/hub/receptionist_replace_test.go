package main

import (
	"path/filepath"
	"strings"
	"testing"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
)

func TestReceptionistReplaceCommandUpdatesWaitingPlan(t *testing.T) {
	shell := &receptionistShell{
		store: receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json")),
	}
	shell.prepareWorkOrderPlan("research agent swarm architectures and write a report", "")

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/replace 1 research_methodology Use benchmark-focused methodology sources") {
			t.Fatal("expected /replace to be handled")
		}
	})
	if !strings.Contains(out, "replacement recorded (applied_to_plan)") {
		t.Fatalf("replace output missing applied status:\n%s", out)
	}
	task, _ := shell.store.Get(1)
	if got := planGoal(task.Plan, "research_methodology"); got != "Use benchmark-focused methodology sources" {
		t.Fatalf("waiting plan node was not replaced, got %q", got)
	}
	if task.WaitingOn != "whole plan approval" {
		t.Fatalf("replace should keep whole-plan approval, got %q", task.WaitingOn)
	}
}

func TestReceptionistNaturalLanguageReplaceCommand(t *testing.T) {
	shell := &receptionistShell{
		store: receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json")),
	}
	shell.prepareWorkOrderPlan("research agent swarm architectures and write a report", "")

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("replace node research_benchmarks in task 1 with compare only open-source benchmark reports") {
			t.Fatal("expected natural-language replace to be handled")
		}
	})
	if !strings.Contains(out, "node research_benchmarks replacement recorded (applied_to_plan)") {
		t.Fatalf("natural-language replace output missing evidence:\n%s", out)
	}
	task, _ := shell.store.Get(1)
	if got := planGoal(task.Plan, "research_benchmarks"); got != "compare only open-source benchmark reports" {
		t.Fatalf("natural-language replace did not update plan, got %q", got)
	}
}

func TestReceptionistReplaceEvidenceAppearsInTaskViews(t *testing.T) {
	shell := &receptionistShell{
		store: receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json")),
	}
	shell.prepareWorkOrderPlan("research agent swarm architectures and write a report", "")
	shell.replaceNode(1, "research_related_work", "search recent managed-agent papers")

	summary := shell.renderTaskSummary(1)
	detail := shell.renderTaskDetail(1)
	for _, out := range []string{summary, detail} {
		if !strings.Contains(out, "node_replacements:") ||
			!strings.Contains(out, "research_related_work: status=applied_to_plan") {
			t.Fatalf("task view missing replacement evidence:\n%s", out)
		}
	}
}

func TestReceptionistReplaceRunningTaskRecordsIntentOnly(t *testing.T) {
	shell := &receptionistShell{
		store: receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json")),
	}
	task := shell.store.Create("running research", "E:\\repo", receptionistpolicy.RouteDecision{
		TaskType: "deep-research",
		Route:    "dag:three-way-research",
	})
	shell.store.Update(task.ID, func(task *workOrder) {
		task.Status = "running"
	})

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/replace 1 research_methodology Defer to rerun") {
			t.Fatal("expected /replace to be handled")
		}
	})
	if !strings.Contains(out, "replacement recorded (pending_rerun)") {
		t.Fatalf("running replacement should be recorded as intent only:\n%s", out)
	}
	updated, _ := shell.store.Get(task.ID)
	if got := planGoal(updated.Plan, "research_methodology"); got == "Defer to rerun" {
		t.Fatalf("running replacement must not mutate active plan")
	}
}

func planGoal(plan receptionistpolicy.WorkOrderPlan, nodeID string) string {
	for _, node := range plan.Nodes {
		if node.ID == nodeID {
			return node.Goal
		}
	}
	return ""
}
