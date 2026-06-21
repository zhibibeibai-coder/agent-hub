package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
)

func TestReceptionistStatusFileIncludesModelEfficiencySummary(t *testing.T) {
	t.Setenv("WORKER_LAUNCH_STATUS_PATH", "")
	store := receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json"))
	task := store.Create("compare local model efficiency", "E:\\repo", receptionistpolicy.RouteDecision{
		TaskType: "software-development",
		Route:    "dag:software-watch",
	})
	store.Update(task.ID, func(task *workOrder) {
		task.NodeRuns["lean-success"] = orchestrator.NodeRunRecord{
			NodeID: "lean-success",
			Status: "completed",
			Model:  "lean | secret model",
			Tokens: 5,
		}
		task.NodeRuns["lean-fail"] = orchestrator.NodeRunRecord{
			NodeID: "lean-fail",
			Status: "failed",
			Model:  "lean | secret model",
			Tokens: 9,
			Error:  "secret model failure transcript",
		}
		task.NodeRuns["stable"] = orchestrator.NodeRunRecord{
			NodeID: "stable",
			Status: "completed",
			Model:  "stable-secret-model",
			Tokens: 20,
		}
		task.NodeRuns["running"] = orchestrator.NodeRunRecord{
			NodeID: "running",
			Status: "running",
			Model:  "running-secret-model",
		}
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
	efficiency := status.ModelEfficiency
	if efficiency == nil || efficiency.Profiles != 3 ||
		efficiency.TokenTrackedModels != 2 ||
		efficiency.LowestAvgTokens != 7 ||
		efficiency.SuccessTrackedModels != 2 ||
		efficiency.HighestSuccessRatePct != 100 ||
		!efficiency.ModelNamesRedacted ||
		efficiency.Scope != "local_ledger_proxy" {
		t.Fatalf("unexpected model efficiency status: %#v\n%s", efficiency, data)
	}
	summaryJSON, err := json.Marshal(efficiency)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{
		"lean",
		"stable-secret-model",
		"running-secret-model",
		"lean-success",
		"lean-fail",
		"secret model failure transcript",
		"semantic_best_model=true",
	} {
		if strings.Contains(string(summaryJSON), forbidden) {
			t.Fatalf("model efficiency summary leaked detail %q:\n%s", forbidden, summaryJSON)
		}
	}
}
