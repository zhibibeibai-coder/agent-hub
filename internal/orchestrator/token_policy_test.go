package orchestrator

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type tokenPolicyCaptureWorker struct {
	mu    sync.Mutex
	specs []types.ExecutionSpec
}

func (w *tokenPolicyCaptureWorker) Name() string { return "token-policy-worker" }

func (w *tokenPolicyCaptureWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == types.BackendSandbox
}

func (w *tokenPolicyCaptureWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	_ = ctx
	w.mu.Lock()
	w.specs = append(w.specs, spec)
	w.mu.Unlock()
	return types.Result{
		TaskID:  spec.TaskID,
		Output:  "model used: " + spec.ModelOverride,
		Model:   spec.ModelOverride,
		Tokens:  42,
		Backend: spec.Backend,
	}, nil
}

func TestDAGEngineTokenPolicyUsesHistoryToOverrideModel(t *testing.T) {
	tmp := t.TempDir()
	store := session.NewStore()
	baselineCheckpointID := seedTokenPolicyBaseline(t, store, tmp)
	seedModelHistory(t, store, "coder", "expensive-model", 900, 820)
	seedModelHistory(t, store, "coder", "lean-model", 210, 190)

	worker := &tokenPolicyCaptureWorker{}
	engine := NewDAGEngine()
	engine.SetSessionStore(store)
	engine.RegisterWorker(worker)

	result, err := engine.ExecuteDAG(context.Background(), &types.DAG{
		Name: "token policy model override",
		Nodes: []*types.Node{{
			ID: "code",
			Task: types.Task{
				ID:    "task-code",
				Goal:  "implement efficiently",
				Agent: types.AgentSpec{Role: "coder", Model: "expensive-model"},
			},
		}},
	}, &phase1RunContext{
		runID:                "run-token-policy",
		baselineCheckpointID: baselineCheckpointID,
		runWorkspaceRoot:     filepath.Join(tmp, "run"),
	})
	if err != nil {
		t.Fatalf("ExecuteDAG returned error: %v", err)
	}
	if len(worker.specs) != 1 {
		t.Fatalf("expected one worker dispatch, got %d", len(worker.specs))
	}
	spec := worker.specs[0]
	if spec.ModelOverride != "lean-model" || !spec.TokenPolicy.Applied {
		t.Fatalf("expected policy-selected model in execution spec, got %#v", spec.TokenPolicy)
	}
	run := result.NodeRuns["code"]
	if run.TokenPolicy.ModelOverride != "lean-model" || !strings.Contains(run.TokenPolicy.Reason, "avg tokens") {
		t.Fatalf("expected node run policy evidence, got %#v", run.TokenPolicy)
	}
	if result.NodeOutput["code"] != "model used: lean-model" {
		t.Fatalf("expected worker to consume selected model, got %#v", result.NodeOutput)
	}
}

func TestDAGEngineTokenPolicySemanticReviewSkipsRecoveryRetry(t *testing.T) {
	tmp := t.TempDir()
	store := session.NewStore()
	baselineCheckpointID := seedTokenPolicyBaseline(t, store, tmp)
	seedFailedModelHistory(t, store, "researcher", "fast-model", false, 600)
	seedFailedModelHistory(t, store, "researcher", "deep-model", true, 900)

	worker := &tokenPolicyFailingWorker{}
	engine := NewDAGEngine()
	engine.SetSessionStore(store)
	engine.RegisterWorker(worker)

	result, err := engine.ExecuteDAG(context.Background(), &types.DAG{
		Name: "semantic failure should not blind retry",
		Nodes: []*types.Node{{
			ID: "research",
			Task: types.Task{
				ID:    "task-research",
				Goal:  "research with bad history",
				Agent: types.AgentSpec{Role: "researcher", Model: "fast-model"},
			},
		}},
	}, &phase1RunContext{
		runID:                "run-token-policy-retry",
		baselineCheckpointID: baselineCheckpointID,
		runWorkspaceRoot:     filepath.Join(tmp, "run"),
	})
	if err != nil {
		t.Fatalf("ExecuteDAG returned error: %v", err)
	}
	if worker.calls != 1 {
		t.Fatalf("semantic-review token policy must skip recovery retry, got %d calls", worker.calls)
	}
	run := result.NodeRuns["research"]
	if run.Recovered || run.TokenPolicy.RetryPreference != "semantic_review" ||
		run.TokenPolicy.ReplacementPreference != "consider_replacement" {
		t.Fatalf("expected semantic-review policy evidence without recovery, got %#v", run)
	}
}

func TestDAGEngineTokenPolicyConsumesUserFeedback(t *testing.T) {
	tmp := t.TempDir()
	store := session.NewStore()
	baselineCheckpointID := seedTokenPolicyBaseline(t, store, tmp)
	seedModelHistory(t, store, "coder", "cheap-model", 100, 110)
	seedModelHistory(t, store, "coder", "stable-model", 220, 230)
	store.RecordTokenFeedback(session.TokenFeedback{
		Role:      "coder",
		Model:     "cheap-model",
		Sentiment: "negative",
		Reason:    "user rejected generated patch quality",
	})

	worker := &tokenPolicyCaptureWorker{}
	engine := NewDAGEngine()
	engine.SetSessionStore(store)
	engine.RegisterWorker(worker)

	result, err := engine.ExecuteDAG(context.Background(), &types.DAG{
		Name: "token policy user feedback",
		Nodes: []*types.Node{{
			ID: "code",
			Task: types.Task{
				ID:    "task-code-feedback",
				Goal:  "implement with user feedback",
				Agent: types.AgentSpec{Role: "coder", Model: "cheap-model"},
			},
		}},
	}, &phase1RunContext{
		runID:                "run-token-policy-feedback",
		baselineCheckpointID: baselineCheckpointID,
		runWorkspaceRoot:     filepath.Join(tmp, "run"),
	})
	if err != nil {
		t.Fatalf("ExecuteDAG returned error: %v", err)
	}
	spec := worker.specs[0]
	if spec.ModelOverride != "stable-model" || !spec.TokenPolicy.Applied {
		t.Fatalf("expected feedback to steer model selection, got %#v", spec.TokenPolicy)
	}
	foundFeedback := false
	for _, evidence := range result.NodeRuns["code"].TokenPolicy.Evidence {
		if evidence.Kind == "user_feedback" && evidence.Model == "cheap-model" {
			foundFeedback = true
		}
	}
	if !foundFeedback {
		t.Fatalf("expected user feedback evidence, got %#v", result.NodeRuns["code"].TokenPolicy.Evidence)
	}
}

type tokenPolicyFailingWorker struct {
	calls int
}

func (w *tokenPolicyFailingWorker) Name() string { return "token-policy-failing-worker" }

func (w *tokenPolicyFailingWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == types.BackendSandbox
}

func (w *tokenPolicyFailingWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	_ = ctx
	w.calls++
	return types.Result{
		TaskID:  spec.TaskID,
		Error:   "semantic failure",
		Model:   spec.ModelOverride,
		Tokens:  10,
		Backend: spec.Backend,
	}, errors.New("semantic failure")
}

func seedTokenPolicyBaseline(t *testing.T, store *session.Store, tmp string) string {
	t.Helper()
	baselineDir := filepath.Join(tmp, "baseline")
	if err := os.MkdirAll(baselineDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(baselineDir, "seed.txt"), []byte("seed"), 0644); err != nil {
		t.Fatal(err)
	}
	workspaceRef := store.SetWorkspaceSnapshot(&session.WorkspaceSnapshot{SourcePath: baselineDir, StoredPath: baselineDir})
	sessionID := store.NewSession("baseline", "token policy baseline")
	checkpointID, err := store.NewCheckpoint(sessionID, &session.Checkpoint{
		SessionID:            sessionID,
		WorkspaceSnapshotRef: workspaceRef,
		Goal:                 "token policy baseline",
		AgentName:            "baseline",
		Backend:              session.BackendSandbox,
		Success:              true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return checkpointID
}

func seedFailedModelHistory(t *testing.T, store *session.Store, role, model string, degraded bool, tokens int) {
	t.Helper()
	sessionID := store.NewSession(role, "failed historical "+model)
	if _, err := store.NewCheckpoint(sessionID, &session.Checkpoint{
		SessionID:      sessionID,
		Goal:           "failed historical " + model,
		AgentName:      role,
		Backend:        session.BackendSandbox,
		ModelUsed:      model,
		TokensUsed:     tokens,
		Success:        false,
		Degraded:       degraded,
		FallbackReason: "historical semantic failure",
	}); err != nil {
		t.Fatal(err)
	}
}

func seedModelHistory(t *testing.T, store *session.Store, role, model string, tokens ...int) {
	t.Helper()
	for _, tokenCount := range tokens {
		sessionID := store.NewSession(role, "historical "+model)
		if _, err := store.NewCheckpoint(sessionID, &session.Checkpoint{
			SessionID:  sessionID,
			Goal:       "historical " + model,
			AgentName:  role,
			Backend:    session.BackendSandbox,
			ModelUsed:  model,
			TokensUsed: tokenCount,
			Success:    true,
		}); err != nil {
			t.Fatal(err)
		}
	}
}
