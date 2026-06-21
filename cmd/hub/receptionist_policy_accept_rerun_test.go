package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestReceptionistAcceptAndRerunPolicyReplacementExecutesAfterAccept(t *testing.T) {
	tmp := t.TempDir()
	store := receptionistpolicy.NewWorkOrderStore(filepath.Join(tmp, "state.json"))
	task := store.Create("accept and execute token policy replacement", tmp, receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})
	engine := orchestrator.NewDAGEngine()
	worker := &policyReplacementWorker{}
	engine.RegisterWorker(worker)
	hub := orchestrator.NewHub(nil, engine)
	seedPolicyReplacementTask(t, store, hub, task.ID, tmp, "execute")
	shell := &receptionistShell{store: store, runner: receptionistpolicy.NewWorkOrderRunner(store, hub, nil)}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/accept-and-rerun-policy-replacement 1 execute Run the accepted replacement now") {
			t.Fatal("expected /accept-and-rerun-policy-replacement to be handled")
		}
	})

	if !strings.Contains(out, "policy replacement accepted (pending_rerun)") ||
		!strings.Contains(out, "policy replacement accepted and rerun completed") {
		t.Fatalf("output missing accept-and-rerun evidence:\n%s", out)
	}
	if len(worker.specs) != 1 || worker.specs[0].Goal != "Run the accepted replacement now" {
		t.Fatalf("expected one targeted execution with accepted goal, got %#v", worker.specs)
	}
	updated, _ := store.Get(task.ID)
	if updated.NodeReplacements[1].Status != "executed_target_node" {
		t.Fatalf("expected accepted policy replacement to execute, got %#v", updated.NodeReplacements)
	}
}

func TestReceptionistAcceptAndRerunPolicyReplacementStopsWhenAcceptFails(t *testing.T) {
	tmp := t.TempDir()
	store := receptionistpolicy.NewWorkOrderStore(filepath.Join(tmp, "state.json"))
	task := store.Create("accept missing token policy suggestion", tmp, receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})
	worker := &policyReplacementWorker{}
	engine := orchestrator.NewDAGEngine()
	engine.RegisterWorker(worker)
	hub := orchestrator.NewHub(nil, engine)
	seedPolicyReplacementTask(t, store, hub, task.ID, tmp, "execute")
	shell := &receptionistShell{store: store, runner: receptionistpolicy.NewWorkOrderRunner(store, hub, nil)}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/accept-and-rerun-policy-replacement 1 missing Run missing suggestion") {
			t.Fatal("expected /accept-and-rerun-policy-replacement to be handled")
		}
	})

	if !strings.Contains(out, "policy replacement failed") {
		t.Fatalf("output should report accept failure:\n%s", out)
	}
	if len(worker.specs) != 0 {
		t.Fatalf("accept failure must not call targeted rerun, got %#v", worker.specs)
	}
}

func TestReceptionistAcceptAndRerunPolicyReplacementMissingTaskDoesNotRun(t *testing.T) {
	tmp := t.TempDir()
	worker := &policyReplacementWorker{}
	engine := orchestrator.NewDAGEngine()
	engine.RegisterWorker(worker)
	hub := orchestrator.NewHub(nil, engine)
	shell := &receptionistShell{
		store:  receptionistpolicy.NewWorkOrderStore(filepath.Join(tmp, "state.json")),
		runner: receptionistpolicy.NewWorkOrderRunner(receptionistpolicy.NewWorkOrderStore(""), hub, nil),
	}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/accept-and-rerun-policy-replacement 99 execute Run absent task") {
			t.Fatal("expected /accept-and-rerun-policy-replacement to be handled")
		}
	})

	if !strings.Contains(out, "Task #99 not found") {
		t.Fatalf("output should report missing task:\n%s", out)
	}
	if len(worker.specs) != 0 {
		t.Fatalf("missing task must not call targeted rerun, got %#v", worker.specs)
	}
}

func TestReceptionistAcceptAndRerunPolicyReplacementNilRunnerKeepsPendingIntent(t *testing.T) {
	tmp := t.TempDir()
	store := receptionistpolicy.NewWorkOrderStore(filepath.Join(tmp, "state.json"))
	task := store.Create("accept policy replacement without runner", tmp, receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})
	hub := orchestrator.NewHub(nil, orchestrator.NewDAGEngine())
	seedPolicyReplacementTask(t, store, hub, task.ID, tmp, "execute")
	shell := &receptionistShell{store: store}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/accept-and-rerun-policy-replacement 1 execute Accept but cannot execute") {
			t.Fatal("expected /accept-and-rerun-policy-replacement to be handled")
		}
	})

	if !strings.Contains(out, "policy replacement accepted (pending_rerun)") ||
		!strings.Contains(out, "runner is not configured") {
		t.Fatalf("output should show accepted pending intent and unavailable runner:\n%s", out)
	}
	updated, _ := store.Get(task.ID)
	if pending := countShellReplacementStatus(updated.NodeReplacements, "execute", "pending_rerun"); pending != 1 {
		t.Fatalf("nil runner should leave one pending rerun intent, got %#v", updated.NodeReplacements)
	}
}

func seedPolicyReplacementTask(t *testing.T, store *receptionistpolicy.WorkOrderStore, hub *orchestrator.Hub, taskID int, tmp, nodeID string) {
	t.Helper()
	baselineCheckpointID := seedShellCheckpoint(t, hub.SessionStore(), tmp, "baseline", "baseline")
	planCheckpointID := seedShellCheckpoint(t, hub.SessionStore(), tmp, "coordinator", "plan")
	store.Update(taskID, func(task *workOrder) {
		task.Status = "failed"
		task.BaselineCheckpointID = baselineCheckpointID
		task.NodeCheckpoints = map[string]string{"plan": planCheckpointID}
		task.NodeRuns = map[string]orchestrator.NodeRunRecord{nodeID: {
			NodeID: nodeID,
			TokenPolicy: types.TokenPolicyDecision{
				ReplacementPreference: "consider_replacement",
				Reason:                "history for role coder is failing or degraded",
			},
		}}
		receptionistpolicy.ApplyTokenPolicyReplacementSuggestions(task, time.Unix(1, 0))
	})
}
