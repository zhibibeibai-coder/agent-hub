package main

import (
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestReceptionistSwarmShowsDAGNodeLedgerMetrics(t *testing.T) {
	shell := &receptionistShell{store: receptionistpolicy.NewWorkOrderStore("")}
	task := shell.store.Create("measure local DAG ledger", "E:\\repo", receptionistpolicy.RouteDecision{
		TaskType: "software-development",
		Route:    "dag:software-watch",
	})
	shell.store.Update(task.ID, func(task *workOrder) {
		task.NodeRuns["code"] = orchestrator.NodeRunRecord{
			NodeID:              "code",
			Status:              "completed",
			Backend:             types.BackendSandbox,
			MaxRetries:          2,
			Attempts:            2,
			Tokens:              11,
			Duration:            1500 * time.Millisecond,
			ArtifactCount:       2,
			MemoryProposalCount: 1,
		}
		task.NodeRuns["review"] = orchestrator.NodeRunRecord{
			NodeID:     "review",
			Status:     "failed",
			Backend:    types.BackendSandbox,
			MaxRetries: 3,
			Attempts:   4,
			Tokens:     3,
			Duration:   500 * time.Millisecond,
			Error:      "secret failure transcript should stay out",
		}
		task.NodeRuns["test"] = orchestrator.NodeRunRecord{
			NodeID:  "test",
			Status:  "running",
			Backend: types.BackendGoroutine,
		}
	})

	out := shell.renderSwarm()
	want := "dag_metrics_nodes=3 | token_nodes=2 | total_tokens=14 | duration_nodes=2 | total_duration_ms=2000 | error_nodes=1 | artifacts=2 | memory_proposals=1 | retry_contract_nodes=2 | retry_budget=5 | attempt_nodes=2 | total_attempts=6 | retry_attempts=4"
	if !strings.Contains(out, want) {
		t.Fatalf("swarm output missing DAG metrics summary %q:\n%s", want, out)
	}
	if strings.Contains(out, "secret failure transcript") {
		t.Fatalf("swarm DAG metrics must not leak error detail:\n%s", out)
	}
}
