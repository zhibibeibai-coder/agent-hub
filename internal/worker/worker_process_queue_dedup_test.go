package worker

import (
	"context"
	"path/filepath"
	"testing"
)

func TestFileWorkerProcessQueueIgnoresDuplicateActiveTask(t *testing.T) {
	queue := NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json"))
	spec := validWorkerProcessExecutionSpec()
	if err := queue.Enqueue(context.Background(), spec); err != nil {
		t.Fatal(err)
	}

	if err := queue.Enqueue(context.Background(), spec); err != nil {
		t.Fatalf("duplicate active task should be idempotent: %v", err)
	}
	records := mustWorkerProcessRecords(t, queue)
	if len(records) != 1 || records[0].State != WorkerProcessTaskPending {
		t.Fatalf("duplicate active task must not append a second record, got %#v", records)
	}
}

func TestFileWorkerProcessQueueIgnoresDuplicateClaimedTask(t *testing.T) {
	queue := NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json"))
	spec := validWorkerProcessExecutionSpec()
	if err := queue.Enqueue(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := queue.Claim(context.Background(), "worker-a"); err != nil || !ok {
		t.Fatalf("claim active task: ok=%v err=%v", ok, err)
	}

	if err := queue.Enqueue(context.Background(), spec); err != nil {
		t.Fatalf("duplicate claimed task should be idempotent: %v", err)
	}
	records := mustWorkerProcessRecords(t, queue)
	if len(records) != 1 ||
		records[0].State != WorkerProcessTaskClaimed ||
		records[0].WorkerName != "worker-a" {
		t.Fatalf("duplicate claimed task must not append a second record, got %#v", records)
	}
}

func TestFileWorkerProcessQueueAllowsRetryAfterFailedTask(t *testing.T) {
	queue := NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json"))
	spec := validWorkerProcessExecutionSpec()
	if err := queue.Enqueue(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	worker := &contractStubWorker{result: completeWorkerProcessResult(), err: errWorkerProcessBoom{}}
	if ran, err := RunOneWorkerProcessTask(context.Background(), queue, worker); !ran || err == nil {
		t.Fatalf("expected first run to fail: ran=%v err=%v", ran, err)
	}

	if err := queue.Enqueue(context.Background(), spec); err != nil {
		t.Fatalf("failed task should remain retryable: %v", err)
	}
	records := mustWorkerProcessRecords(t, queue)
	if len(records) != 2 ||
		records[0].State != WorkerProcessTaskFailed ||
		records[1].State != WorkerProcessTaskPending {
		t.Fatalf("expected failed audit record plus pending retry, got %#v", records)
	}
}

func TestFileWorkerProcessQueueCompletesRetryWithoutOverwritingFailedHistory(t *testing.T) {
	queue := NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json"))
	spec := validWorkerProcessExecutionSpec()
	if err := queue.Enqueue(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	failing := &contractStubWorker{result: completeWorkerProcessResult(), err: errWorkerProcessBoom{}}
	if ran, err := RunOneWorkerProcessTask(context.Background(), queue, failing); !ran || err == nil {
		t.Fatalf("expected first run to fail: ran=%v err=%v", ran, err)
	}
	if err := queue.Enqueue(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	claimed, ok, err := queue.Claim(context.Background(), "worker-retry")
	if err != nil || !ok {
		t.Fatalf("claim retry: ok=%v err=%v", ok, err)
	}

	if err := queue.CompleteClaim(context.Background(), claimed.ID, claimed.ClaimAttempt, completeWorkerProcessResult(), nil); err != nil {
		t.Fatalf("complete retry: %v", err)
	}
	records := mustWorkerProcessRecords(t, queue)
	if len(records) != 2 ||
		records[0].State != WorkerProcessTaskFailed ||
		records[1].State != WorkerProcessTaskSucceeded ||
		records[1].WorkerName != "worker-retry" {
		t.Fatalf("retry completion must preserve failed history and complete retry, got %#v", records)
	}
}

type errWorkerProcessBoom struct{}

func (errWorkerProcessBoom) Error() string { return "worker process boom" }
