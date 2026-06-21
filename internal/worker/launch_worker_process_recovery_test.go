package worker

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestWorkerLaunchControllerRetriesAutoDaemonAfterFailureRecovery(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	requestPath := filepath.Join(dir, "launch-requests.jsonl")
	queuePath := filepath.Join(dir, "worker-process-queue.json")
	registryPath := filepath.Join(dir, "worker-registry.json")
	statusPath := filepath.Join(dir, "worker-process-status.json")
	launchStatusPath := filepath.Join(dir, "launch-status.json")
	now := time.Date(2026, 6, 11, 10, 30, 0, 0, time.UTC)
	req := validWorkerProcessLaunchRequest(now)
	req.Backend = types.BackendGoroutine
	req.WorkspaceDir = dir
	blockedArtifactDir := filepath.Join(dir, "memory-stores", "worker-process-artifacts", req.ID)
	if err := os.MkdirAll(filepath.Dir(blockedArtifactDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(blockedArtifactDir, []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := NewJSONLWorkerLaunchRequestStore(requestPath).Append(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	launcher := NewWorkerProcessLauncher(queuePath, registryPath, statusPath).
		WithClock(func() time.Time { return now }).
		WithAutoDaemon(true, time.Minute)
	launchStatus := NewWorkerLaunchStatusStore(launchStatusPath).WithClock(func() time.Time {
		return now
	})
	controller := NewWorkerLaunchController(requestPath, 0, launcher, WithWorkerLaunchStatusStore(launchStatus))

	if err := controller.Refresh(context.Background()); err == nil ||
		!strings.Contains(err.Error(), "worker-process-artifacts") {
		t.Fatalf("expected first auto daemon launch to fail, got %v", err)
	}
	if _, processed := controller.processed[req.ID]; processed {
		t.Fatal("failed launch request must not be processed before recovery")
	}
	if err := os.Remove(blockedArtifactDir); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Minute)
	if err := controller.Refresh(context.Background()); err != nil {
		t.Fatalf("expected recovered auto daemon launch to succeed: %v", err)
	}

	if _, processed := controller.processed[req.ID]; !processed {
		t.Fatal("recovered launch request should be marked processed")
	}
	entries, err := launchStatus.LoadEntries(context.Background())
	if err != nil {
		t.Fatalf("load launch status entries: %v", err)
	}
	entry := entries[req.ID]
	if entry.State != "launched" || entry.Attempts != 2 || entry.LastError != "" {
		t.Fatalf("expected recovered launch status to be launched after two attempts, got %#v", entry)
	}
	records, err := NewFileWorkerProcessQueue(queuePath).Records(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 ||
		records[0].State != WorkerProcessTaskFailed ||
		records[1].State != WorkerProcessTaskSucceeded {
		t.Fatalf("expected failed first task and succeeded retry task, got %#v", records)
	}
	status := readDaemonStatus(t, statusPath)
	if status.Health != "healthy" || status.Readiness != "retired" || status.LastTaskID != req.TaskID {
		t.Fatalf("expected healthy retired daemon status after recovery, got %#v", status)
	}
}
