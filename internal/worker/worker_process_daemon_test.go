package worker

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestWorkerProcessDaemonRunOnceHeartbeatsClaimsAndWritesResult(t *testing.T) {
	dir := t.TempDir()
	queue := NewFileWorkerProcessQueue(filepath.Join(dir, "tasks.json"))
	if err := queue.Enqueue(context.Background(), validWorkerProcessExecutionSpec()); err != nil {
		t.Fatal(err)
	}
	daemon := WorkerProcessDaemon{
		Worker:       &contractStubWorker{result: completeWorkerProcessResult()},
		Queue:        queue,
		RegistryPath: filepath.Join(dir, "registry.json"),
		StatusPath:   filepath.Join(dir, "status.json"),
		Backend:      types.BackendSandbox,
		Clock:        fixedDaemonClock(),
	}

	ran, err := daemon.RunOnce(context.Background())

	if err != nil {
		t.Fatalf("RunOnce returned error: %v", err)
	}
	if !ran {
		t.Fatal("expected daemon to run a queued task")
	}
	registry := readRegistryDoc(t, daemon.RegistryPath)
	if len(registry.Workers) != 1 ||
		registry.Workers[0].ContractVersion != WorkerProcessContractV1 ||
		registry.Workers[0].Health != "healthy" ||
		registry.Workers[0].Readiness != "ready" {
		t.Fatalf("expected ready v1 heartbeat, got %#v", registry.Workers)
	}
	status := readDaemonStatus(t, daemon.StatusPath)
	if status.Readiness != "ready" || status.Health != "healthy" || status.LastTaskID != "task-1" {
		t.Fatalf("expected ready status with last task, got %#v", status)
	}
	if records := mustWorkerProcessRecords(t, queue); records[0].State != WorkerProcessTaskSucceeded {
		t.Fatalf("expected succeeded queue record, got %#v", records[0])
	}
}

func TestWorkerProcessDaemonDrainStopsClaimingAndDoesNotHeartbeatReady(t *testing.T) {
	dir := t.TempDir()
	queue := NewFileWorkerProcessQueue(filepath.Join(dir, "tasks.json"))
	if err := queue.Enqueue(context.Background(), validWorkerProcessExecutionSpec()); err != nil {
		t.Fatal(err)
	}
	drainPath := filepath.Join(dir, "drain")
	if err := os.WriteFile(drainPath, []byte("drain"), 0644); err != nil {
		t.Fatal(err)
	}
	daemon := WorkerProcessDaemon{
		Worker:       &contractStubWorker{result: completeWorkerProcessResult()},
		Queue:        queue,
		RegistryPath: filepath.Join(dir, "registry.json"),
		StatusPath:   filepath.Join(dir, "status.json"),
		DrainPath:    drainPath,
		Backend:      types.BackendSandbox,
	}

	ran, err := daemon.RunOnce(context.Background())

	if err != nil {
		t.Fatalf("RunOnce returned error: %v", err)
	}
	if ran {
		t.Fatal("draining daemon must not claim work")
	}
	if _, err := os.Stat(daemon.RegistryPath); !os.IsNotExist(err) {
		t.Fatalf("draining daemon must not write ready heartbeat, stat=%v", err)
	}
	status := readDaemonStatus(t, daemon.StatusPath)
	if status.Readiness != "draining" || status.Health != "healthy" {
		t.Fatalf("expected draining status, got %#v", status)
	}
	if records := mustWorkerProcessRecords(t, queue); records[0].State != WorkerProcessTaskPending {
		t.Fatalf("drain must leave task pending, got %#v", records[0])
	}
}

func TestWorkerProcessDaemonRecordsFailedResultAndRetire(t *testing.T) {
	dir := t.TempDir()
	queue := NewFileWorkerProcessQueue(filepath.Join(dir, "tasks.json"))
	if err := queue.Enqueue(context.Background(), validWorkerProcessExecutionSpec()); err != nil {
		t.Fatal(err)
	}
	daemon := WorkerProcessDaemon{
		Worker: &contractStubWorker{result: types.Result{
			TaskID:   "task-1",
			Duration: time.Millisecond,
			Backend:  types.BackendSandbox,
			ArtifactRefs: map[string]types.ArtifactRef{
				"result.txt": {Name: "result.txt", Backend: "file", Ref: "file:/tmp/result.txt"},
			},
		}},
		Queue:      queue,
		StatusPath: filepath.Join(dir, "status.json"),
		Backend:    types.BackendSandbox,
	}

	ran, err := daemon.RunOnce(context.Background())

	if !ran {
		t.Fatal("expected daemon to run a queued task")
	}
	if err == nil || !strings.Contains(err.Error(), "log ref") {
		t.Fatalf("expected log ref result contract error, got %v", err)
	}
	status := readDaemonStatus(t, daemon.StatusPath)
	if status.Health != "unhealthy" || !strings.Contains(status.LastError, "log ref") {
		t.Fatalf("expected unhealthy status with error, got %#v", status)
	}
	if err := daemon.Retire(context.Background()); err != nil {
		t.Fatalf("Retire returned error: %v", err)
	}
	status = readDaemonStatus(t, daemon.StatusPath)
	if status.Readiness != "retired" {
		t.Fatalf("expected retired status, got %#v", status)
	}
}

func TestWorkerProcessDaemonPersistsStatusAfterCanceledRun(t *testing.T) {
	dir := t.TempDir()
	queue := NewFileWorkerProcessQueue(filepath.Join(dir, "tasks.json"))
	if err := queue.Enqueue(context.Background(), validWorkerProcessExecutionSpec()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	daemon := WorkerProcessDaemon{
		Worker: &cancelingContractWorker{
			result: completeWorkerProcessResult(),
			cancel: cancel,
		},
		Queue:      queue,
		StatusPath: filepath.Join(dir, "status.json"),
		Backend:    types.BackendSandbox,
	}

	ran, err := daemon.RunOnce(ctx)

	if !ran {
		t.Fatal("expected daemon to run a queued task")
	}
	if err == nil || !strings.Contains(err.Error(), context.Canceled.Error()) {
		t.Fatalf("expected context cancellation error, got %v", err)
	}
	status := readDaemonStatus(t, daemon.StatusPath)
	if status.Health != "unhealthy" ||
		status.Readiness != "ready" ||
		status.LastTaskID != "task-1" ||
		!strings.Contains(status.LastError, context.Canceled.Error()) {
		t.Fatalf("expected unhealthy status after canceled run, got %#v", status)
	}
	records := mustWorkerProcessRecords(t, queue)
	if records[0].State != WorkerProcessTaskFailed {
		t.Fatalf("expected canceled task to persist failed queue record, got %#v", records[0])
	}
}

func TestWorkerProcessDaemonRetirePersistsWithCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	daemon := WorkerProcessDaemon{
		Worker:     &contractStubWorker{result: completeWorkerProcessResult()},
		StatusPath: filepath.Join(t.TempDir(), "status.json"),
		Backend:    types.BackendSandbox,
	}

	if err := daemon.Retire(ctx); err != nil {
		t.Fatalf("Retire should persist status despite canceled caller context: %v", err)
	}
	status := readDaemonStatus(t, daemon.StatusPath)
	if status.Health != "healthy" || status.Readiness != "retired" {
		t.Fatalf("expected retired status with canceled context, got %#v", status)
	}
}

func readDaemonStatus(t *testing.T, path string) WorkerProcessDaemonStatus {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var status WorkerProcessDaemonStatus
	if err := json.Unmarshal(data, &status); err != nil {
		t.Fatal(err)
	}
	return status
}

func fixedDaemonClock() func() time.Time {
	now := time.Date(2026, 6, 10, 23, 30, 0, 0, time.UTC)
	return func() time.Time { return now }
}
