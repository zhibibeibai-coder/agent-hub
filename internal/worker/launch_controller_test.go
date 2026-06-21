package worker

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestWorkerLaunchControllerConsumesRequestsOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "launch-requests.jsonl")
	store := NewJSONLWorkerLaunchRequestStore(path)
	req := WorkerLaunchRequest{
		ID:                "req-1",
		TaskID:            "task-1",
		NodeID:            "code_a",
		Backend:           types.BackendSandbox,
		AgentRole:         "coder",
		SessionID:         "session-1",
		InputCheckpointID: "ckpt-1",
	}
	if err := store.Append(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	launcher := &recordingWorkerLauncher{}
	var events []WorkerLaunchEvent
	controller := NewWorkerLaunchController(path, 0, launcher, WithWorkerLaunchEvents(func(event WorkerLaunchEvent) {
		events = append(events, event)
	}))

	if err := controller.Refresh(context.Background()); err != nil {
		t.Fatalf("Refresh returned error: %v", err)
	}
	if err := controller.Refresh(context.Background()); err != nil {
		t.Fatalf("second Refresh returned error: %v", err)
	}
	if len(launcher.requests) != 1 || launcher.requests[0].ID != "req-1" ||
		launcher.requests[0].Backend != types.BackendSandbox ||
		launcher.requests[0].SessionID != "session-1" {
		t.Fatalf("launcher should receive launch context once, got %#v", launcher.requests)
	}
	if len(events) != 1 || events[0].Kind != "launched" || events[0].Request != "req-1" {
		t.Fatalf("expected one launched event, got %#v", events)
	}
}

func TestWorkerLaunchControllerRetriesFailedRequests(t *testing.T) {
	path := filepath.Join(t.TempDir(), "launch-requests.jsonl")
	store := NewJSONLWorkerLaunchRequestStore(path)
	if err := store.Append(context.Background(), WorkerLaunchRequest{ID: "req-fail", Backend: types.BackendSandbox}); err != nil {
		t.Fatal(err)
	}
	launcher := &recordingWorkerLauncher{err: fmt.Errorf("sandbox launcher unavailable")}
	controller := NewWorkerLaunchController(path, 0, launcher)

	if err := controller.Refresh(context.Background()); err == nil {
		t.Fatal("expected first launch attempt to fail")
	}
	launcher.err = nil
	if err := controller.Refresh(context.Background()); err != nil {
		t.Fatalf("expected failed request to be retried after launcher recovery: %v", err)
	}
	if len(launcher.requests) != 2 || launcher.requests[1].ID != "req-fail" {
		t.Fatalf("expected failed request retry, got %#v", launcher.requests)
	}
}

func TestWorkerLaunchControllerContinuesAfterFailedRequest(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "launch-requests.jsonl")
	statusPath := filepath.Join(dir, "launch-status.json")
	store := NewJSONLWorkerLaunchRequestStore(path)
	if err := store.Append(context.Background(), WorkerLaunchRequest{ID: "req-fail", Backend: types.BackendSandbox}); err != nil {
		t.Fatal(err)
	}
	if err := store.Append(context.Background(), WorkerLaunchRequest{ID: "req-ok", Backend: types.BackendGoroutine}); err != nil {
		t.Fatal(err)
	}
	launcher := &selectiveWorkerLauncher{fail: map[string]error{"req-fail": fmt.Errorf("sandbox launcher unavailable")}}
	var events []WorkerLaunchEvent
	status := NewWorkerLaunchStatusStore(statusPath)
	controller := NewWorkerLaunchController(path, 0, launcher, WithWorkerLaunchStatusStore(status), WithWorkerLaunchEvents(func(event WorkerLaunchEvent) {
		events = append(events, event)
	}))

	if err := controller.Refresh(context.Background()); err == nil || !strings.Contains(err.Error(), "req-fail") {
		t.Fatalf("expected failed refresh to report req-fail, got %v", err)
	}
	if got := launchRequestIDs(launcher.requests); strings.Join(got, ",") != "req-fail,req-ok" {
		t.Fatalf("controller should continue after failed request, got %#v", got)
	}
	if _, processed := controller.processed["req-fail"]; processed {
		t.Fatal("failed request must remain retryable")
	}
	if _, processed := controller.processed["req-ok"]; !processed {
		t.Fatal("successful request should be processed even after earlier failure")
	}
	if !hasLaunchEvent(events, "launch_failed", "req-fail") || !hasLaunchEvent(events, "launched", "req-ok") {
		t.Fatalf("expected failure and success events, got %#v", events)
	}
	entries, err := status.LoadEntries(context.Background())
	if err != nil {
		t.Fatalf("load launch status: %v", err)
	}
	if entries["req-fail"].State != "failed" || entries["req-ok"].State != "launched" {
		t.Fatalf("expected failed and launched status entries, got %#v", entries)
	}
}

type recordingWorkerLauncher struct {
	requests []WorkerLaunchRequest
	err      error
}

func (l *recordingWorkerLauncher) LaunchWorker(ctx context.Context, req WorkerLaunchRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	l.requests = append(l.requests, req)
	return l.err
}

type selectiveWorkerLauncher struct {
	requests []WorkerLaunchRequest
	fail     map[string]error
}

func (l *selectiveWorkerLauncher) LaunchWorker(ctx context.Context, req WorkerLaunchRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	l.requests = append(l.requests, req)
	return l.fail[req.ID]
}

func launchRequestIDs(requests []WorkerLaunchRequest) []string {
	ids := make([]string, 0, len(requests))
	for _, req := range requests {
		ids = append(ids, req.ID)
	}
	return ids
}

func hasLaunchEvent(events []WorkerLaunchEvent, kind, request string) bool {
	for _, event := range events {
		if event.Kind == kind && event.Request == request {
			return true
		}
	}
	return false
}
