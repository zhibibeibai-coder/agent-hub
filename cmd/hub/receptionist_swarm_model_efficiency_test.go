package main

import (
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
)

func TestReceptionistSwarmShowsLocalModelEfficiencyProxy(t *testing.T) {
	shell := &receptionistShell{store: receptionistpolicy.NewWorkOrderStore("")}
	task := shell.store.Create("compare local model efficiency", "E:\\repo", receptionistpolicy.RouteDecision{
		TaskType: "software-development",
		Route:    "dag:software-watch",
	})
	shell.store.Update(task.ID, func(task *workOrder) {
		task.NodeRuns["lean-success"] = orchestrator.NodeRunRecord{
			NodeID: "lean-success",
			Status: "completed",
			Model:  "lean | model",
			Tokens: 5,
		}
		task.NodeRuns["lean-fail"] = orchestrator.NodeRunRecord{
			NodeID: "lean-fail",
			Status: "failed",
			Model:  "lean | model",
			Tokens: 9,
		}
		task.NodeRuns["stable"] = orchestrator.NodeRunRecord{
			NodeID: "stable",
			Status: "completed",
			Model:  "stable-model",
			Tokens: 20,
		}
		task.NodeRuns["running"] = orchestrator.NodeRunRecord{
			NodeID: "running",
			Status: "running",
			Model:  "running-model",
		}
	})

	out := shell.renderSwarm()
	want := "model_efficiency_profiles=3 | token_tracked_models=2 | lowest_avg_token_model=lean / model | lowest_avg_tokens=7 | success_tracked_models=2 | highest_success_model=stable-model | highest_success_rate_pct=100 | scope=local_ledger_proxy"
	if !strings.Contains(out, want) {
		t.Fatalf("swarm output missing local model efficiency proxy %q:\n%s", want, out)
	}
	if strings.Contains(out, "lean | model") || strings.Contains(out, "semantic_best_model=true") {
		t.Fatalf("swarm model efficiency output should sanitize model names and avoid semantic-best claims:\n%s", out)
	}
}
