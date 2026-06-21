package receptionist

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestApplyNodeReplacementUpdatesWaitingPlan(t *testing.T) {
	task := &WorkOrder{
		Status:    "waiting",
		WaitingOn: "whole plan approval",
		Plan: BuildWorkOrderPlan("research swarm architectures", RouteDecision{
			TaskType: "deep-research",
			Route:    "dag:three-way-research",
		}),
	}

	err := ApplyNodeReplacement(task, "research_methodology", "Focus on benchmark methodology only.", "user refinement", time.Unix(1, 0))
	if err != nil {
		t.Fatal(err)
	}
	if task.WaitingOn != "whole plan approval" {
		t.Fatalf("replacement must keep whole-plan approval gate, got %q", task.WaitingOn)
	}
	if got := planNodeGoal(task.Plan, "research_methodology"); got != "Focus on benchmark methodology only." {
		t.Fatalf("plan node goal was not replaced: %q", got)
	}
	if len(task.NodeReplacements) != 1 || task.NodeReplacements[0].Status != "applied_to_plan" {
		t.Fatalf("expected applied replacement evidence, got %#v", task.NodeReplacements)
	}
	if !strings.Contains(RenderWorkOrderSummary(task), "node_replacements:") {
		t.Fatalf("summary should show replacement evidence")
	}
}

func TestApplyNodeReplacementRejectsUnknownWaitingPlanNode(t *testing.T) {
	task := &WorkOrder{
		Status: "waiting",
		Plan: BuildWorkOrderPlan("research swarm architectures", RouteDecision{
			TaskType: "deep-research",
			Route:    "dag:three-way-research",
		}),
	}

	err := ApplyNodeReplacement(task, "missing_node", "new goal", "", time.Unix(1, 0))
	if err == nil {
		t.Fatal("expected unknown waiting-plan node to fail")
	}
	if len(task.NodeReplacements) != 0 {
		t.Fatalf("failed replacement must not append evidence, got %#v", task.NodeReplacements)
	}
}

func TestApplyNodeReplacementRecordsRunningIntentOnly(t *testing.T) {
	task := &WorkOrder{
		Status: "running",
		Plan: WorkOrderPlan{Nodes: []WorkPlanNode{{
			ID:   "research_methodology",
			Goal: "original goal",
		}}},
	}

	err := ApplyNodeReplacement(task, "research_methodology", "new goal for rerun", "", time.Unix(1, 0))
	if err != nil {
		t.Fatal(err)
	}
	if got := planNodeGoal(task.Plan, "research_methodology"); got != "original goal" {
		t.Fatalf("running replacement must not mutate active plan, got %q", got)
	}
	if len(task.NodeReplacements) != 1 || task.NodeReplacements[0].Status != "pending_rerun" {
		t.Fatalf("expected pending rerun replacement intent, got %#v", task.NodeReplacements)
	}
}

func TestNodeReplacementPersistsThroughStoreLoad(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "state.json")
	store := NewWorkOrderStore(statePath)
	task := store.Create("research swarm architectures", "E:\\repo", RouteDecision{
		TaskType: "deep-research",
		Route:    "dag:three-way-research",
	})
	store.Update(task.ID, func(task *WorkOrder) {
		task.Status = "waiting"
		task.WaitingOn = "whole plan approval"
		if err := ApplyNodeReplacement(task, "research_methodology", "persisted goal", "", time.Unix(1, 0)); err != nil {
			t.Fatal(err)
		}
	})

	reloaded := NewWorkOrderStore(statePath)
	reloaded.Load()
	got, ok := reloaded.Get(task.ID)
	if !ok {
		t.Fatal("expected persisted task")
	}
	if len(got.NodeReplacements) != 1 || planNodeGoal(got.Plan, "research_methodology") != "persisted goal" {
		t.Fatalf("replacement did not persist: %#v", got)
	}
}

func planNodeGoal(plan WorkOrderPlan, nodeID string) string {
	for _, node := range plan.Nodes {
		if node.ID == nodeID {
			return node.Goal
		}
	}
	return ""
}
