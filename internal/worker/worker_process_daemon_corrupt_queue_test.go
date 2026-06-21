package worker

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestWorkerProcessDaemonFailsClosedForMissingWorkerOrQueue(t *testing.T) {
	dir := t.TempDir()
	daemon := WorkerProcessDaemon{
		Worker:     &contractStubWorker{result: completeWorkerProcessResult()},
		StatusPath: filepath.Join(dir, "missing-queue-status.json"),
		Backend:    types.BackendSandbox,
	}

	ran, err := daemon.RunOnce(context.Background())

	if ran {
		t.Fatal("missing queue must not run")
	}
	if err == nil || !strings.Contains(err.Error(), "worker process queue is required") {
		t.Fatalf("expected missing queue error, got %v", err)
	}
	status := readDaemonStatus(t, daemon.StatusPath)
	if status.Health != "unhealthy" || !strings.Contains(status.LastError, "worker process queue is required") {
		t.Fatalf("expected unhealthy missing queue status, got %#v", status)
	}

	daemon = WorkerProcessDaemon{
		Queue:      NewFileWorkerProcessQueue(filepath.Join(dir, "tasks.json")),
		StatusPath: filepath.Join(dir, "missing-worker-status.json"),
		Backend:    types.BackendSandbox,
	}
	ran, err = daemon.RunOnce(context.Background())

	if ran {
		t.Fatal("missing worker must not run")
	}
	if err == nil || !strings.Contains(err.Error(), "worker process worker is required") {
		t.Fatalf("expected missing worker error, got %v", err)
	}
	status = readDaemonStatus(t, daemon.StatusPath)
	if status.Health != "unhealthy" || !strings.Contains(status.LastError, "worker process worker is required") {
		t.Fatalf("expected unhealthy missing worker status, got %#v", status)
	}
}

func TestWorkerProcessDaemonFailsClosedForCorruptQueueJSON(t *testing.T) {
	dir := t.TempDir()
	queuePath := filepath.Join(dir, "tasks.json")
	if err := os.WriteFile(queuePath, []byte("{not-json"), 0o644); err != nil {
		t.Fatal(err)
	}
	queue := NewFileWorkerProcessQueue(queuePath)
	worker := &contractStubWorker{result: completeWorkerProcessResult()}
	daemon := WorkerProcessDaemon{
		Worker:     worker,
		Queue:      queue,
		StatusPath: filepath.Join(dir, "status.json"),
		Backend:    types.BackendSandbox,
	}

	ran, err := daemon.RunOnce(context.Background())

	if ran {
		t.Fatal("corrupt queue must not claim or run a task")
	}
	if err == nil || !strings.Contains(err.Error(), "parse worker process queue") {
		t.Fatalf("expected parse queue error, got %v", err)
	}
	if worker.calls != 0 {
		t.Fatalf("corrupt queue must not reach worker execution, calls=%d", worker.calls)
	}
	status := readDaemonStatus(t, daemon.StatusPath)
	if status.Health != "unhealthy" ||
		status.Readiness != "ready" ||
		status.LastTaskID != "" ||
		!strings.Contains(status.LastError, "parse worker process queue") {
		t.Fatalf("expected unhealthy fail-closed status, got %#v", status)
	}
	data, readErr := os.ReadFile(queuePath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(data) != "{not-json" {
		t.Fatalf("corrupt queue should not be rewritten as success, got %q", string(data))
	}
}

func TestWorkerProcessDaemonFailsClosedForCorruptRegistryJSON(t *testing.T) {
	dir := t.TempDir()
	queue := NewFileWorkerProcessQueue(filepath.Join(dir, "tasks.json"))
	if err := queue.Enqueue(context.Background(), validWorkerProcessExecutionSpec()); err != nil {
		t.Fatal(err)
	}
	registryPath := filepath.Join(dir, "registry.json")
	if err := os.WriteFile(registryPath, []byte("{not-json"), 0o644); err != nil {
		t.Fatal(err)
	}
	worker := &contractStubWorker{result: completeWorkerProcessResult()}
	daemon := WorkerProcessDaemon{
		Worker:       worker,
		Queue:        queue,
		RegistryPath: registryPath,
		StatusPath:   filepath.Join(dir, "status.json"),
		Backend:      types.BackendSandbox,
	}

	ran, err := daemon.RunOnce(context.Background())

	if ran {
		t.Fatal("corrupt registry must stop before claiming a task")
	}
	if err == nil || !strings.Contains(err.Error(), "parse existing worker registry") {
		t.Fatalf("expected parse registry error, got %v", err)
	}
	if worker.calls != 0 {
		t.Fatalf("corrupt registry must not reach worker execution, calls=%d", worker.calls)
	}
	records := mustWorkerProcessRecords(t, queue)
	if records[0].State != WorkerProcessTaskPending {
		t.Fatalf("corrupt registry must leave queued task pending, got %#v", records[0])
	}
	status := readDaemonStatus(t, daemon.StatusPath)
	if status.Health != "unhealthy" ||
		status.Readiness != "ready" ||
		status.LastTaskID != "" ||
		!strings.Contains(status.LastError, "parse existing worker registry") {
		t.Fatalf("expected unhealthy registry fail-closed status, got %#v", status)
	}
}

func TestWorkerProcessDaemonFailsClosedWhenStatusCannotBeWritten(t *testing.T) {
	dir := t.TempDir()
	queue := NewFileWorkerProcessQueue(filepath.Join(dir, "tasks.json"))
	if err := queue.Enqueue(context.Background(), validWorkerProcessExecutionSpec()); err != nil {
		t.Fatal(err)
	}
	statusParent := filepath.Join(dir, "status-parent")
	if err := os.WriteFile(statusParent, []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}
	worker := &contractStubWorker{result: completeWorkerProcessResult()}
	daemon := WorkerProcessDaemon{
		Worker:       worker,
		Queue:        queue,
		RegistryPath: filepath.Join(dir, "registry.json"),
		StatusPath:   filepath.Join(statusParent, "status.json"),
		Backend:      types.BackendSandbox,
	}

	ran, err := daemon.RunOnce(context.Background())

	if ran {
		t.Fatal("unwritable daemon status must stop before claiming a task")
	}
	if err == nil {
		t.Fatal("expected status write error")
	}
	if worker.calls != 0 {
		t.Fatalf("unwritable status must not reach worker execution, calls=%d", worker.calls)
	}
	if _, statErr := os.Stat(daemon.RegistryPath); !os.IsNotExist(statErr) {
		t.Fatalf("unwritable status must not publish ready heartbeat, stat=%v", statErr)
	}
	records := mustWorkerProcessRecords(t, queue)
	if records[0].State != WorkerProcessTaskPending {
		t.Fatalf("unwritable status must leave queued task pending, got %#v", records[0])
	}
}

func TestWorkerProcessDaemonDrainFailsClosedWhenStatusCannotBeWritten(t *testing.T) {
	dir := t.TempDir()
	queue := NewFileWorkerProcessQueue(filepath.Join(dir, "tasks.json"))
	if err := queue.Enqueue(context.Background(), validWorkerProcessExecutionSpec()); err != nil {
		t.Fatal(err)
	}
	drainPath := filepath.Join(dir, "drain")
	if err := os.WriteFile(drainPath, []byte("drain"), 0o644); err != nil {
		t.Fatal(err)
	}
	statusParent := filepath.Join(dir, "status-parent")
	if err := os.WriteFile(statusParent, []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}
	worker := &contractStubWorker{result: completeWorkerProcessResult()}
	daemon := WorkerProcessDaemon{
		Worker:       worker,
		Queue:        queue,
		RegistryPath: filepath.Join(dir, "registry.json"),
		StatusPath:   filepath.Join(statusParent, "status.json"),
		DrainPath:    drainPath,
		Backend:      types.BackendSandbox,
	}

	ran, err := daemon.RunOnce(context.Background())

	if ran {
		t.Fatal("drain with unwritable status must not claim a task")
	}
	if err == nil {
		t.Fatal("expected draining status write error")
	}
	if worker.calls != 0 {
		t.Fatalf("drain with unwritable status must not execute worker, calls=%d", worker.calls)
	}
	if _, statErr := os.Stat(daemon.RegistryPath); !os.IsNotExist(statErr) {
		t.Fatalf("drain with unwritable status must not publish ready heartbeat, stat=%v", statErr)
	}
	records := mustWorkerProcessRecords(t, queue)
	if records[0].State != WorkerProcessTaskPending {
		t.Fatalf("drain with unwritable status must leave task pending, got %#v", records[0])
	}
}
