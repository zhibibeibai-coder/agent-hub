package receptionist

import (
	"fmt"
	"strings"
)

type WorkOrderPlan struct {
	Title              string         `json:"title,omitempty"`
	Route              string         `json:"route,omitempty"`
	TaskType           string         `json:"task_type,omitempty"`
	Nodes              []WorkPlanNode `json:"nodes,omitempty"`
	ApprovalGate       string         `json:"approval_gate,omitempty"`
	SuccessCriteria    []string       `json:"success_criteria,omitempty"`
	Verification       []string       `json:"verification,omitempty"`
	RiskReason         string         `json:"risk_reason,omitempty"`
	RequiresSandbox    bool           `json:"requires_sandbox,omitempty"`
	RequiresCheckpoint bool           `json:"requires_checkpoint,omitempty"`
}

type WorkPlanNode struct {
	ID         string   `json:"id,omitempty"`
	Role       string   `json:"role,omitempty"`
	Goal       string   `json:"goal,omitempty"`
	DependsOn  []string `json:"depends_on,omitempty"`
	MaxRetries int      `json:"max_retries,omitempty"`
}

func BuildWorkOrderPlan(goal string, decision RouteDecision) WorkOrderPlan {
	plan := WorkOrderPlan{
		Title:              "Coordinator plan for: " + strings.TrimSpace(goal),
		Route:              decision.Route,
		TaskType:           decision.TaskType,
		ApprovalGate:       "whole_plan",
		RequiresSandbox:    true,
		RequiresCheckpoint: true,
		SuccessCriteria: []string{
			"All scheduled nodes complete or report a hard failure.",
			"Each executed node records a task-level checkpoint.",
			"Artifacts, node runs, and errors are visible from the task hall.",
		},
		Verification: []string{
			"Inspect task hall with /task <id> after completion.",
			"Check node_runs, node_checkpoints, artifacts, and error evidence.",
		},
	}
	switch decision.Route {
	case "pipeline:science-paper":
		plan.ApprovalGate = "research_contract_pi"
		plan.SuccessCriteria = []string{
			"Research contract is explicit and approved by the PI before experiments run.",
			"All scheduled nodes complete or report a hard failure.",
			"Artifacts, node runs, and errors are visible from the task hall.",
		}
		plan.Verification = []string{
			"Inspect task hall with /task <id> before approval.",
			"Check the approved research contract, experiment evidence, artifacts, and error evidence.",
		}
		plan.Nodes = []WorkPlanNode{
			{ID: "research_contract", Role: "researcher", Goal: "Freeze question, methods, metrics, evidence limits, and PI approval criteria."},
			{ID: "research", Role: "researcher", Goal: "Collect related work and baseline context.", DependsOn: []string{"research_contract"}},
			{ID: "experiment", Role: "experimenter", Goal: "Run local experiment script and produce result files.", DependsOn: []string{"research"}},
			{ID: "write", Role: "writer", Goal: "Write paper using local run artifacts.", DependsOn: []string{"experiment"}},
			{ID: "polish", Role: "reviewer", Goal: "Score the paper package against the 35-point credibility rubric.", DependsOn: []string{"write"}},
		}
	case "dag:three-way-research":
		plan.Nodes = []WorkPlanNode{
			{ID: "research_related_work", Role: "researcher", Goal: "Research related work branch."},
			{ID: "research_methodology", Role: "researcher", Goal: "Research methodology branch."},
			{ID: "research_benchmarks", Role: "researcher", Goal: "Research benchmarks branch."},
			{ID: "synthesize", Role: "synthesizer", Goal: "Merge branches into a Markdown report.", DependsOn: []string{"research_related_work", "research_methodology", "research_benchmarks"}},
		}
	case "dag:software-watch":
		plan.Nodes = []WorkPlanNode{
			{ID: "requirements", Role: "product", Goal: "Clarify scope, acceptance criteria, and delivery risks."},
			{ID: "repo_scan", Role: "researcher", Goal: "Read the repository and map relevant files.", DependsOn: []string{"requirements"}},
			{ID: "plan", Role: "product", Goal: "Create implementation plan.", DependsOn: []string{"repo_scan"}},
			{ID: "task_split", Role: "product", Goal: "Split into parallel coding nodes.", DependsOn: []string{"plan"}},
			{ID: "code_watcher", Role: "coder", Goal: "Implement watcher package.", DependsOn: []string{"task_split"}},
			{ID: "code_runner", Role: "coder", Goal: "Implement watch runner package.", DependsOn: []string{"task_split"}},
			{ID: "code_cli", Role: "coder", Goal: "Wire CLI entry.", DependsOn: []string{"task_split"}},
			{ID: "review_watcher", Role: "reviewer", Goal: "Review watcher implementation.", DependsOn: []string{"code_watcher"}},
			{ID: "review_runner", Role: "reviewer", Goal: "Review watch runner implementation.", DependsOn: []string{"code_runner"}},
			{ID: "review_cli", Role: "reviewer", Goal: "Review CLI wiring.", DependsOn: []string{"code_cli"}},
			{ID: "test_watcher", Role: "tester", Goal: "Run watcher tests.", DependsOn: []string{"review_watcher"}},
			{ID: "test_runner", Role: "tester", Goal: "Run watch runner tests.", DependsOn: []string{"review_runner"}},
			{ID: "test_cli", Role: "tester", Goal: "Run CLI tests.", DependsOn: []string{"review_cli"}},
			{ID: "integrate", Role: "synthesizer", Goal: "Integrate reviewed and tested branches.", DependsOn: []string{"test_watcher", "test_runner", "test_cli"}},
			{ID: "final_review", Role: "reviewer", Goal: "Perform final integrated review before delivery.", DependsOn: []string{"integrate"}},
			{ID: "summarize", Role: "documenter", Goal: "Write delivery notes, evidence, and follow-up boundaries.", DependsOn: []string{"final_review"}},
		}
	default:
		plan.Nodes = []WorkPlanNode{
			{ID: "plan", Role: "coordinator", Goal: "Clarify work breakdown and route to available agents."},
			{ID: "execute", Role: "worker", Goal: "Run the approved task through the selected route.", DependsOn: []string{"plan"}},
			{ID: "summarize", Role: "synthesizer", Goal: "Summarize result, artifacts, and next actions.", DependsOn: []string{"execute"}},
		}
	}
	applyDefaultPlanRetries(plan.Nodes, 2)
	return plan
}

func planIsEmpty(plan WorkOrderPlan) bool {
	return strings.TrimSpace(plan.Title) == "" &&
		strings.TrimSpace(plan.Route) == "" &&
		strings.TrimSpace(plan.TaskType) == "" &&
		len(plan.Nodes) == 0
}

func cloneWorkOrderPlan(plan WorkOrderPlan) WorkOrderPlan {
	clone := plan
	if len(plan.Nodes) > 0 {
		clone.Nodes = make([]WorkPlanNode, len(plan.Nodes))
		for i, node := range plan.Nodes {
			clone.Nodes[i] = node
			clone.Nodes[i].DependsOn = append([]string(nil), node.DependsOn...)
		}
	}
	clone.SuccessCriteria = append([]string(nil), plan.SuccessCriteria...)
	clone.Verification = append([]string(nil), plan.Verification...)
	return clone
}

func RenderWorkOrderPlan(plan WorkOrderPlan) string {
	var b strings.Builder
	title := strings.TrimSpace(plan.Title)
	if title == "" {
		title = "Coordinator plan"
	}
	b.WriteString("=== Proposed Swarm Plan ===\n")
	b.WriteString(fmt.Sprintf("title: %s\n", title))
	b.WriteString(fmt.Sprintf("task_type: %s | route: %s | approval_gate: %s\n", plan.TaskType, plan.Route, plan.ApprovalGate))
	if strings.TrimSpace(plan.RiskReason) != "" {
		b.WriteString(fmt.Sprintf("risk_reason: %s\n", plan.RiskReason))
	}
	b.WriteString(fmt.Sprintf("requires_sandbox: %v | requires_checkpoint: %v\n", plan.RequiresSandbox, plan.RequiresCheckpoint))
	if len(plan.Nodes) > 0 {
		b.WriteString("nodes:\n")
		for _, node := range plan.Nodes {
			deps := "none"
			if len(node.DependsOn) > 0 {
				deps = strings.Join(node.DependsOn, ",")
			}
			b.WriteString(fmt.Sprintf("  - %s [%s] deps=%s retries=%d: %s\n", node.ID, node.Role, deps, node.MaxRetries, node.Goal))
		}
	}
	appendPlanList(&b, "success_criteria", plan.SuccessCriteria)
	appendPlanList(&b, "verification", plan.Verification)
	return b.String()
}

func appendPlanList(b *strings.Builder, title string, values []string) {
	if len(values) == 0 {
		return
	}
	b.WriteString(title + ":\n")
	for _, value := range values {
		b.WriteString("  - " + value + "\n")
	}
}
