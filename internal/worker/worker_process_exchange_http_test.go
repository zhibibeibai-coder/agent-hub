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

func TestHTTPWorkerProcessExchangeClaimsAndCompletesTask(t *testing.T) {
	queue := NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json"))
	if err := queue.Enqueue(context.Background(), validWorkerProcessExecutionSpec()); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(NewWorkerProcessExchangeHandler(NewFileWorkerProcessExchange(queue)))
	defer server.Close()
	client := NewHTTPWorkerProcessExchangeClient(server.URL, server.Client())

	claim, err := client.Claim(context.Background(), WorkerProcessClaimRequest{WorkerName: "remote-worker-1"})
	if err != nil {
		t.Fatalf("claim returned error: %v", err)
	}
	if !claim.OK || claim.Envelope.TaskID != "task-1" || claim.ClaimAttempt != 1 {
		t.Fatalf("expected claimed task envelope, got %#v", claim)
	}
	err = client.Complete(context.Background(), WorkerProcessCompleteRequest{
		TaskID:       claim.Record.ID,
		ClaimAttempt: claim.ClaimAttempt,
		Result:       completeWorkerProcessResult(),
	})
	if err != nil {
		t.Fatalf("complete returned error: %v", err)
	}
	records := mustWorkerProcessRecords(t, queue)
	if records[0].State != WorkerProcessTaskSucceeded ||
		records[0].WorkerName != "remote-worker-1" {
		t.Fatalf("expected remote worker success, got %#v", records[0])
	}
}

func TestHTTPWorkerProcessExchangeRejectsStaleCompletion(t *testing.T) {
	queue := NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json"))
	if err := queue.Enqueue(context.Background(), validWorkerProcessExecutionSpec()); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(NewWorkerProcessExchangeHandler(NewFileWorkerProcessExchange(queue)))
	defer server.Close()
	client := NewHTTPWorkerProcessExchangeClient(server.URL, server.Client())

	claim, err := client.Claim(context.Background(), WorkerProcessClaimRequest{WorkerName: "remote-worker-1"})
	if err != nil {
		t.Fatal(err)
	}
	err = client.Complete(context.Background(), WorkerProcessCompleteRequest{
		TaskID:       claim.Record.ID,
		ClaimAttempt: claim.ClaimAttempt + 1,
		Result:       completeWorkerProcessResult(),
	})
	if err == nil || !strings.Contains(err.Error(), "stale worker process claim") {
		t.Fatalf("expected stale claim rejection, got %v", err)
	}
	records := mustWorkerProcessRecords(t, queue)
	if records[0].State != WorkerProcessTaskClaimed || records[0].ClaimAttempt != 1 {
		t.Fatalf("stale completion must not finish claim, got %#v", records[0])
	}
}

func TestHTTPWorkerProcessExchangeFailsClosedForInvalidResult(t *testing.T) {
	queue := NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json"))
	if err := queue.Enqueue(context.Background(), validWorkerProcessExecutionSpec()); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(NewWorkerProcessExchangeHandler(NewFileWorkerProcessExchange(queue)))
	defer server.Close()
	client := NewHTTPWorkerProcessExchangeClient(server.URL, server.Client())

	claim, err := client.Claim(context.Background(), WorkerProcessClaimRequest{WorkerName: "remote-worker-1"})
	if err != nil {
		t.Fatal(err)
	}
	err = client.Complete(context.Background(), WorkerProcessCompleteRequest{
		TaskID:       claim.Record.ID,
		ClaimAttempt: claim.ClaimAttempt,
		Result: types.Result{
			TaskID:   "task-1",
			Duration: time.Millisecond,
			Backend:  types.BackendSandbox,
			ArtifactRefs: map[string]types.ArtifactRef{
				"result.txt": {Name: "result.txt", Backend: "file", Ref: "file:/tmp/result.txt"},
			},
		},
	})
	if err == nil || !strings.Contains(err.Error(), "log ref") {
		t.Fatalf("expected invalid result rejection, got %v", err)
	}
	records := mustWorkerProcessRecords(t, queue)
	if records[0].State != WorkerProcessTaskFailed ||
		!strings.Contains(records[0].Error, "log ref") {
		t.Fatalf("invalid remote result must be auditable failure, got %#v", records[0])
	}
}

func TestAuthenticatedHTTPWorkerProcessExchangeRequiresBearerToken(t *testing.T) {
	queue := NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json"))
	if err := queue.Enqueue(context.Background(), validWorkerProcessExecutionSpec()); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(NewAuthenticatedWorkerProcessExchangeHandler(NewFileWorkerProcessExchange(queue), "secret-token"))
	defer server.Close()

	unauthenticated := NewHTTPWorkerProcessExchangeClient(server.URL, server.Client())
	_, err := unauthenticated.Claim(context.Background(), WorkerProcessClaimRequest{WorkerName: "remote-worker-1"})
	if err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("expected unauthorized claim to fail, got %v", err)
	}
	authorized := NewHTTPWorkerProcessExchangeClient(server.URL, server.Client()).WithToken("secret-token")
	claim, err := authorized.Claim(context.Background(), WorkerProcessClaimRequest{WorkerName: "remote-worker-1"})
	if err != nil {
		t.Fatalf("authorized claim returned error: %v", err)
	}
	if !claim.OK || claim.Record.ID != "task-1" {
		t.Fatalf("expected authorized claim, got %#v", claim)
	}
}

func TestAuthenticatedHTTPWorkerProcessExchangeFailsClosedWithoutConfiguredToken(t *testing.T) {
	queue := NewFileWorkerProcessQueue(filepath.Join(t.TempDir(), "tasks.json"))
	if err := queue.Enqueue(context.Background(), validWorkerProcessExecutionSpec()); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(NewAuthenticatedWorkerProcessExchangeHandler(NewFileWorkerProcessExchange(queue), ""))
	defer server.Close()
	client := NewHTTPWorkerProcessExchangeClient(server.URL, server.Client())

	_, err := client.Claim(context.Background(), WorkerProcessClaimRequest{WorkerName: "remote-worker-1"})

	if err == nil || !strings.Contains(err.Error(), "401") ||
		!strings.Contains(err.Error(), "token is required") {
		t.Fatalf("expected missing token config to fail closed, got %v", err)
	}
}
