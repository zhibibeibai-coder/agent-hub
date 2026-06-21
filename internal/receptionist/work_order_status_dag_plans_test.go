package receptionist

import (
	"testing"
	"time"
)

func TestBuildWorkOrderStatusClonesDAGPlansObservation(t *testing.T) {
	dagPlans := &WorkOrderDAGPlans{
		Nodes:               4,
		Edges:               3,
		RootNodes:           3,
		JoinNodes:           1,
		ParallelReady:       3,
		SandboxPlans:        1,
		CheckpointPlans:     1,
		RetryPolicyNodes:    4,
		RetryBudget:         8,
		PlanDetailsRedacted: true,
		Scope:               "local_plan_shape",
	}

	status := BuildWorkOrderStatusWithRuntimeObservationSet(WorkOrderSnapshot{}, time.Unix(1, 0), WorkOrderRuntimeObservations{
		DAGPlans: dagPlans,
	})
	dagPlans.Nodes = 99
	dagPlans.Scope = "production workflow orchestration proven"

	if status.DAGPlans == nil || status.DAGPlans.Nodes != 4 ||
		status.DAGPlans.Edges != 3 ||
		status.DAGPlans.RootNodes != 3 ||
		status.DAGPlans.JoinNodes != 1 ||
		status.DAGPlans.ParallelReady != 3 ||
		status.DAGPlans.SandboxPlans != 1 ||
		status.DAGPlans.CheckpointPlans != 1 ||
		status.DAGPlans.RetryPolicyNodes != 4 ||
		status.DAGPlans.RetryBudget != 8 ||
		!status.DAGPlans.PlanDetailsRedacted ||
		status.DAGPlans.Scope != "local_plan_shape" {
		t.Fatalf("expected cloned DAG plan summary, got %#v", status.DAGPlans)
	}
}
