package orchestrator

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type tokenPolicyDurationWorker struct{}

func (w tokenPolicyDurationWorker) Name() string { return "token-policy-duration-worker" }

func (w tokenPolicyDurationWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == types.BackendSandbox
}

func (w tokenPolicyDurationWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	_ = ctx
	time.Sleep(5 * time.Millisecond)
	return types.Result{
		TaskID:  spec.TaskID,
		Output:  "duration recorded",
		Model:   spec.ModelOverride,
		Tokens:  77,
		Backend: spec.Backend,
	}, nil
}

func TestDAGEngineRecordsCheckpointDurationForTokenPolicyHistory(t *testing.T) {
	tmp := t.TempDir()
	store := session.NewStore()
	baselineCheckpointID := seedTokenPolicyBaseline(t, store, tmp)
	seedModelHistory(t, store, "coder", "lean-model", 210, 220)

	engine := NewDAGEngine()
	engine.SetSessionStore(store)
	engine.RegisterWorker(tokenPolicyDurationWorker{})

	result, err := engine.ExecuteDAG(context.Background(), &types.DAG{
		Name: "token policy duration recording",
		Nodes: []*types.Node{{
			ID: "code",
			Task: types.Task{
				ID:    "task-code-duration",
				Goal:  "record duration metric",
				Agent: types.AgentSpec{Role: "coder", Model: "expensive-model"},
			},
		}},
	}, &phase1RunContext{
		runID:                "run-token-policy-duration",
		baselineCheckpointID: baselineCheckpointID,
		runWorkspaceRoot:     filepath.Join(tmp, "run"),
	})
	if err != nil {
		t.Fatalf("ExecuteDAG returned error: %v", err)
	}

	checkpoint := store.GetCheckpoint(result.NodeCheckpoints["code"])
	if checkpoint == nil {
		t.Fatalf("expected node checkpoint, got %#v", result.NodeCheckpoints)
	}
	if checkpoint.DurationMillis <= 0 {
		t.Fatalf("expected non-zero checkpoint duration for token policy history, got %#v", checkpoint)
	}
	if checkpoint.ModelUsed != "lean-model" {
		t.Fatalf("expected policy-selected model recorded on checkpoint, got %q", checkpoint.ModelUsed)
	}
}
