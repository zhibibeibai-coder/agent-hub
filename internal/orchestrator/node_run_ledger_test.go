package orchestrator

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type ledgerSuccessWorker struct{}

func (ledgerSuccessWorker) Name() string { return "ledger-worker" }

func (ledgerSuccessWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == types.BackendSandbox
}

func (ledgerSuccessWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	_ = ctx
	return types.Result{
		TaskID:  spec.TaskID,
		Output:  "ledger worker completed",
		Model:   "fake-ledger-model",
		Tokens:  7,
		Backend: spec.Backend,
	}, nil
}

func TestFileNodeRunLedgerPersistsAndUpsertsByRunAndNode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger", "node-runs.json")
	ledger, err := NewFileNodeRunLedger(path)
	if err != nil {
		t.Fatalf("NewFileNodeRunLedger returned error: %v", err)
	}

	started := time.Date(2026, 6, 8, 12, 0, 0, 0, time.UTC)
	if err := ledger.RecordNodeRun(context.Background(), NodeRunRecord{
		RunID:             "run-1",
		NodeID:            "experiment",
		Status:            "running",
		WorkerName:        "sandbox-worker",
		Backend:           types.BackendSandbox,
		InputCheckpointID: "ckpt-in",
		StartedAt:         started,
	}); err != nil {
		t.Fatalf("record running node run: %v", err)
	}
	if err := ledger.RecordNodeRun(context.Background(), NodeRunRecord{
		RunID:              "run-1",
		NodeID:             "experiment",
		Status:             "completed",
		WorkerName:         "sandbox-worker",
		Backend:            types.BackendSandbox,
		InputCheckpointID:  "ckpt-in",
		OutputCheckpointID: "ckpt-out",
		Success:            true,
		StartedAt:          started,
		FinishedAt:         started.Add(time.Second),
		Duration:           time.Second,
	}); err != nil {
		t.Fatalf("record completed node run: %v", err)
	}
	if err := ledger.RecordNodeRun(context.Background(), NodeRunRecord{
		RunID:  "run-2",
		NodeID: "other",
		Status: "completed",
	}); err != nil {
		t.Fatalf("record other run: %v", err)
	}

	reloaded, err := NewFileNodeRunLedger(path)
	if err != nil {
		t.Fatalf("reload ledger: %v", err)
	}
	records, err := reloaded.ListNodeRuns(context.Background(), "run-1")
	if err != nil {
		t.Fatalf("list run records: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("expected one upserted record, got %#v", records)
	}
	record := records[0]
	if record.RunID != "run-1" ||
		record.NodeID != "experiment" ||
		record.Status != "completed" ||
		record.OutputCheckpointID != "ckpt-out" ||
		!record.Success ||
		record.WorkerName != "sandbox-worker" {
		t.Fatalf("unexpected reloaded node run record: %#v", record)
	}
	if reloaded.Description() == "" {
		t.Fatalf("expected ledger description")
	}
}

func TestDAGEngineRecordsNodeRunsToConfiguredLedger(t *testing.T) {
	tmp := t.TempDir()
	baselineDir := filepath.Join(tmp, "baseline")
	if err := os.MkdirAll(baselineDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(baselineDir, "seed.txt"), []byte("seed"), 0644); err != nil {
		t.Fatal(err)
	}

	store := session.NewStore()
	baselineSessionID := store.NewSession("baseline", "ledger dag")
	workspaceRef := store.SetWorkspaceSnapshot(&session.WorkspaceSnapshot{
		SourcePath: baselineDir,
		StoredPath: baselineDir,
		Backend:    "file",
	})
	baselineCheckpointID, err := store.NewCheckpoint(baselineSessionID, &session.Checkpoint{
		SessionID:            baselineSessionID,
		WorkspaceSnapshotRef: workspaceRef,
		Goal:                 "ledger dag",
		AgentName:            "baseline",
		Backend:              session.BackendSandbox,
		Success:              true,
		Context:              map[string]any{"seed": true},
	})
	if err != nil {
		t.Fatal(err)
	}

	ledger, err := NewFileNodeRunLedger(filepath.Join(tmp, "node-runs.json"))
	if err != nil {
		t.Fatal(err)
	}
	engine := NewDAGEngine()
	engine.SetSessionStore(store)
	engine.SetNodeRunLedger(ledger)
	engine.RegisterWorker(ledgerSuccessWorker{})

	result, err := engine.ExecuteDAG(context.Background(), &types.DAG{
		Name: "ledger dag",
		Nodes: []*types.Node{{
			ID: "experiment",
			Task: types.Task{
				ID:    "task-experiment",
				Goal:  "produce node ledger facts",
				Agent: types.AgentSpec{Role: "experimenter"},
			},
		}},
	}, &phase1RunContext{
		runID:                "run-ledger-1",
		baselineCheckpointID: baselineCheckpointID,
		runWorkspaceRoot:     filepath.Join(tmp, "run"),
	})
	if err != nil {
		t.Fatalf("ExecuteDAG returned error: %v", err)
	}
	outputCheckpointID := result.NodeCheckpoints["experiment"]
	if result.RunID != "run-ledger-1" || outputCheckpointID == "" {
		t.Fatalf("expected run id and node checkpoint in result, got %#v", result)
	}

	records, err := ledger.ListNodeRuns(context.Background(), "run-ledger-1")
	if err != nil {
		t.Fatalf("list node runs: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("expected one node ledger record, got %#v", records)
	}
	record := records[0]
	if record.RunID != "run-ledger-1" ||
		record.NodeID != "experiment" ||
		record.TaskID != "task-experiment" ||
		record.Status != "completed" ||
		!record.Success ||
		record.WorkerName != "ledger-worker" ||
		record.Backend != types.BackendSandbox ||
		record.InputCheckpointID != baselineCheckpointID ||
		record.OutputCheckpointID != outputCheckpointID ||
		record.OutputSessionID == "" ||
		record.WorkspaceSnapshotRef == "" ||
		record.Model != "fake-ledger-model" ||
		record.Tokens != 7 {
		t.Fatalf("unexpected ledger record: %#v", record)
	}
}
