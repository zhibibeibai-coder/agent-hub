package main

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func TestRunWorkerProcessDaemonCLIReclaimsExpiredClaim(t *testing.T) {
	dir := t.TempDir()
	queuePath := filepath.Join(dir, "queue.json")
	now := time.Date(2020, 1, 1, 1, 30, 0, 0, time.UTC)
	queue := worker.NewFileWorkerProcessQueue(queuePath).WithClock(func() time.Time { return now })
	if err := queue.Enqueue(context.Background(), validCLIWorkerProcessSpec(filepath.Join(dir, "artifacts"))); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := queue.Claim(context.Background(), "dead-worker"); err != nil || !ok {
		t.Fatalf("expected dead worker claim, ok=%v err=%v", ok, err)
	}

	err := runWorkerProcessDaemonCLI(context.Background(), workerProcessDaemonOptions{
		QueuePath:    queuePath,
		RegistryPath: filepath.Join(dir, "registry.json"),
		StatusPath:   filepath.Join(dir, "status.json"),
		WorkerName:   "healthy-worker",
		Backend:      string(types.BackendSandbox),
		ClaimTimeout: time.Minute,
		Once:         true,
	})

	if err != nil {
		t.Fatalf("runWorkerProcessDaemonCLI returned error: %v", err)
	}
	records, err := worker.NewFileWorkerProcessQueue(queuePath).Records(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 ||
		records[0].State != worker.WorkerProcessTaskSucceeded ||
		records[0].WorkerName != "healthy-worker" ||
		records[0].ClaimAttempt != 2 {
		t.Fatalf("expected reclaimed task to complete on second claim, got %#v", records)
	}
}
