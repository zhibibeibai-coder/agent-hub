package receptionist

import (
	"strings"
	"testing"
)

func TestBuildWorkOrderPlanMapsDeepResearchToParallelBranches(t *testing.T) {
	plan := BuildWorkOrderPlan("research agent swarm architectures", RouteDecision{
		TaskType: "deep-research",
		Route:    "dag:three-way-research",
	})

	if plan.ApprovalGate != "whole_plan" || !plan.RequiresSandbox || !plan.RequiresCheckpoint {
		t.Fatalf("plan should require whole-plan approval, sandbox, and checkpoints: %#v", plan)
	}
	if len(plan.Nodes) != 4 {
		t.Fatalf("expected three research branches plus synthesis, got %#v", plan.Nodes)
	}
	if plan.Nodes[0].DependsOn != nil || len(plan.Nodes[3].DependsOn) != 3 {
		t.Fatalf("expected parallel branches before synthesis, got %#v", plan.Nodes)
	}
	for _, node := range plan.Nodes {
		if node.MaxRetries != 2 {
			t.Fatalf("expected local retry policy on node %s, got %#v", node.ID, node)
		}
	}
}

func TestBuildWorkOrderPlanMapsSoftwareToCodeReviewTestFanIn(t *testing.T) {
	plan := BuildWorkOrderPlan("build a watcher", RouteDecision{
		TaskType: "software-development",
		Route:    "dag:software-watch",
	})

	if len(plan.Nodes) != 16 {
		t.Fatalf("expected requirements, scan/plan/split, three code, three review, three test, integrate, final review, and summarize nodes, got %#v", plan.Nodes)
	}
	for _, want := range []struct {
		id   string
		role string
		deps []string
	}{
		{"requirements", "product", nil},
		{"code_watcher", "coder", []string{"task_split"}},
		{"review_watcher", "reviewer", []string{"code_watcher"}},
		{"test_watcher", "tester", []string{"review_watcher"}},
		{"integrate", "synthesizer", []string{"test_watcher", "test_runner", "test_cli"}},
		{"final_review", "reviewer", []string{"integrate"}},
		{"summarize", "documenter", []string{"final_review"}},
	} {
		node := findPlanNode(plan, want.id)
		if node == nil || node.Role != want.role || strings.Join(node.DependsOn, ",") != strings.Join(want.deps, ",") {
			t.Fatalf("unexpected node %s: %#v", want.id, node)
		}
	}
}

func TestRenderWorkOrderPlanShowsApprovalGateAndNodes(t *testing.T) {
	plan := BuildWorkOrderPlan("compare AdamW vs SGD", RouteDecision{
		TaskType: "research-paper",
		Route:    "pipeline:science-paper",
	})

	rendered := RenderWorkOrderPlan(plan)
	for _, want := range []string{
		"Proposed Swarm Plan",
		"approval_gate: research_contract_pi",
		"research_contract",
		"experiment",
		"requires_checkpoint: true",
		"retries=2",
	} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("rendered plan missing %q:\n%s", want, rendered)
		}
	}
}

func TestSciencePaperWorkOrderUsesCredibilityFirstPolishRubric(t *testing.T) {
	plan := BuildWorkOrderPlan("compare AdamW vs SGD", RouteDecision{
		TaskType: "research-paper",
		Route:    "pipeline:science-paper",
	})

	polish := findPlanNode(plan, "polish")
	if polish == nil {
		t.Fatal("science paper plan missing polish node")
	}
	for _, want := range []string{"35-point", "credibility rubric"} {
		if !strings.Contains(polish.Goal, want) {
			t.Fatalf("polish goal missing %q: %#v", want, polish)
		}
	}
	if strings.Contains(polish.Goal, "25-point") {
		t.Fatalf("polish goal should not use old 25-point rubric: %#v", polish)
	}
}

func findPlanNode(plan WorkOrderPlan, id string) *WorkPlanNode {
	for i := range plan.Nodes {
		if plan.Nodes[i].ID == id {
			return &plan.Nodes[i]
		}
	}
	return nil
}
