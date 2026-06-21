package worker

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type contractStubWorker struct {
	result types.Result
	err    error
	calls  int
}

func (w *contractStubWorker) Name() string { return "contract-stub" }

func (w *contractStubWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == types.BackendSandbox
}

func (w *contractStubWorker) Execute(context.Context, types.ExecutionSpec) (types.Result, error) {
	w.calls++
	return w.result, w.err
}

func TestWorkerProcessContractWorkerRejectsIncompleteTaskEnvelope(t *testing.T) {
	stub := &contractStubWorker{}
	worker := NewWorkerProcessContractWorker(stub)

	_, err := worker.Execute(context.Background(), types.ExecutionSpec{
		TaskID:               "task-1",
		InputSessionID:       "session-1",
		InputCheckpointID:    "ckpt-1",
		WorkspaceSnapshotRef: "ws-1",
		Backend:              types.BackendSandbox,
	})

	if err == nil || !strings.Contains(err.Error(), "node_id") {
		t.Fatalf("expected missing node_id contract error, got %v", err)
	}
	if stub.calls != 0 {
		t.Fatalf("invalid task envelope must not reach worker, calls=%d", stub.calls)
	}
}

func TestWorkerProcessContractWorkerRejectsIncompleteResultEnvelope(t *testing.T) {
	stub := &contractStubWorker{
		result: types.Result{
			TaskID:   "task-1",
			Duration: time.Millisecond,
			Backend:  types.BackendSandbox,
			ArtifactRefs: map[string]types.ArtifactRef{
				"result.txt": {Name: "result.txt", Backend: "file", Ref: "file:/tmp/result.txt"},
			},
		},
	}
	worker := NewWorkerProcessContractWorker(stub)

	_, err := worker.Execute(context.Background(), validWorkerProcessExecutionSpec())

	if err == nil || !strings.Contains(err.Error(), "log ref") {
		t.Fatalf("expected missing log ref contract error, got %v", err)
	}
	if stub.calls != 1 {
		t.Fatalf("valid task envelope should reach worker once, calls=%d", stub.calls)
	}
}

func TestWorkerProcessContractWorkerPassesCompleteEnvelopeThroughPool(t *testing.T) {
	stub := &contractStubWorker{
		result: types.Result{
			TaskID:   "task-1",
			Duration: time.Millisecond,
			Backend:  types.BackendSandbox,
			ArtifactRefs: map[string]types.ArtifactRef{
				"result.txt":                 {Name: "result.txt", Backend: "file", Ref: "file:/tmp/result.txt"},
				WorkerProcessLogArtifactName: {Name: WorkerProcessLogArtifactName, Backend: "file", Ref: "file:/tmp/worker.log"},
			},
		},
	}
	pool := NewPool([]orchestrator.Worker{NewWorkerProcessContractWorker(stub)}, PoolConfig{Size: 1})

	res, err := pool.Dispatch(context.Background(), validWorkerProcessExecutionSpec())

	if err != nil {
		t.Fatalf("Dispatch returned error: %v", err)
	}
	if res.ArtifactRefs[WorkerProcessLogArtifactName].Ref == "" {
		t.Fatalf("expected worker log ref to survive dispatch, got %#v", res.ArtifactRefs)
	}
	if stub.calls != 1 {
		t.Fatalf("expected one underlying worker call, got %d", stub.calls)
	}
}

func validWorkerProcessExecutionSpec() types.ExecutionSpec {
	return types.ExecutionSpec{
		TaskID:               "task-1",
		NodeID:               "node-1",
		InputSessionID:       "session-1",
		InputCheckpointID:    "ckpt-1",
		WorkspaceSnapshotRef: "ws-1",
		Backend:              types.BackendSandbox,
	}
}
