package orchestrator

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestRunTargetNodeDefaultWorkspaceRootIsUniqueForSameNode(t *testing.T) {
	worker := &targetWorkspaceWorker{}
	engine := NewDAGEngine()
	engine.RegisterWorker(worker)
	hub := NewHub(nil, engine)
	req := TargetNodeRequest{
		RunID:                "target-unique",
		Node:                 targetWorkspaceNode(),
		BaselineCheckpointID: seedTargetWorkspaceBaseline(t, hub),
		HostWorkspaceRoot:    t.TempDir(),
	}

	if _, err := hub.RunTargetNode(context.Background(), req); err != nil {
		t.Fatalf("first target run: %v", err)
	}
	if _, err := hub.RunTargetNode(context.Background(), req); err != nil {
		t.Fatalf("second target run: %v", err)
	}
	if len(worker.workspaceDirs) != 2 || worker.workspaceDirs[0] == worker.workspaceDirs[1] {
		t.Fatalf("expected unique target workspaces, got %#v", worker.workspaceDirs)
	}
}

func targetWorkspaceNode() *types.Node {
	return &types.Node{ID: "execute", Task: types.Task{ID: "execute", Goal: "run target", Agent: types.AgentSpec{Name: "coder", Role: "coder"}}}
}

func seedTargetWorkspaceBaseline(t *testing.T, hub *Hub) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "seed.txt"), []byte("seed"), 0o644); err != nil {
		t.Fatal(err)
	}
	store := hub.SessionStore()
	workspaceRef := store.SetWorkspaceSnapshot(&session.WorkspaceSnapshot{SourcePath: dir, StoredPath: dir})
	sessionID := store.NewSession("baseline", "target")
	result, err := store.NewCheckpoint(sessionID, &session.Checkpoint{
		SessionID:            sessionID,
		WorkspaceSnapshotRef: workspaceRef,
		Goal:                 "target",
		AgentName:            "baseline",
		Backend:              session.BackendSandbox,
		Success:              true,
		TaskResults:          map[string]string{},
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

type targetWorkspaceWorker struct {
	workspaceDirs []string
}

func (w *targetWorkspaceWorker) Name() string { return "target-workspace-worker" }

func (w *targetWorkspaceWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == types.BackendSandbox
}

func (w *targetWorkspaceWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	_ = ctx
	w.workspaceDirs = append(w.workspaceDirs, filepath.Clean(spec.WorkspaceDir))
	return types.Result{TaskID: spec.TaskID, Output: "ok", Backend: spec.Backend}, nil
}
