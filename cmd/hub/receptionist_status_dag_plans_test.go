package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
)

func TestReceptionistStatusFileIncludesDAGPlanShapeSummary(t *testing.T) {
	t.Setenv("WORKER_LAUNCH_STATUS_PATH", "")
	store := receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json"))
	store.Create("research agent swarm architectures", "E:\\repo", receptionistpolicy.RouteDecision{
		TaskType: "deep-research",
		Route:    "dag:three-way-research",
	})
	statusPath := filepath.Join(t.TempDir(), "status.json")
	writeWorkOrderStatusFileWithHub(nil, store, nil, statusPath)

	data, err := os.ReadFile(statusPath)
	if err != nil {
		t.Fatal(err)
	}
	var status receptionistpolicy.WorkOrderStatus
	if err := json.Unmarshal(data, &status); err != nil {
		t.Fatalf("parse status json: %v\n%s", err, data)
	}
	plans := status.DAGPlans
	if plans == nil || plans.Nodes != 4 ||
		plans.Edges != 3 ||
		plans.RootNodes != 3 ||
		plans.JoinNodes != 1 ||
		plans.ParallelReady != 3 ||
		plans.SandboxPlans != 1 ||
		plans.CheckpointPlans != 1 ||
		plans.RetryPolicyNodes != 4 ||
		plans.RetryBudget != 8 ||
		!plans.PlanDetailsRedacted ||
		plans.Scope != "local_plan_shape" {
		t.Fatalf("unexpected DAG plan status: %#v\n%s", plans, data)
	}
	summaryJSON, err := json.Marshal(plans)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{
		"Research related work branch",
		"Merge branches into a Markdown report",
		"research_related_work",
		"synthesize",
		"researcher",
		"production workflow orchestration proven",
	} {
		if strings.Contains(string(summaryJSON), forbidden) {
			t.Fatalf("DAG plan summary leaked detail %q:\n%s", forbidden, summaryJSON)
		}
	}
}
