package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func TestRunWorkerProcessDaemonCLILoopRecoversAfterQueueRepair(t *testing.T) {
	dir := t.TempDir()
	queuePath := filepath.Join(dir, "queue.json")
	statusPath := filepath.Join(dir, "status.json")
	if err := os.WriteFile(queuePath, []byte("{not-json"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errCh := make(chan error, 1)
	go func() {
		errCh <- runWorkerProcessDaemonCLI(ctx, workerProcessDaemonOptions{
			QueuePath:    queuePath,
			RegistryPath: filepath.Join(dir, "registry.json"),
			StatusPath:   statusPath,
			WorkerName:   "recovering-worker",
			Backend:      string(types.BackendSandbox),
			Poll:         time.Millisecond,
		})
	}()
	waitForCLIWorkerProcessStatus(t, statusPath, func(status worker.WorkerProcessDaemonStatus) bool {
		return status.Health == "unhealthy" && strings.Contains(status.LastError, "parse worker process queue")
	})
	queue := worker.NewFileWorkerProcessQueue(queuePath)
	if err := os.Remove(queuePath); err != nil {
		t.Fatal(err)
	}
	if err := queue.Enqueue(context.Background(), validCLIWorkerProcessSpec(filepath.Join(dir, "artifacts"))); err != nil {
		t.Fatal(err)
	}
	waitForCLIWorkerProcessTasks(t, queue, 1)
	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("daemon loop returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("daemon loop did not exit after cancellation")
	}
}

func waitForCLIWorkerProcessStatus(t *testing.T, path string, ok func(worker.WorkerProcessDaemonStatus) bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		status, readOK := tryReadCLIWorkerProcessStatus(path)
		if readOK && ok(status) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for worker-process status at %s", path)
}

func tryReadCLIWorkerProcessStatus(path string) (worker.WorkerProcessDaemonStatus, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return worker.WorkerProcessDaemonStatus{}, false
	}
	var status worker.WorkerProcessDaemonStatus
	if err := json.Unmarshal(data, &status); err != nil {
		return worker.WorkerProcessDaemonStatus{}, false
	}
	return status, true
}
