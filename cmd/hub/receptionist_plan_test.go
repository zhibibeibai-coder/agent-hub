package main

import (
	"path/filepath"
	"strings"
	"testing"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
)

func TestReceptionistCreatesPlanAndWaitsForWholePlanApproval(t *testing.T) {
	shell := &receptionistShell{
		store: receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json")),
	}

	out := captureStdout(t, func() {
		task := shell.createWorkOrder("research agent swarm architectures and write a report")
		if task.Status != "waiting" || task.WaitingOn != "whole plan approval" {
			t.Fatalf("task should wait for whole-plan approval, got %#v", task)
		}
		if len(task.Plan.Nodes) < 2 {
			t.Fatalf("task should include a concrete plan, got %#v", task.Plan)
		}
	})
	if !strings.Contains(out, "Proposed Swarm Plan") ||
		!strings.Contains(out, "Use /approve 1 to dispatch this whole plan") {
		t.Fatalf("createWorkOrder should render approval plan:\n%s", out)
	}

	detail := shell.renderTaskDetail(1)
	if !strings.Contains(detail, "waiting_on: whole plan approval") ||
		!strings.Contains(detail, "approval_gate: whole_plan") {
		t.Fatalf("task detail should include plan approval gate:\n%s", detail)
	}
}

func TestReceptionistDangerousGoalStillRendersWholePlan(t *testing.T) {
	shell := &receptionistShell{
		store: receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json")),
	}

	task := shell.prepareWorkOrderPlan("deploy this code after tests pass", "deployment has external side effects")
	out := receptionistpolicy.RenderWorkOrderPlan(task.Plan)
	if !strings.Contains(out, "approval_gate: whole_plan") ||
		!strings.Contains(out, "Proposed Swarm Plan") ||
		!strings.Contains(out, "risk_reason: deployment has external side effects") {
		t.Fatalf("dangerous goal should render the same plan contract with risk reason:\n%s", out)
	}
	task, _ = shell.store.Get(1)
	if task.Status != "waiting" || task.WaitingOn != "whole plan approval" || task.Plan.RiskReason == "" {
		t.Fatalf("dangerous task should wait with plan risk reason, got %#v", task)
	}
}

func TestReceptionistResearchPaperWaitsForResearchContractPIApproval(t *testing.T) {
	shell := &receptionistShell{
		store: receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json")),
	}

	out := captureStdout(t, func() {
		task := shell.createWorkOrder("generate a social science paper studying whether reminder timing affects survey response rates using causal statistics")
		if task.Status != "waiting" {
			t.Fatalf("research paper task should wait for approval, got %#v", task)
		}
		if !strings.Contains(task.WaitingOn, "research contract") || !strings.Contains(task.WaitingOn, "PI approval") {
			t.Fatalf("research paper task should wait on research contract PI approval, got %#v", task)
		}
		if task.Plan.ApprovalGate != "research_contract_pi" {
			t.Fatalf("research paper plan should use research_contract_pi approval gate, got %#v", task.Plan)
		}
		if len(task.Plan.Nodes) == 0 || task.Plan.Nodes[0].ID != "research_contract" {
			t.Fatalf("research paper plan should start by freezing the research contract, got %#v", task.Plan.Nodes)
		}
	})
	for _, want := range []string{
		"research_contract",
		"PI approval",
		"approval_gate: research_contract_pi",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("research paper plan output missing %q:\n%s", want, out)
		}
	}

	detail := shell.renderTaskDetail(1)
	for _, want := range []string{
		"waiting_on: research contract requires PI approval",
		"approval_gate: research_contract_pi",
		"research_contract",
	} {
		if !strings.Contains(detail, want) {
			t.Fatalf("research paper detail missing %q:\n%s", want, detail)
		}
	}
}
