package orchestrator

import (
	"context"
	"fmt"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/middleware"
	"github.com/zhibibeibai-coder/agent-hub/internal/tokenpolicy"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type retryOnceWorker struct {
	calls int
}

func (w *retryOnceWorker) Name() string { return "retry-once-worker" }

func (w *retryOnceWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == types.BackendGoroutine
}

func (w *retryOnceWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	_ = ctx
	w.calls++
	if w.calls == 1 {
		err := fmt.Errorf("transient failure for %s", spec.NodeID)
		return types.Result{TaskID: spec.TaskID, Backend: spec.Backend, Error: err.Error()}, err
	}
	return types.Result{
		TaskID:  spec.TaskID,
		Output:  "retry succeeded",
		Backend: spec.Backend,
	}, nil
}

type retryAfterWorker struct {
	calls     int
	succeedOn int
}

func (w *retryAfterWorker) Name() string { return "retry-after-worker" }

func (w *retryAfterWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == types.BackendGoroutine
}

func (w *retryAfterWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	_ = ctx
	w.calls++
	if w.calls < w.succeedOn {
		err := fmt.Errorf("transient failure %d for %s", w.calls, spec.NodeID)
		return types.Result{TaskID: spec.TaskID, Backend: spec.Backend, Error: err.Error()}, err
	}
	return types.Result{
		TaskID:  spec.TaskID,
		Output:  "eventual retry success",
		Backend: spec.Backend,
	}, nil
}

type noRecoveryRetryPolicy struct{}

func (noRecoveryRetryPolicy) Decide(tokenpolicy.Input) types.TokenPolicyDecision {
	return types.TokenPolicyDecision{
		Applied:         true,
		RetryPreference: "semantic_review",
		Reason:          "test disables checkpoint recovery",
	}
}

func TestExecuteDAGUsesNodeRetryContractForTransientWorkerFailure(t *testing.T) {
	worker := &retryOnceWorker{}
	hub := newDAGStateTestHub(worker)
	hub.engine.SetTokenPolicy(noRecoveryRetryPolicy{})
	result, err := hub.RunDAGWithOptions(context.Background(), &types.DAG{
		Name: "node retry contract",
		Nodes: []*types.Node{{
			ID: "retry",
			Task: types.Task{
				ID:    "retry",
				Goal:  "retry transient failure once",
				Agent: types.AgentSpec{Role: "tester", MaxRetries: 1},
			},
		}},
	}, RunOptions{HostWorkspaceRoot: seedWorkspace(t)})
	if err != nil {
		t.Fatalf("RunDAGWithOptions returned error: %v", err)
	}
	if worker.calls != 2 {
		t.Fatalf("expected one retry after transient failure, got %d calls", worker.calls)
	}
	if len(result.Errors) != 0 || result.NodeOutput["retry"] != "retry succeeded" {
		t.Fatalf("expected retry node to complete without recorded DAG errors, result=%#v", result)
	}
	if run := result.NodeRuns["retry"]; run.Status != "completed" || !run.Success || run.MaxRetries != 1 || run.Attempts != 2 {
		t.Fatalf("expected completed node run with retry contract, got %#v", run)
	}
	if result.NodeRuns["retry"].Recovered {
		t.Fatalf("node retry contract should not depend on checkpoint recovery, got %#v", result.NodeRuns["retry"])
	}
}

func TestExecuteDAGWithZeroNodeRetriesDoesNotRetryTransientWorkerFailure(t *testing.T) {
	worker := &retryOnceWorker{}
	hub := newDAGStateTestHub(worker)
	hub.engine.SetTokenPolicy(noRecoveryRetryPolicy{})
	result, err := hub.RunDAGWithOptions(context.Background(), &types.DAG{
		Name: "node retry disabled",
		Nodes: []*types.Node{{
			ID: "single",
			Task: types.Task{
				ID:    "single",
				Goal:  "do not retry transient failure",
				Agent: types.AgentSpec{Role: "tester", MaxRetries: 0},
			},
		}},
	}, RunOptions{HostWorkspaceRoot: seedWorkspace(t)})
	if err != nil {
		t.Fatalf("RunDAGWithOptions returned error: %v", err)
	}
	if worker.calls != 1 {
		t.Fatalf("expected no retry when MaxRetries is zero, got %d calls", worker.calls)
	}
	run := result.NodeRuns["single"]
	if run.Status != "failed" || run.Success || run.MaxRetries != 0 || run.Attempts != 1 || run.Recovered {
		t.Fatalf("expected failed node run without retry or recovery, got %#v", run)
	}
	if len(result.Errors) == 0 {
		t.Fatalf("expected recorded DAG error for unretried failure, got %#v", result)
	}
}

func TestExecuteDAGDoesNotMultiplyNodeRetryAndGlobalRetryMiddleware(t *testing.T) {
	worker := &retryAfterWorker{succeedOn: 3}
	hub := newDAGStateTestHub(worker)
	hub.engine.SetTokenPolicy(noRecoveryRetryPolicy{})
	hub.SetMiddleware(middleware.RetryMiddleware(3, 0))
	result, err := hub.RunDAGWithOptions(context.Background(), &types.DAG{
		Name: "node retry does not multiply",
		Nodes: []*types.Node{{
			ID: "bounded",
			Task: types.Task{
				ID:    "bounded",
				Goal:  "retry only according to node contract",
				Agent: types.AgentSpec{Role: "tester", MaxRetries: 1},
			},
		}},
	}, RunOptions{HostWorkspaceRoot: seedWorkspace(t)})
	if err != nil {
		t.Fatalf("RunDAGWithOptions returned error: %v", err)
	}
	if worker.calls != 2 {
		t.Fatalf("expected node retry budget to cap calls at two, got %d", worker.calls)
	}
	run := result.NodeRuns["bounded"]
	if run.Status != "failed" || run.Success || run.MaxRetries != 1 || run.Attempts != 2 || len(result.Errors) == 0 {
		t.Fatalf("expected failure after one node retry without global multiplication, result=%#v run=%#v", result, run)
	}
}
