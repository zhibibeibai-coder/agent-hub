package worker

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestRemoteWorkerProcessLoopDrainSkipsClaimAndWritesDrainingHeartbeat(t *testing.T) {
	dir := t.TempDir()
	queue := NewFileWorkerProcessQueue(filepath.Join(dir, "tasks.json"))
	if err := queue.Enqueue(context.Background(), validWorkerProcessExecutionSpec()); err != nil {
		t.Fatal(err)
	}
	registryPath := filepath.Join(dir, "registry.json")
	loop := RemoteWorkerProcessLoop{
		Worker:    NewLocalWorkerProcessWorker("draining-remote-loop", types.BackendSandbox),
		Exchange:  NewFileWorkerProcessExchange(queue),
		Heartbeat: NewRegistryWorkerProcessHeartbeatSink(registryPath),
		Drain:     func() bool { return true },
	}

	ran, err := loop.RunOnce(context.Background())

	if err != nil {
		t.Fatalf("RunOnce returned error: %v", err)
	}
	if ran {
		t.Fatal("draining remote loop must not claim work")
	}
	records := mustWorkerProcessRecords(t, queue)
	if records[0].State != WorkerProcessTaskPending {
		t.Fatalf("draining loop must leave task pending, got %#v", records[0])
	}
	doc := readRegistryDoc(t, registryPath)
	if len(doc.Workers) != 1 ||
		doc.Workers[0].Health != "healthy" ||
		doc.Workers[0].Readiness != "draining" {
		t.Fatalf("expected draining heartbeat, got %#v", doc.Workers)
	}
}

func TestRemoteWorkerProcessLoopRunPollsUntilDrain(t *testing.T) {
	dir := t.TempDir()
	queue := NewFileWorkerProcessQueue(filepath.Join(dir, "tasks.json"))
	if err := queue.Enqueue(context.Background(), validWorkerProcessExecutionSpec()); err != nil {
		t.Fatal(err)
	}
	registryPath := filepath.Join(dir, "registry.json")
	drain := false
	loop := RemoteWorkerProcessLoop{
		Worker:    NewLocalWorkerProcessWorker("supervised-remote-loop", types.BackendSandbox),
		Exchange:  NewFileWorkerProcessExchange(queue),
		Heartbeat: NewRegistryWorkerProcessHeartbeatSink(registryPath),
		Drain: func() bool {
			records := mustWorkerProcessRecords(t, queue)
			if records[0].State == WorkerProcessTaskSucceeded {
				drain = true
			}
			return drain
		},
	}

	err := loop.Run(context.Background(), time.Millisecond)

	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	records := mustWorkerProcessRecords(t, queue)
	if records[0].State != WorkerProcessTaskSucceeded {
		t.Fatalf("expected supervised loop to complete task before drain, got %#v", records[0])
	}
	doc := readRegistryDoc(t, registryPath)
	if len(doc.Workers) != 1 || doc.Workers[0].Readiness != "draining" {
		t.Fatalf("expected final draining heartbeat, got %#v", doc.Workers)
	}
}

func TestRemoteWorkerProcessLoopRunRetiresOnContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	registryPath := filepath.Join(t.TempDir(), "registry.json")
	loop := RemoteWorkerProcessLoop{
		Worker:    &contractStubWorker{result: completeWorkerProcessResult()},
		Exchange:  NewFileWorkerProcessExchange(NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json"))),
		Heartbeat: NewRegistryWorkerProcessHeartbeatSink(registryPath),
	}

	err := loop.Run(ctx, time.Millisecond)

	if err == nil {
		t.Fatal("expected canceled context error")
	}
	doc := readRegistryDoc(t, registryPath)
	if len(doc.Workers) != 1 || doc.Workers[0].Readiness != "retired" {
		t.Fatalf("expected retired heartbeat on context cancel, got %#v", doc.Workers)
	}
}

func TestRemoteWorkerProcessLoopRunFailsFastWithoutExchange(t *testing.T) {
	loop := RemoteWorkerProcessLoop{
		Worker: &contractStubWorker{result: completeWorkerProcessResult()},
	}

	err := loop.Run(context.Background(), time.Millisecond)

	if err == nil {
		t.Fatal("expected missing exchange error")
	}
}
