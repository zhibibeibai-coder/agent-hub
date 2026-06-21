package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type shellTargetedWorker struct {
	specs []types.ExecutionSpec
}

func (w *shellTargetedWorker) Name() string { return "shell-targeted-worker" }

func (w *shellTargetedWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == types.BackendSandbox
}

func (w *shellTargetedWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	_ = ctx
	w.specs = append(w.specs, spec)
	return types.Result{
		TaskID:  spec.TaskID,
		Output:  "shell targeted node done",
		Model:   spec.ModelOverride,
		Tokens:  11,
		Backend: spec.Backend,
	}, nil
}

func TestReceptionistRerunNodeCommandExecutesPendingReplacement(t *testing.T) {
	tmp := t.TempDir()
	store := receptionistpolicy.NewWorkOrderStore(filepath.Join(tmp, "state.json"))
	task := store.Create("rerun one node from shell", tmp, receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})

	engine := orchestrator.NewDAGEngine()
	worker := &shellTargetedWorker{}
	engine.RegisterWorker(worker)
	hub := orchestrator.NewHub(nil, engine)
	sessionStore := hub.SessionStore()
	baselineCheckpointID := seedShellCheckpoint(t, sessionStore, tmp, "baseline", "baseline")
	planCheckpointID := seedShellCheckpoint(t, sessionStore, tmp, "coordinator", "plan")

	store.Update(task.ID, func(task *workOrder) {
		task.Status = "failed"
		task.BaselineCheckpointID = baselineCheckpointID
		task.NodeCheckpoints = map[string]string{"plan": planCheckpointID}
		if err := receptionistpolicy.ApplyNodeReplacement(task, "execute", "Run the shell-targeted replacement.", "", time.Unix(1, 0)); err != nil {
			t.Fatal(err)
		}
	})
	shell := &receptionistShell{store: store}
	shell.runner = receptionistpolicy.NewWorkOrderRunner(store, hub, nil)

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/rerun-node 1 execute") {
			t.Fatal("expected /rerun-node to be handled")
		}
	})
	if !strings.Contains(out, "targeted replacement rerun completed") {
		t.Fatalf("rerun-node output missing success:\n%s", out)
	}
	if len(worker.specs) != 1 || worker.specs[0].NodeID != "execute" || worker.specs[0].InputCheckpointID != planCheckpointID {
		t.Fatalf("expected one targeted execute dispatch from plan checkpoint, got %#v", worker.specs)
	}
	updated, _ := store.Get(task.ID)
	if len(updated.NodeReplacements) != 1 || updated.NodeReplacements[0].Status != "executed_target_node" {
		t.Fatalf("expected executed replacement evidence, got %#v", updated.NodeReplacements)
	}
	if !strings.Contains(shell.renderTaskSummary(task.ID), "executed_target_node") {
		t.Fatalf("summary should show targeted replacement execution")
	}
}

func TestReceptionistRerunBranchCommandExecutesDownstream(t *testing.T) {
	tmp := t.TempDir()
	store := receptionistpolicy.NewWorkOrderStore(filepath.Join(tmp, "state.json"))
	task := store.Create("rerun branch from shell", tmp, receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})

	engine := orchestrator.NewDAGEngine()
	worker := &shellTargetedWorker{}
	engine.RegisterWorker(worker)
	hub := orchestrator.NewHub(nil, engine)
	sessionStore := hub.SessionStore()
	baselineCheckpointID := seedShellCheckpoint(t, sessionStore, tmp, "baseline", "baseline")
	planCheckpointID := seedShellCheckpoint(t, sessionStore, tmp, "coordinator", "plan")

	store.Update(task.ID, func(task *workOrder) {
		task.Status = "failed"
		task.BaselineCheckpointID = baselineCheckpointID
		task.NodeCheckpoints = map[string]string{"plan": planCheckpointID}
		if err := receptionistpolicy.ApplyNodeReplacement(task, "execute", "Run branch replacement.", "", time.Unix(1, 0)); err != nil {
			t.Fatal(err)
		}
	})
	shell := &receptionistShell{store: store}
	shell.runner = receptionistpolicy.NewWorkOrderRunner(store, hub, nil)

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/rerun-branch 1 execute") {
			t.Fatal("expected /rerun-branch to be handled")
		}
	})
	if !strings.Contains(out, "replacement branch rerun completed") {
		t.Fatalf("rerun-branch output missing success:\n%s", out)
	}
	if len(worker.specs) != 2 || worker.specs[0].NodeID != "execute" || worker.specs[1].NodeID != "summarize" {
		t.Fatalf("expected execute then summarize, got %#v", worker.specs)
	}
	updated, _ := store.Get(task.ID)
	if updated.NodeCheckpoints["summarize"] == "" {
		t.Fatalf("expected downstream summarize checkpoint, got %#v", updated.NodeCheckpoints)
	}
	if !strings.Contains(shell.renderTaskSummary(task.ID), "executed_downstream_node") {
		t.Fatalf("summary should show downstream recompute evidence")
	}
}

func TestReceptionistHelpShowsRerunNode(t *testing.T) {
	shell := &receptionistShell{}
	if !strings.Contains(shell.renderHelp(), "/rerun-node <id> <node>") {
		t.Fatalf("help should include /rerun-node:\n%s", shell.renderHelp())
	}
	if !strings.Contains(shell.renderHelp(), "/rerun-branch <id> <node>") {
		t.Fatalf("help should include /rerun-branch:\n%s", shell.renderHelp())
	}
}

func seedShellCheckpoint(t *testing.T, store *session.Store, tmp, role, marker string) string {
	t.Helper()
	dir := filepath.Join(tmp, "shell-snapshots", marker)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "marker.txt"), []byte(marker), 0644); err != nil {
		t.Fatal(err)
	}
	workspaceRef := store.SetWorkspaceSnapshot(&session.WorkspaceSnapshot{SourcePath: dir, StoredPath: dir})
	sessionID := store.NewSession(role, marker)
	checkpointID, err := store.NewCheckpoint(sessionID, &session.Checkpoint{
		SessionID:            sessionID,
		WorkspaceSnapshotRef: workspaceRef,
		Goal:                 marker,
		AgentName:            role,
		Backend:              session.BackendSandbox,
		Success:              true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return checkpointID
}
