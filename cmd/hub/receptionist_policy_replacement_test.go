package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestReceptionistAcceptPolicyReplacementCreatesRerunnableIntent(t *testing.T) {
	tmp := t.TempDir()
	store := receptionistpolicy.NewWorkOrderStore(filepath.Join(tmp, "state.json"))
	task := store.Create("accept token policy replacement", tmp, receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})
	store.Update(task.ID, func(task *workOrder) {
		task.Status = "failed"
		task.NodeRuns = map[string]orchestrator.NodeRunRecord{
			"execute": {
				NodeID: "execute",
				TokenPolicy: types.TokenPolicyDecision{
					ReplacementPreference: "consider_replacement",
					Reason:                "history for role coder is failing or degraded",
				},
			},
		}
		receptionistpolicy.ApplyTokenPolicyReplacementSuggestions(task, time.Unix(1, 0))
	})
	shell := &receptionistShell{store: store}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/accept-policy-replacement 1 execute Use a safer implementation strategy") {
			t.Fatal("expected /accept-policy-replacement to be handled")
		}
	})
	if !strings.Contains(out, "policy replacement accepted (pending_rerun)") {
		t.Fatalf("accept output missing pending rerun evidence:\n%s", out)
	}
	updated, _ := store.Get(task.ID)
	if len(updated.NodeReplacements) != 2 || updated.NodeReplacements[1].Status != "pending_rerun" {
		t.Fatalf("expected accepted suggestion to create pending rerun intent, got %#v", updated.NodeReplacements)
	}
	if !strings.Contains(shell.renderTaskSummary(task.ID), "accepted token policy replacement suggestion") {
		t.Fatalf("summary should show accepted policy replacement evidence")
	}
}

func TestReceptionistAcceptPolicyReplacementRejectsDuplicateIntent(t *testing.T) {
	tmp := t.TempDir()
	store := receptionistpolicy.NewWorkOrderStore(filepath.Join(tmp, "state.json"))
	task := store.Create("accept token policy replacement once", tmp, receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})
	store.Update(task.ID, func(task *workOrder) {
		task.Status = "failed"
		task.NodeRuns = map[string]orchestrator.NodeRunRecord{
			"execute": {
				NodeID: "execute",
				TokenPolicy: types.TokenPolicyDecision{
					ReplacementPreference: "consider_replacement",
					Reason:                "history for role coder is failing or degraded",
				},
			},
		}
		receptionistpolicy.ApplyTokenPolicyReplacementSuggestions(task, time.Unix(1, 0))
	})
	shell := &receptionistShell{store: store}

	captureStdout(t, func() {
		if !shell.handleBuiltIn("/accept-policy-replacement 1 execute Use a safer implementation strategy") {
			t.Fatal("expected first /accept-policy-replacement to be handled")
		}
	})
	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/accept-policy-replacement 1 execute Use a second strategy") {
			t.Fatal("expected duplicate /accept-policy-replacement to be handled")
		}
	})
	if !strings.Contains(out, "policy replacement failed") ||
		!strings.Contains(out, "already has an accepted token policy replacement") {
		t.Fatalf("duplicate accept output missing rejection:\n%s", out)
	}
	updated, _ := store.Get(task.ID)
	if pending := countShellReplacementStatus(updated.NodeReplacements, "execute", "pending_rerun"); pending != 1 {
		t.Fatalf("duplicate accept must not append another pending rerun, pending=%d replacements=%#v", pending, updated.NodeReplacements)
	}
	if got := strings.Count(shell.renderTaskSummary(task.ID), "status=pending_rerun"); got != 1 {
		t.Fatalf("summary should show one pending rerun, got %d:\n%s", got, shell.renderTaskSummary(task.ID))
	}
}

func TestReceptionistAcceptedPolicyReplacementCanRunTargetedNode(t *testing.T) {
	tmp := t.TempDir()
	store := receptionistpolicy.NewWorkOrderStore(filepath.Join(tmp, "state.json"))
	task := store.Create("execute accepted policy replacement", tmp, receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})

	engine := orchestrator.NewDAGEngine()
	worker := &policyReplacementWorker{}
	engine.RegisterWorker(worker)
	hub := orchestrator.NewHub(nil, engine)
	baselineCheckpointID := seedShellCheckpoint(t, hub.SessionStore(), tmp, "baseline", "baseline")
	planCheckpointID := seedShellCheckpoint(t, hub.SessionStore(), tmp, "coordinator", "plan")

	store.Update(task.ID, func(task *workOrder) {
		task.Status = "failed"
		task.BaselineCheckpointID = baselineCheckpointID
		task.NodeCheckpoints = map[string]string{"plan": planCheckpointID}
		task.NodeRuns = map[string]orchestrator.NodeRunRecord{
			"execute": {
				NodeID: "execute",
				TokenPolicy: types.TokenPolicyDecision{
					ReplacementPreference: "consider_replacement",
					Reason:                "history for role coder is failing or degraded",
				},
			},
		}
		receptionistpolicy.ApplyTokenPolicyReplacementSuggestions(task, time.Unix(1, 0))
		if err := receptionistpolicy.AcceptPolicyReplacementSuggestion(task, "execute", "Run the policy-accepted replacement.", time.Unix(2, 0)); err != nil {
			t.Fatal(err)
		}
	})
	shell := &receptionistShell{
		store:  store,
		runner: receptionistpolicy.NewWorkOrderRunner(store, hub, nil),
	}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/rerun-node 1 execute") {
			t.Fatal("expected /rerun-node to be handled")
		}
	})
	if !strings.Contains(out, "targeted replacement rerun completed") {
		t.Fatalf("rerun-node output missing success:\n%s", out)
	}
	if len(worker.specs) != 1 || worker.specs[0].Goal != "Run the policy-accepted replacement." {
		t.Fatalf("expected targeted worker to receive accepted policy replacement goal, got %#v", worker.specs)
	}
	updated, _ := store.Get(task.ID)
	if updated.NodeReplacements[1].Status != "executed_target_node" {
		t.Fatalf("expected accepted policy replacement to execute, got %#v", updated.NodeReplacements)
	}
}

func TestReceptionistHelpShowsAcceptPolicyReplacement(t *testing.T) {
	shell := &receptionistShell{}
	if !strings.Contains(shell.renderHelp(), "/accept-policy-replacement <id> <node> <goal>") {
		t.Fatalf("help should include /accept-policy-replacement:\n%s", shell.renderHelp())
	}
}

type policyReplacementWorker struct {
	specs []types.ExecutionSpec
}

func (w *policyReplacementWorker) Name() string { return "policy-replacement-worker" }

func (w *policyReplacementWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == types.BackendSandbox
}

func (w *policyReplacementWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	_ = ctx
	w.specs = append(w.specs, spec)
	return types.Result{
		TaskID:  spec.TaskID,
		Output:  "policy replacement executed",
		Model:   spec.ModelOverride,
		Tokens:  13,
		Backend: spec.Backend,
	}, nil
}

func countShellReplacementStatus(replacements []receptionistpolicy.NodeReplacement, nodeID, status string) int {
	count := 0
	for _, replacement := range replacements {
		if replacement.NodeID == nodeID && replacement.Status == status {
			count++
		}
	}
	return count
}
