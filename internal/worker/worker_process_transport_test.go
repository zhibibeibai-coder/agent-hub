package worker

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestFileWorkerProcessQueueRejectsInvalidTaskBeforeEnqueue(t *testing.T) {
	queue := NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json"))

	err := queue.Enqueue(context.Background(), types.ExecutionSpec{
		TaskID:  "task-1",
		NodeID:  "node-1",
		Backend: types.BackendSandbox,
	})

	if err == nil || !strings.Contains(err.Error(), "session_id") {
		t.Fatalf("expected missing session contract error, got %v", err)
	}
	records, loadErr := queue.Records(context.Background())
	if loadErr != nil {
		t.Fatal(loadErr)
	}
	if len(records) != 0 {
		t.Fatalf("invalid task must not be enqueued, got %#v", records)
	}
}

func TestRunOneWorkerProcessTaskWritesClaimAndResult(t *testing.T) {
	queue := NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json")).WithClock(fixedWorkerProcessClock())
	if err := queue.Enqueue(context.Background(), validWorkerProcessExecutionSpec()); err != nil {
		t.Fatal(err)
	}
	worker := &contractStubWorker{result: completeWorkerProcessResult()}

	ran, err := RunOneWorkerProcessTask(context.Background(), queue, worker)

	if err != nil {
		t.Fatalf("RunOneWorkerProcessTask returned error: %v", err)
	}
	if !ran {
		t.Fatal("expected one task to run")
	}
	records := mustWorkerProcessRecords(t, queue)
	if len(records) != 1 {
		t.Fatalf("expected one task record, got %#v", records)
	}
	got := records[0]
	if got.State != WorkerProcessTaskSucceeded || got.WorkerName != "contract-stub" {
		t.Fatalf("expected succeeded claimed task, got %#v", got)
	}
	if got.ClaimedAt == nil || got.FinishedAt == nil {
		t.Fatalf("expected claim and finish timestamps, got %#v", got)
	}
	if got.ResultEnvelope.Status != "succeeded" ||
		got.ResultEnvelope.LogRef.Ref != "file:/tmp/worker.log" ||
		got.Result.ArtifactRefs["result.txt"].Ref == "" {
		t.Fatalf("expected result envelope refs, got %#v", got)
	}
}

func TestRunOneWorkerProcessTaskFailsClosedForInvalidResult(t *testing.T) {
	queue := NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json"))
	if err := queue.Enqueue(context.Background(), validWorkerProcessExecutionSpec()); err != nil {
		t.Fatal(err)
	}
	worker := &contractStubWorker{result: types.Result{
		TaskID:   "task-1",
		Duration: time.Millisecond,
		Backend:  types.BackendSandbox,
		ArtifactRefs: map[string]types.ArtifactRef{
			"result.txt": {Name: "result.txt", Backend: "file", Ref: "file:/tmp/result.txt"},
		},
	}}

	ran, err := RunOneWorkerProcessTask(context.Background(), queue, worker)

	if !ran {
		t.Fatal("expected one task to run")
	}
	if err == nil || !strings.Contains(err.Error(), "log ref") {
		t.Fatalf("expected missing log ref error, got %v", err)
	}
	records := mustWorkerProcessRecords(t, queue)
	if records[0].State != WorkerProcessTaskFailed ||
		!strings.Contains(records[0].Error, "log ref") {
		t.Fatalf("expected failed task with contract error, got %#v", records[0])
	}
}

func TestRunOneWorkerProcessTaskPersistsRunErrorAsFailedRecord(t *testing.T) {
	queue := NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json"))
	if err := queue.Enqueue(context.Background(), validWorkerProcessExecutionSpec()); err != nil {
		t.Fatal(err)
	}
	worker := &contractStubWorker{
		result: completeWorkerProcessResult(),
		err:    errors.New("sandbox command exited 42"),
	}

	ran, err := RunOneWorkerProcessTask(context.Background(), queue, worker)

	if !ran {
		t.Fatal("expected one task to run")
	}
	if err == nil || !strings.Contains(err.Error(), "sandbox command exited 42") {
		t.Fatalf("expected worker run error, got %v", err)
	}
	records := mustWorkerProcessRecords(t, queue)
	got := records[0]
	if got.State != WorkerProcessTaskFailed ||
		!strings.Contains(got.Error, "sandbox command exited 42") ||
		got.FinishedAt == nil {
		t.Fatalf("expected failed durable record with run error, got %#v", got)
	}
	if got.ResultEnvelope.Status != "failed" || got.ResultEnvelope.LogRef.Ref == "" {
		t.Fatalf("expected failed result envelope with log ref to remain auditable, got %#v", got.ResultEnvelope)
	}
}

func TestRunOneWorkerProcessTaskPersistsCanceledRun(t *testing.T) {
	queue := NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json"))
	if err := queue.Enqueue(context.Background(), validWorkerProcessExecutionSpec()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	worker := &cancelingContractWorker{
		result: completeWorkerProcessResult(),
		cancel: cancel,
	}

	ran, err := RunOneWorkerProcessTask(ctx, queue, worker)

	if !ran {
		t.Fatal("expected one task to run")
	}
	if err == nil || !strings.Contains(err.Error(), context.Canceled.Error()) {
		t.Fatalf("expected context cancellation error, got %v", err)
	}
	records := mustWorkerProcessRecords(t, queue)
	got := records[0]
	if got.State != WorkerProcessTaskFailed ||
		got.FinishedAt == nil ||
		got.ResultEnvelope.Status != "failed" ||
		!strings.Contains(got.Error, context.Canceled.Error()) {
		t.Fatalf("expected canceled run to persist as failed record, got %#v", got)
	}
}

func TestFileWorkerProcessQueueReclaimsExpiredClaimAndRejectsStaleCompletion(t *testing.T) {
	now := time.Date(2026, 6, 11, 1, 20, 0, 0, time.UTC)
	queue := NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json")).
		WithClaimTimeout(time.Minute).
		WithClock(func() time.Time { return now })
	if err := queue.Enqueue(context.Background(), validWorkerProcessExecutionSpec()); err != nil {
		t.Fatal(err)
	}
	first, ok, err := queue.Claim(context.Background(), "worker-a")
	if err != nil || !ok {
		t.Fatalf("first claim failed: ok=%v err=%v", ok, err)
	}
	if first.ClaimAttempt != 1 || first.WorkerName != "worker-a" {
		t.Fatalf("expected first claim attempt by worker-a, got %#v", first)
	}
	now = now.Add(2 * time.Minute)
	reclaimed, err := queue.ReclaimExpiredClaims(context.Background())
	if err != nil {
		t.Fatalf("reclaim returned error: %v", err)
	}
	if reclaimed != 1 {
		t.Fatalf("expected one reclaimed claim, got %d", reclaimed)
	}
	second, ok, err := queue.Claim(context.Background(), "worker-b")
	if err != nil || !ok {
		t.Fatalf("second claim failed: ok=%v err=%v", ok, err)
	}
	if second.ClaimAttempt != 2 || second.WorkerName != "worker-b" {
		t.Fatalf("expected second claim attempt by worker-b, got %#v", second)
	}
	if err := queue.CompleteClaim(context.Background(), first.ID, first.ClaimAttempt, completeWorkerProcessResult(), nil); err == nil ||
		!strings.Contains(err.Error(), "stale worker process claim") {
		t.Fatalf("expected stale completion to be rejected, got %v", err)
	}
	if err := queue.CompleteClaim(context.Background(), second.ID, second.ClaimAttempt, completeWorkerProcessResult(), nil); err != nil {
		t.Fatalf("second completion returned error: %v", err)
	}
	records := mustWorkerProcessRecords(t, queue)
	if records[0].State != WorkerProcessTaskSucceeded ||
		records[0].WorkerName != "worker-b" ||
		records[0].ClaimAttempt != 2 {
		t.Fatalf("expected worker-b attempt to win, got %#v", records[0])
	}
}

func TestRunOneWorkerProcessTaskReturnsFalseWhenQueueEmpty(t *testing.T) {
	queue := NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json"))

	ran, err := RunOneWorkerProcessTask(context.Background(), queue, &contractStubWorker{})

	if err != nil {
		t.Fatalf("empty queue should not error: %v", err)
	}
	if ran {
		t.Fatal("empty queue should not run a task")
	}
}

type cancelingContractWorker struct {
	result types.Result
	cancel context.CancelFunc
}

func (w *cancelingContractWorker) Name() string { return "canceling-contract-stub" }

func (w *cancelingContractWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == types.BackendSandbox
}

func (w *cancelingContractWorker) Execute(context.Context, types.ExecutionSpec) (types.Result, error) {
	w.cancel()
	return w.result, context.Canceled
}

func completeWorkerProcessResult() types.Result {
	return types.Result{
		TaskID:   "task-1",
		Duration: time.Millisecond,
		Backend:  types.BackendSandbox,
		ArtifactRefs: map[string]types.ArtifactRef{
			"result.txt":                 {Name: "result.txt", Backend: "file", Ref: "file:/tmp/result.txt"},
			WorkerProcessLogArtifactName: {Name: WorkerProcessLogArtifactName, Backend: "file", Ref: "file:/tmp/worker.log"},
		},
	}
}

func fixedWorkerProcessClock() func() time.Time {
	now := time.Date(2026, 6, 10, 23, 0, 0, 0, time.UTC)
	return func() time.Time { return now }
}

func mustWorkerProcessRecords(t *testing.T, queue *FileWorkerProcessQueue) []WorkerProcessTaskRecord {
	t.Helper()
	records, err := queue.Records(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return records
}
