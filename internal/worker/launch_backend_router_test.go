package worker

import (
	"context"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestBackendRoutingLauncherRoutesByRequestedBackend(t *testing.T) {
	goroutineLauncher := &recordingWorkerLauncher{}
	sandboxLauncher := &recordingWorkerLauncher{}
	router := NewBackendRoutingLauncher(goroutineLauncher, sandboxLauncher)

	if err := router.LaunchWorker(context.Background(), WorkerLaunchRequest{ID: "req-g", Backend: types.BackendGoroutine}); err != nil {
		t.Fatalf("goroutine route failed: %v", err)
	}
	if err := router.LaunchWorker(context.Background(), WorkerLaunchRequest{ID: "req-s", Backend: types.BackendSandbox}); err != nil {
		t.Fatalf("sandbox route failed: %v", err)
	}

	if len(goroutineLauncher.requests) != 1 || goroutineLauncher.requests[0].ID != "req-g" {
		t.Fatalf("expected goroutine request, got %#v", goroutineLauncher.requests)
	}
	if len(sandboxLauncher.requests) != 1 || sandboxLauncher.requests[0].ID != "req-s" {
		t.Fatalf("expected sandbox request, got %#v", sandboxLauncher.requests)
	}
}

func TestBackendRoutingLauncherFailsClosedWhenSandboxLauncherMissing(t *testing.T) {
	router := NewBackendRoutingLauncher(&recordingWorkerLauncher{}, nil)

	err := router.LaunchWorker(context.Background(), WorkerLaunchRequest{ID: "req-s", Backend: types.BackendSandbox})

	if err == nil || !strings.Contains(err.Error(), "sandbox launcher unavailable") {
		t.Fatalf("expected missing sandbox launcher error, got %v", err)
	}
}
