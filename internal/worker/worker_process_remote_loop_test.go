package worker

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestRemoteWorkerProcessLoopClaimsExecutesAndCompletes(t *testing.T) {
	queue := NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json"))
	spec := validWorkerProcessExecutionSpec()
	spec.ArtifactDir = filepath.Join(t.TempDir(), "artifacts")
	if err := queue.Enqueue(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	loop := RemoteWorkerProcessLoop{
		Worker:   NewLocalWorkerProcessWorker("remote-loop-worker", types.BackendSandbox),
		Exchange: NewFileWorkerProcessExchange(queue),
	}

	ran, err := loop.RunOnce(context.Background())

	if err != nil {
		t.Fatalf("RunOnce returned error: %v", err)
	}
	if !ran {
		t.Fatal("expected remote loop to run one task")
	}
	records := mustWorkerProcessRecords(t, queue)
	if records[0].State != WorkerProcessTaskSucceeded ||
		records[0].WorkerName != "remote-loop-worker" ||
		records[0].ResultEnvelope.LogRef.Ref == "" {
		t.Fatalf("expected completed remote-loop task, got %#v", records[0])
	}
}

func TestRemoteWorkerProcessLoopWritesReadyHeartbeat(t *testing.T) {
	dir := t.TempDir()
	queue := NewFileWorkerProcessQueue(filepath.Join(dir, "tasks.json"))
	spec := validWorkerProcessExecutionSpec()
	spec.ArtifactDir = filepath.Join(dir, "artifacts")
	if err := queue.Enqueue(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	loop := RemoteWorkerProcessLoop{
		Worker:    NewLocalWorkerProcessWorker("heartbeat-remote-loop", types.BackendSandbox),
		Exchange:  NewFileWorkerProcessExchange(queue),
		Heartbeat: NewRegistryWorkerProcessHeartbeatSink(filepath.Join(dir, "registry.json")),
	}

	ran, err := loop.RunOnce(context.Background())

	if err != nil || !ran {
		t.Fatalf("RunOnce failed: ran=%v err=%v", ran, err)
	}
	doc := readRegistryDoc(t, filepath.Join(dir, "registry.json"))
	if len(doc.Workers) != 1 ||
		doc.Workers[0].Name != "heartbeat-remote-loop" ||
		doc.Workers[0].ContractVersion != WorkerProcessContractV1 ||
		doc.Workers[0].Health != "healthy" ||
		doc.Workers[0].Readiness != "ready" {
		t.Fatalf("expected healthy ready heartbeat, got %#v", doc.Workers)
	}
}

func TestRemoteWorkerProcessLoopRunsThroughHTTPExchange(t *testing.T) {
	queue := NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json"))
	spec := validWorkerProcessExecutionSpec()
	spec.ArtifactDir = filepath.Join(t.TempDir(), "artifacts")
	if err := queue.Enqueue(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(NewWorkerProcessExchangeHandler(NewFileWorkerProcessExchange(queue)))
	defer server.Close()
	loop := RemoteWorkerProcessLoop{
		Worker:   NewLocalWorkerProcessWorker("http-remote-loop-worker", types.BackendSandbox),
		Exchange: NewHTTPWorkerProcessExchangeClient(server.URL, server.Client()),
	}

	ran, err := loop.RunOnce(context.Background())

	if err != nil {
		t.Fatalf("RunOnce returned error: %v", err)
	}
	if !ran {
		t.Fatal("expected remote HTTP loop to run one task")
	}
	records := mustWorkerProcessRecords(t, queue)
	if records[0].State != WorkerProcessTaskSucceeded ||
		records[0].WorkerName != "http-remote-loop-worker" {
		t.Fatalf("expected completed HTTP remote-loop task, got %#v", records[0])
	}
}

func TestRemoteWorkerProcessLoopReturnsFalseWhenExchangeEmpty(t *testing.T) {
	queue := NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json"))
	loop := RemoteWorkerProcessLoop{
		Worker:   &contractStubWorker{result: completeWorkerProcessResult()},
		Exchange: NewFileWorkerProcessExchange(queue),
	}

	ran, err := loop.RunOnce(context.Background())

	if err != nil {
		t.Fatalf("empty exchange should not error: %v", err)
	}
	if ran {
		t.Fatal("empty exchange should not run")
	}
}

func TestRemoteWorkerProcessLoopRejectsBadClaimAndCompletesFailure(t *testing.T) {
	exchange := &badClaimExchange{
		claim: WorkerProcessClaimResponse{
			OK:           true,
			ClaimAttempt: 1,
			Record: WorkerProcessTaskRecord{
				ID:           "task-1",
				ClaimAttempt: 1,
				Spec:         validWorkerProcessExecutionSpec(),
			},
			Envelope: WorkerProcessTaskEnvelope{TaskID: "task-1"},
		},
	}
	loop := RemoteWorkerProcessLoop{
		Worker:   &contractStubWorker{result: completeWorkerProcessResult()},
		Exchange: exchange,
	}

	ran, err := loop.RunOnce(context.Background())

	if !ran {
		t.Fatal("bad claimed task still counts as handled")
	}
	if err == nil || !strings.Contains(err.Error(), "node_id") {
		t.Fatalf("expected bad claim validation error, got %v", err)
	}
	if exchange.completed.TaskID != "task-1" ||
		!strings.Contains(exchange.completed.Error, "node_id") {
		t.Fatalf("expected failed completion for bad claim, got %#v", exchange.completed)
	}
}

func TestRemoteWorkerProcessLoopCompletesRunErrorAsFailedRecord(t *testing.T) {
	queue := NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json"))
	if err := queue.Enqueue(context.Background(), validWorkerProcessExecutionSpec()); err != nil {
		t.Fatal(err)
	}
	loop := RemoteWorkerProcessLoop{
		Worker: &contractStubWorker{
			result: completeWorkerProcessResult(),
			err:    errRemoteLoopBoom{},
		},
		Exchange: NewFileWorkerProcessExchange(queue),
	}

	ran, err := loop.RunOnce(context.Background())

	if !ran {
		t.Fatal("expected loop to run one task")
	}
	if err == nil || !strings.Contains(err.Error(), "remote loop boom") {
		t.Fatalf("expected worker run error, got %v", err)
	}
	records := mustWorkerProcessRecords(t, queue)
	if records[0].State != WorkerProcessTaskFailed ||
		!strings.Contains(records[0].Error, "remote loop boom") {
		t.Fatalf("expected failed remote-loop record, got %#v", records[0])
	}
}

func TestRemoteWorkerProcessLoopWritesUnhealthyHeartbeatOnRunError(t *testing.T) {
	dir := t.TempDir()
	queue := NewFileWorkerProcessQueue(filepath.Join(dir, "tasks.json"))
	if err := queue.Enqueue(context.Background(), validWorkerProcessExecutionSpec()); err != nil {
		t.Fatal(err)
	}
	registryPath := filepath.Join(dir, "registry.json")
	loop := RemoteWorkerProcessLoop{
		Worker: &contractStubWorker{
			result: completeWorkerProcessResult(),
			err:    errRemoteLoopBoom{},
		},
		Exchange:  NewFileWorkerProcessExchange(queue),
		Heartbeat: NewRegistryWorkerProcessHeartbeatSink(registryPath),
	}

	ran, err := loop.RunOnce(context.Background())

	if !ran || err == nil {
		t.Fatalf("expected failed remote loop run, ran=%v err=%v", ran, err)
	}
	doc := readRegistryDoc(t, registryPath)
	if len(doc.Workers) != 1 ||
		doc.Workers[0].Health != "unhealthy" ||
		doc.Workers[0].Readiness != "ready" {
		t.Fatalf("expected unhealthy heartbeat after run error, got %#v", doc.Workers)
	}
}

type badClaimExchange struct {
	claim     WorkerProcessClaimResponse
	completed WorkerProcessCompleteRequest
}

func (e *badClaimExchange) Claim(context.Context, WorkerProcessClaimRequest) (WorkerProcessClaimResponse, error) {
	return e.claim, nil
}

func (e *badClaimExchange) Complete(_ context.Context, req WorkerProcessCompleteRequest) error {
	e.completed = req
	return nil
}

type errRemoteLoopBoom struct{}

func (errRemoteLoopBoom) Error() string { return "remote loop boom" }

func TestRemoteWorkerProcessLoopUsesWithoutCancelForComplete(t *testing.T) {
	queue := NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json"))
	if err := queue.Enqueue(context.Background(), validWorkerProcessExecutionSpec()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	loop := RemoteWorkerProcessLoop{
		Worker: &cancelingContractWorker{
			result: completeWorkerProcessResult(),
			cancel: cancel,
		},
		Exchange: NewFileWorkerProcessExchange(queue),
	}

	ran, err := loop.RunOnce(ctx)

	if !ran || err == nil || !strings.Contains(err.Error(), context.Canceled.Error()) {
		t.Fatalf("expected canceled run after claim, ran=%v err=%v", ran, err)
	}
	records := mustWorkerProcessRecords(t, queue)
	if records[0].State != WorkerProcessTaskFailed ||
		records[0].FinishedAt == nil ||
		records[0].FinishedAt.Before(time.Now().Add(-time.Hour)) {
		t.Fatalf("expected canceled run to still complete remotely, got %#v", records[0])
	}
}
