package worker

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/config"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestWorkerLaunchControllerOptionsWireStatusStore(t *testing.T) {
	dir := t.TempDir()
	requestPath := filepath.Join(dir, "launch-requests.jsonl")
	statusPath := filepath.Join(dir, "launch-status.json")
	store := NewJSONLWorkerLaunchRequestStore(requestPath)
	if err := store.Append(context.Background(), WorkerLaunchRequest{ID: "req-config", Backend: types.BackendGoroutine}); err != nil {
		t.Fatal(err)
	}

	first := &recordingWorkerLauncher{}
	controller := NewWorkerLaunchController(
		requestPath,
		0,
		first,
		WorkerLaunchControllerOptions(config.WorkerLaunchSettings{StatusPath: statusPath}, nil)...,
	)
	if err := controller.Refresh(context.Background()); err != nil {
		t.Fatalf("first refresh: %v", err)
	}
	second := &recordingWorkerLauncher{}
	restarted := NewWorkerLaunchController(
		requestPath,
		0,
		second,
		WorkerLaunchControllerOptions(config.WorkerLaunchSettings{StatusPath: statusPath}, nil)...,
	)
	if err := restarted.Refresh(context.Background()); err != nil {
		t.Fatalf("restart refresh: %v", err)
	}
	if len(first.requests) != 1 || len(second.requests) != 0 {
		t.Fatalf("expected config-wired status to skip after restart, first=%#v second=%#v", first.requests, second.requests)
	}
}
