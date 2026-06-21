package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func TestRunWorkerProcessDaemonCLILoopDrainSignalRetiresWithoutClaiming(t *testing.T) {
	dir := t.TempDir()
	queuePath := filepath.Join(dir, "queue.json")
	queue := worker.NewFileWorkerProcessQueue(queuePath)
	if err := queue.Enqueue(context.Background(), validCLIWorkerProcessSpec(filepath.Join(dir, "artifacts"))); err != nil {
		t.Fatal(err)
	}
	drainPath := filepath.Join(dir, "drain")
	if err := os.WriteFile(drainPath, []byte("drain"), 0o644); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errCh := make(chan error, 1)
	statusPath := filepath.Join(dir, "status.json")
	go func() {
		errCh <- runWorkerProcessDaemonCLI(ctx, workerProcessDaemonOptions{
			QueuePath:    queuePath,
			RegistryPath: filepath.Join(dir, "registry.json"),
			StatusPath:   statusPath,
			DrainPath:    drainPath,
			WorkerName:   "cli-worker-drain",
			Backend:      string(types.BackendSandbox),
			Poll:         time.Millisecond,
		})
	}()

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("draining daemon returned error: %v", err)
		}
	case <-time.After(500 * time.Millisecond):
		cancel()
		t.Fatal("draining daemon did not exit")
	}
	status := readCLIWorkerProcessStatus(t, statusPath)
	if status.WorkerName != "cli-worker-drain" || status.Health != "healthy" || status.Readiness != "retired" {
		t.Fatalf("expected retired status after drain, got %#v", status)
	}
	records, err := queue.Records(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].State != worker.WorkerProcessTaskPending {
		t.Fatalf("drain must leave queued work pending, got %#v", records)
	}
}
