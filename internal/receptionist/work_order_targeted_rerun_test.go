package receptionist

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type targetedReplacementWorker struct {
	specs []types.ExecutionSpec
}

func (w *targetedReplacementWorker) Name() string { return "targeted-replacement-worker" }

func (w *targetedReplacementWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == types.BackendSandbox
}

func (w *targetedReplacementWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	_ = ctx
	w.specs = append(w.specs, spec)
	if err := os.WriteFile(filepath.Join(spec.WorkspaceDir, "replacement.txt"), []byte(spec.Goal), 0644); err != nil {
		return types.Result{}, err
	}
	return types.Result{
		TaskID:  spec.TaskID,
		Output:  "targeted replacement completed",
		Model:   spec.ModelOverride,
		Tokens:  17,
		Backend: spec.Backend,
	}, nil
}

func TestWorkOrderRunnerRunsPendingReplacementNodeOnly(t *testing.T) {
	tmp := t.TempDir()
	store := NewWorkOrderStore(filepath.Join(tmp, "state.json"))
	task := store.Create("rerun one replaced node", tmp, RouteDecision{TaskType: "general", Route: "hub:auto"})

	engine := orchestrator.NewDAGEngine()
	worker := &targetedReplacementWorker{}
	engine.RegisterWorker(worker)
	hub := orchestrator.NewHub(nil, engine)
	sessionStore := hub.SessionStore()
	baselineCheckpointID := seedTargetCheckpoint(t, sessionStore, tmp, "baseline", "baseline")
	upstreamCheckpointID := seedTargetCheckpoint(t, sessionStore, tmp, "researcher", "related-work")

	store.Update(task.ID, func(task *WorkOrder) {
		task.Status = "failed"
		task.BaselineCheckpointID = baselineCheckpointID
		task.NodeCheckpoints = map[string]string{
			"plan": upstreamCheckpointID,
		}
		if err := ApplyNodeReplacement(task, "execute", "Run the replacement execution node from the plan checkpoint.", "", time.Unix(1, 0)); err != nil {
			t.Fatal(err)
		}
	})

	runner := NewWorkOrderRunner(store, hub, nil)
	if err := runner.RunReplacementNode(context.Background(), task.ID, "execute"); err != nil {
		t.Fatalf("RunReplacementNode returned error: %v", err)
	}

	stored, _ := store.Get(task.ID)
	if stored.Status != "failed" {
		t.Fatalf("targeted replacement should not mark the whole task completed, got %s", stored.Status)
	}
	if len(stored.NodeReplacements) != 1 || stored.NodeReplacements[0].Status != "executed_target_node" {
		t.Fatalf("expected executed replacement evidence, got %#v", stored.NodeReplacements)
	}
	if len(worker.specs) != 1 || worker.specs[0].NodeID != "execute" {
		t.Fatalf("expected only execute to run, got %#v", worker.specs)
	}
	if worker.specs[0].Agent.MaxRetries != 2 {
		t.Fatalf("expected targeted replacement to carry plan retry contract, got %#v", worker.specs[0].Agent)
	}
	if worker.specs[0].InputCheckpointID != upstreamCheckpointID {
		t.Fatalf("expected targeted run to use upstream checkpoint %q, got %q", upstreamCheckpointID, worker.specs[0].InputCheckpointID)
	}
	if stored.NodeCheckpoints["execute"] == "" || stored.NodeRuns["execute"].OutputCheckpointID == "" {
		t.Fatalf("expected targeted node checkpoint/run evidence, checkpoints=%#v runs=%#v", stored.NodeCheckpoints, stored.NodeRuns)
	}
	if stored.NodeRuns["execute"].MaxRetries != 2 {
		t.Fatalf("expected targeted node run ledger to preserve retry contract, got %#v", stored.NodeRuns["execute"])
	}
	if stored.NodeCheckpoints["summarize"] != "" {
		t.Fatalf("targeted rerun should not run downstream summarize node: %#v", stored.NodeCheckpoints)
	}
}

func TestWorkOrderRunnerRunsReplacementSubgraphDownstream(t *testing.T) {
	tmp := t.TempDir()
	store := NewWorkOrderStore(filepath.Join(tmp, "state.json"))
	task := store.Create("rerun replacement branch", tmp, RouteDecision{TaskType: "general", Route: "hub:auto"})

	engine := orchestrator.NewDAGEngine()
	worker := &targetedReplacementWorker{}
	engine.RegisterWorker(worker)
	hub := orchestrator.NewHub(nil, engine)
	sessionStore := hub.SessionStore()
	baselineCheckpointID := seedTargetCheckpoint(t, sessionStore, tmp, "baseline", "baseline")
	planCheckpointID := seedTargetCheckpoint(t, sessionStore, tmp, "coordinator", "plan")

	store.Update(task.ID, func(task *WorkOrder) {
		task.Status = "failed"
		task.BaselineCheckpointID = baselineCheckpointID
		task.NodeCheckpoints = map[string]string{"plan": planCheckpointID}
		if err := ApplyNodeReplacement(task, "execute", "Run replacement execution before downstream summary.", "", time.Unix(1, 0)); err != nil {
			t.Fatal(err)
		}
	})

	runner := NewWorkOrderRunner(store, hub, nil)
	if err := runner.RunReplacementSubgraph(context.Background(), task.ID, "execute"); err != nil {
		t.Fatalf("RunReplacementSubgraph returned error: %v", err)
	}

	stored, _ := store.Get(task.ID)
	if len(worker.specs) != 2 || worker.specs[0].NodeID != "execute" || worker.specs[1].NodeID != "summarize" {
		t.Fatalf("expected execute then downstream summarize, got %#v", worker.specs)
	}
	if worker.specs[1].InputCheckpointID != stored.NodeCheckpoints["execute"] {
		t.Fatalf("downstream summarize should use replacement execute checkpoint, got %q want %q", worker.specs[1].InputCheckpointID, stored.NodeCheckpoints["execute"])
	}
	if stored.NodeCheckpoints["summarize"] == "" || stored.NodeRuns["summarize"].OutputCheckpointID == "" {
		t.Fatalf("expected downstream checkpoint/run evidence, checkpoints=%#v runs=%#v", stored.NodeCheckpoints, stored.NodeRuns)
	}
	if len(stored.NodeReplacements) < 2 || stored.NodeReplacements[1].Status != "executed_downstream_node" {
		t.Fatalf("expected downstream recompute evidence, got %#v", stored.NodeReplacements)
	}
}

func seedTargetCheckpoint(t *testing.T, store *session.Store, tmp, role, marker string) string {
	t.Helper()
	dir := filepath.Join(tmp, "snapshots", marker)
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
