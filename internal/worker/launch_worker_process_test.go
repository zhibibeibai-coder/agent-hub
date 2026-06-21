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

func TestWorkerProcessLauncherQueuesTaskAndWritesReadyRegistration(t *testing.T) {
	dir := t.TempDir()
	requestPath := filepath.Join(dir, "launch-requests.jsonl")
	queuePath := filepath.Join(dir, "worker-process-queue.json")
	registryPath := filepath.Join(dir, "worker-registry.json")
	statusPath := filepath.Join(dir, "worker-process-status.json")
	now := time.Date(2026, 6, 11, 9, 0, 0, 0, time.UTC)
	req := validWorkerProcessLaunchRequest(now)
	if err := NewJSONLWorkerLaunchRequestStore(requestPath).Append(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	launcher := NewWorkerProcessLauncher(queuePath, registryPath, statusPath).WithClock(func() time.Time {
		return now
	})
	launchStatus := NewWorkerLaunchStatusStore(filepath.Join(dir, "launch-status.json")).WithClock(func() time.Time {
		return now
	})
	controller := NewWorkerLaunchController(requestPath, 0, launcher, WithWorkerLaunchStatusStore(launchStatus))

	if err := controller.Refresh(context.Background()); err != nil {
		t.Fatalf("launch refresh: %v", err)
	}

	records, err := NewFileWorkerProcessQueue(queuePath).Records(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].State != WorkerProcessTaskPending || records[0].Spec.WorkspaceSnapshotRef != req.WorkspaceSnapshotRef {
		t.Fatalf("expected one pending worker-process task with snapshot ref, got %#v", records)
	}
	registration := readRegistryDoc(t, registryPath).Workers[0]
	if registration.ContractVersion != WorkerProcessContractV1 ||
		registration.Health != "healthy" ||
		registration.Readiness != "ready" ||
		registration.LaunchRequestID != req.ID ||
		registration.Provisioner != "worker-process" ||
		registration.Type != "worker-process" ||
		registration.Backend != string(req.Backend) {
		t.Fatalf("expected ready worker-process registration, got %#v", registration)
	}
	status := readDaemonStatus(t, statusPath)
	if status.WorkerName != launchWorkerName(req) || status.Health != "healthy" || status.Readiness != "ready" {
		t.Fatalf("expected ready worker-process status, got %#v", status)
	}
	assertLaunchStatus(t, launchStatus, req.ID, "launched", launchWorkerName(req))
}

func TestWorkerProcessLauncherAutoDaemonConsumesQueuedTaskWithoutPoolAdmissionRegistration(t *testing.T) {
	dir := t.TempDir()
	queuePath := filepath.Join(dir, "worker-process-queue.json")
	registryPath := filepath.Join(dir, "worker-registry.json")
	statusPath := filepath.Join(dir, "worker-process-status.json")
	now := time.Date(2026, 6, 11, 9, 30, 0, 0, time.UTC)
	req := validWorkerProcessLaunchRequest(now)
	req.Backend = types.BackendGoroutine
	req.WorkspaceDir = dir
	launcher := NewWorkerProcessLauncher(queuePath, registryPath, statusPath).
		WithClock(func() time.Time { return now }).
		WithAutoDaemon(true, time.Minute)

	if err := launcher.LaunchWorker(context.Background(), req); err != nil {
		t.Fatalf("LaunchWorker returned error: %v", err)
	}

	records, err := NewFileWorkerProcessQueue(queuePath).Records(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 ||
		records[0].State != WorkerProcessTaskSucceeded ||
		records[0].WorkerName != launchWorkerName(req) ||
		records[0].ResultEnvelope.LogRef.Ref == "" ||
		records[0].ResultEnvelope.ArtifactRefs["result.txt"].Ref == "" {
		t.Fatalf("expected auto daemon to complete queued worker-process task, got %#v", records)
	}
	registration := readRegistryDoc(t, registryPath).Workers[0]
	if registration.Type != "worker-process" || registration.Backend != string(req.Backend) {
		t.Fatalf("auto daemon must not overwrite lifecycle registration into pool-admitted type, got %#v", registration)
	}
	status := readDaemonStatus(t, statusPath)
	if status.WorkerName != launchWorkerName(req) ||
		status.Health != "healthy" ||
		status.Readiness != "retired" ||
		status.LastTaskID != req.TaskID {
		t.Fatalf("expected retired status with completed launch task, got %#v", status)
	}
}

func TestWorkerProcessLauncherAutoDaemonFailureRetiresUnhealthyWithLastError(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	queuePath := filepath.Join(dir, "worker-process-queue.json")
	registryPath := filepath.Join(dir, "worker-registry.json")
	statusPath := filepath.Join(dir, "worker-process-status.json")
	now := time.Date(2026, 6, 11, 9, 45, 0, 0, time.UTC)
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
	launcher := NewWorkerProcessLauncher(queuePath, registryPath, statusPath).
		WithClock(func() time.Time { return now }).
		WithAutoDaemon(true, time.Minute)

	err := launcher.LaunchWorker(context.Background(), req)

	if err == nil {
		t.Fatal("expected auto daemon launch to fail when artifact path is blocked")
	}
	records, readErr := NewFileWorkerProcessQueue(queuePath).Records(context.Background())
	if readErr != nil {
		t.Fatal(readErr)
	}
	if len(records) != 1 ||
		records[0].State != WorkerProcessTaskFailed ||
		!strings.Contains(records[0].Error, "worker-process-artifacts") {
		t.Fatalf("expected failed queued task with artifact error, got %#v", records)
	}
	status := readDaemonStatus(t, statusPath)
	if status.WorkerName != launchWorkerName(req) ||
		status.Health != "unhealthy" ||
		status.Readiness != "retired" ||
		status.LastTaskID != req.TaskID ||
		!strings.Contains(status.LastError, "worker-process-artifacts") {
		t.Fatalf("expected unhealthy retired status with launch error, got %#v", status)
	}
	registration := readRegistryDoc(t, registryPath).Workers[0]
	if registration.Type != "worker-process" || registration.Backend != string(req.Backend) {
		t.Fatalf("failed auto daemon must preserve worker-process lifecycle registration, got %#v", registration)
	}
}

func TestWorkerLaunchControllerKeepsFailedAutoDaemonRequestRetryable(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	requestPath := filepath.Join(dir, "launch-requests.jsonl")
	queuePath := filepath.Join(dir, "worker-process-queue.json")
	registryPath := filepath.Join(dir, "worker-registry.json")
	statusPath := filepath.Join(dir, "worker-process-status.json")
	launchStatusPath := filepath.Join(dir, "launch-status.json")
	now := time.Date(2026, 6, 11, 10, 0, 0, 0, time.UTC)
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

	err := controller.Refresh(context.Background())

	if err == nil || !strings.Contains(err.Error(), "worker-process-artifacts") {
		t.Fatalf("expected auto daemon failure to bubble through controller, got %v", err)
	}
	if _, processed := controller.processed[req.ID]; processed {
		t.Fatal("failed auto daemon launch request must remain retryable")
	}
	entries, err := launchStatus.LoadEntries(context.Background())
	if err != nil {
		t.Fatalf("load launch status entries: %v", err)
	}
	entry := entries[req.ID]
	if entry.State != "failed" ||
		entry.Attempts != 1 ||
		entry.WorkerName != launchWorkerName(req) ||
		!strings.Contains(entry.LastError, "worker-process-artifacts") {
		t.Fatalf("expected failed launch status with auto daemon error, got %#v", entry)
	}
	records, err := NewFileWorkerProcessQueue(queuePath).Records(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].State != WorkerProcessTaskFailed {
		t.Fatalf("expected one failed worker-process queue record, got %#v", records)
	}
	status := readDaemonStatus(t, statusPath)
	if status.Health != "unhealthy" || status.Readiness != "retired" || status.LastTaskID != req.TaskID {
		t.Fatalf("expected unhealthy retired daemon status, got %#v", status)
	}
}

func TestWorkerProcessLauncherFailsClosedForIncompleteTaskEnvelope(t *testing.T) {
	dir := t.TempDir()
	req := validWorkerProcessLaunchRequest(time.Now().UTC())
	req.WorkspaceSnapshotRef = ""
	launcher := NewWorkerProcessLauncher(
		filepath.Join(dir, "queue.json"),
		filepath.Join(dir, "registry.json"),
		filepath.Join(dir, "status.json"),
	)

	err := launcher.LaunchWorker(context.Background(), req)

	if err == nil {
		t.Fatal("expected missing workspace snapshot ref to fail closed")
	}
	records, readErr := NewFileWorkerProcessQueue(filepath.Join(dir, "queue.json")).Records(context.Background())
	if readErr != nil {
		t.Fatal(readErr)
	}
	if len(records) != 0 {
		t.Fatalf("failed launch must not enqueue task, got %#v", records)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "registry.json")); !os.IsNotExist(statErr) {
		t.Fatalf("failed launch must not write registry heartbeat, stat=%v", statErr)
	}
}

func validWorkerProcessLaunchRequest(now time.Time) WorkerLaunchRequest {
	return WorkerLaunchRequest{
		ID:                   "req-worker-process",
		Reason:               "execute worker-process task",
		TaskID:               "task-worker-process",
		NodeID:               "node-worker-process",
		Backend:              types.BackendSandbox,
		AgentRole:            "coder",
		ModelOverride:        "local",
		SessionID:            "session-worker-process",
		InputCheckpointID:    "ckpt-worker-process",
		WorkspaceSnapshotRef: "file:/snapshots/session-worker-process",
		WorkspaceDir:         "E:\\repo",
		SandboxTemplate:      "tpl-worker",
		RequireSandbox:       true,
		CreatedAt:            now,
	}
}
