package orchestrator

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestDAGEngineTokenPolicyReusesSuccessfulRoleCheckpoint(t *testing.T) {
	tmp := t.TempDir()
	store := session.NewStore()
	baselineCheckpointID := seedTokenPolicyBaseline(t, store, tmp)
	expensiveCheckpointID := seedModelHistoryWithWorkspace(t, store, tmp, "coder", "expensive-model", 900, "expensive")
	leanCheckpointID := seedModelHistoryWithWorkspace(t, store, tmp, "coder", "lean-model", 180, "lean")
	seedModelHistory(t, store, "coder", "lean-model", 210)

	worker := &tokenPolicyCaptureWorker{}
	engine := NewDAGEngine()
	engine.SetSessionStore(store)
	engine.RegisterWorker(worker)

	_, err := engine.ExecuteDAG(context.Background(), &types.DAG{
		Name: "token policy checkpoint reuse",
		Nodes: []*types.Node{{
			ID: "code",
			Task: types.Task{
				ID:    "task-code-checkpoint",
				Goal:  "start from efficient checkpoint",
				Agent: types.AgentSpec{Role: "coder", Model: "expensive-model"},
			},
		}},
	}, &phase1RunContext{
		runID:                "run-token-policy-checkpoint",
		baselineCheckpointID: baselineCheckpointID,
		runWorkspaceRoot:     filepath.Join(tmp, "run"),
	})
	if err != nil {
		t.Fatalf("ExecuteDAG returned error: %v", err)
	}

	spec := worker.specs[0]
	if spec.InputCheckpointID != leanCheckpointID {
		t.Fatalf("expected policy to reuse lean checkpoint %q, got %q", leanCheckpointID, spec.InputCheckpointID)
	}
	if spec.InputCheckpointID == baselineCheckpointID || spec.InputCheckpointID == expensiveCheckpointID {
		t.Fatalf("policy reused wrong checkpoint: %q", spec.InputCheckpointID)
	}
	if spec.TokenPolicy.CheckpointPreference != "reuse_successful_role_checkpoint" {
		t.Fatalf("expected checkpoint policy evidence, got %#v", spec.TokenPolicy)
	}
	if spec.WorkspaceSnapshotRef == "" {
		t.Fatalf("expected reused checkpoint workspace snapshot")
	}
	if _, err := os.Stat(filepath.Join(spec.WorkspaceDir, "marker.txt")); err != nil {
		t.Fatalf("expected workspace restored from reused checkpoint: %v", err)
	}
}

func TestDAGEngineTokenPolicyKeepsDAGDependencyCheckpoint(t *testing.T) {
	tmp := t.TempDir()
	store := session.NewStore()
	baselineCheckpointID := seedTokenPolicyBaseline(t, store, tmp)
	leanCheckpointID := seedModelHistoryWithWorkspace(t, store, tmp, "coder", "lean-model", 180, "lean")
	seedModelHistory(t, store, "coder", "lean-model", 210)
	seedModelHistory(t, store, "coder", "expensive-model", 900, 820)

	worker := &tokenPolicyCaptureWorker{}
	engine := NewDAGEngine()
	engine.SetSessionStore(store)
	engine.RegisterWorker(worker)

	result, err := engine.ExecuteDAG(context.Background(), &types.DAG{
		Name: "token policy dependency checkpoint",
		Nodes: []*types.Node{
			{
				ID: "build",
				Task: types.Task{
					ID:    "task-build",
					Goal:  "build upstream result",
					Agent: types.AgentSpec{Role: "builder", Model: "builder-model"},
				},
			},
			{
				ID:        "package",
				DependsOn: []string{"build"},
				Task: types.Task{
					ID:    "task-package",
					Goal:  "package upstream result",
					Agent: types.AgentSpec{Role: "coder", Model: "expensive-model"},
				},
			},
		},
	}, &phase1RunContext{
		runID:                "run-token-policy-dependency",
		baselineCheckpointID: baselineCheckpointID,
		runWorkspaceRoot:     filepath.Join(tmp, "run"),
	})
	if err != nil {
		t.Fatalf("ExecuteDAG returned error: %v", err)
	}

	var packageSpec types.ExecutionSpec
	for _, spec := range worker.specs {
		if spec.NodeID == "package" {
			packageSpec = spec
		}
	}
	if packageSpec.NodeID == "" {
		t.Fatalf("expected package worker spec, got %#v", worker.specs)
	}
	if packageSpec.InputCheckpointID != result.NodeCheckpoints["build"] {
		t.Fatalf("dependent node must use upstream checkpoint %q, got %q", result.NodeCheckpoints["build"], packageSpec.InputCheckpointID)
	}
	if packageSpec.InputCheckpointID == leanCheckpointID {
		t.Fatalf("dependent node incorrectly reused historical checkpoint %q", leanCheckpointID)
	}
}

func seedModelHistoryWithWorkspace(t *testing.T, store *session.Store, tmp, role, model string, tokens int, marker string) string {
	t.Helper()
	dir := filepath.Join(tmp, "history", role, model, marker)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "marker.txt"), []byte(marker), 0644); err != nil {
		t.Fatal(err)
	}
	workspaceRef := store.SetWorkspaceSnapshot(&session.WorkspaceSnapshot{SourcePath: dir, StoredPath: dir})
	sessionID := store.NewSession(role, "historical "+model)
	checkpointID, err := store.NewCheckpoint(sessionID, &session.Checkpoint{
		SessionID:            sessionID,
		WorkspaceSnapshotRef: workspaceRef,
		Goal:                 "historical " + model,
		AgentName:            role,
		Backend:              session.BackendSandbox,
		ModelUsed:            model,
		TokensUsed:           tokens,
		Success:              true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return checkpointID
}
