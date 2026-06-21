package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func TestReceptionistStatusFileIncludesWorkerLaunchLifecycle(t *testing.T) {
	dir := t.TempDir()
	launchStatusPath := filepath.Join(dir, "launch-status.json")
	statusStore := worker.NewWorkerLaunchStatusStore(launchStatusPath).WithClock(func() time.Time {
		return time.Unix(10, 0)
	})
	req := worker.WorkerLaunchRequest{
		ID:        "req-status",
		Backend:   types.BackendGoroutine,
		CreatedAt: time.Unix(1, 0),
	}
	if err := statusStore.RecordLaunchAttempt(context.Background(), req, "launch-code-goroutine"); err != nil {
		t.Fatal(err)
	}
	if err := statusStore.RecordLaunchSuccess(context.Background(), req, "launch-code-goroutine"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("WORKER_LAUNCH_STATUS_PATH", launchStatusPath)

	store := receptionistpolicy.NewWorkOrderStore(filepath.Join(dir, "state.json"))
	store.Create("status task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})
	statusPath := filepath.Join(dir, "status.json")

	writeWorkOrderStatusFile(store, nil, statusPath)

	data, err := os.ReadFile(statusPath)
	if err != nil {
		t.Fatal(err)
	}
	var status receptionistpolicy.WorkOrderStatus
	if err := json.Unmarshal(data, &status); err != nil {
		t.Fatalf("parse status json: %v\n%s", err, data)
	}
	if len(status.WorkerLaunches) != 1 {
		t.Fatalf("expected launch lifecycle in status file, got %#v", status.WorkerLaunches)
	}
	got := status.WorkerLaunches[0]
	if got.RequestID != "req-status" || got.State != "launched" || got.WorkerName != "launch-code-goroutine" ||
		got.Backend != types.BackendGoroutine {
		t.Fatalf("unexpected launch lifecycle status: %#v", got)
	}
	if !strings.Contains(string(data), `"worker_launches"`) {
		t.Fatalf("status json should expose worker_launches, got:\n%s", data)
	}
}
