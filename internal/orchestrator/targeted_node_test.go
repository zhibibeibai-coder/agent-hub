package orchestrator

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestExecuteTargetNodeUsesDependencyCheckpoint(t *testing.T) {
	tmp := t.TempDir()
	store := session.NewStore()
	baselineCheckpointID := seedTokenPolicyBaseline(t, store, tmp)
	upstreamCheckpointID := seedModelHistoryWithWorkspace(t, store, tmp, "researcher", "research-model", 300, "upstream")

	worker := &tokenPolicyCaptureWorker{}
	engine := NewDAGEngine()
	engine.SetSessionStore(store)
	engine.RegisterWorker(worker)

	result, err := engine.ExecuteTargetNode(context.Background(), TargetNodeRequest{
		RunID:                 "target-run",
		Goal:                  "rerun synthesize only",
		Node:                  targetTestNode("synthesize", []string{"research"}),
		BaselineCheckpointID:  baselineCheckpointID,
		DependencyCheckpoints: map[string]string{"research": upstreamCheckpointID},
		RunWorkspaceRoot:      filepath.Join(tmp, "run"),
	})
	if err != nil {
		t.Fatalf("ExecuteTargetNode returned error: %v", err)
	}
	if len(result.Errors) > 0 {
		t.Fatalf("targeted node should succeed, got errors %#v", result.Errors)
	}
	if len(worker.specs) != 1 {
		t.Fatalf("expected one targeted worker dispatch, got %d", len(worker.specs))
	}
	spec := worker.specs[0]
	if spec.InputCheckpointID != upstreamCheckpointID {
		t.Fatalf("expected upstream checkpoint %q, got %q", upstreamCheckpointID, spec.InputCheckpointID)
	}
	if _, err := os.Stat(filepath.Join(spec.WorkspaceDir, "marker.txt")); err != nil {
		t.Fatalf("expected workspace restored from upstream checkpoint: %v", err)
	}
	if result.NodeCheckpoints["synthesize"] == "" || result.NodeRuns["synthesize"].InputCheckpointID != upstreamCheckpointID {
		t.Fatalf("expected targeted run lineage, result=%#v run=%#v", result.NodeCheckpoints, result.NodeRuns["synthesize"])
	}
}

func TestExecuteTargetNodeUsesNodeRetryContractForTransientWorkerFailure(t *testing.T) {
	tmp := t.TempDir()
	store := session.NewStore()
	baselineCheckpointID := seedTokenPolicyBaseline(t, store, tmp)
	worker := &retryOnceWorker{}
	engine := NewDAGEngine()
	engine.SetDefaultBackend(types.BackendGoroutine)
	engine.SetSessionStore(store)
	engine.SetTokenPolicy(noRecoveryRetryPolicy{})
	engine.RegisterWorker(worker)

	node := targetTestNode("repair", nil)
	node.Task.Agent.MaxRetries = 1
	result, err := engine.ExecuteTargetNode(context.Background(), TargetNodeRequest{
		RunID:                "target-retry-run",
		Goal:                 "rerun repair only",
		Node:                 node,
		BaselineCheckpointID: baselineCheckpointID,
		RunWorkspaceRoot:     filepath.Join(tmp, "run"),
	})
	if err != nil {
		t.Fatalf("ExecuteTargetNode returned error: %v", err)
	}
	if worker.calls != 2 {
		t.Fatalf("expected targeted node retry after transient failure, got %d calls", worker.calls)
	}
	run := result.NodeRuns["repair"]
	if len(result.Errors) != 0 || run.Status != "completed" || !run.Success || run.MaxRetries != 1 || run.Attempts != 2 || run.Recovered {
		t.Fatalf("expected targeted node to complete via retry contract without recovery, result=%#v run=%#v", result, run)
	}
}

func targetTestNode(id string, deps []string) *types.Node {
	return &types.Node{
		ID:        id,
		DependsOn: deps,
		Task: types.Task{
			ID:    "task-" + id,
			Goal:  "targeted goal for " + id,
			Agent: types.AgentSpec{Role: "synthesizer", Model: "target-model"},
		},
	}
}
