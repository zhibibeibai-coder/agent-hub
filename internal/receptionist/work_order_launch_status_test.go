package receptionist

import (
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestBuildWorkOrderStatusIncludesWorkerLaunchLifecycle(t *testing.T) {
	launchedAt := time.Unix(20, 0)
	launches := []WorkOrderLaunchStatus{{
		RequestID:  "req-launch",
		State:      "admitted",
		WorkerName: "launch-code-goroutine",
		Backend:    types.BackendGoroutine,
		Attempts:   1,
		CreatedAt:  time.Unix(10, 0),
		UpdatedAt:  time.Unix(30, 0),
		LaunchedAt: &launchedAt,
	}}

	status := BuildWorkOrderStatusWithObservations(WorkOrderSnapshot{}, time.Unix(40, 0), nil, launches)
	*launches[0].LaunchedAt = time.Unix(99, 0)

	if len(status.WorkerLaunches) != 1 {
		t.Fatalf("expected one launch lifecycle observation, got %#v", status.WorkerLaunches)
	}
	got := status.WorkerLaunches[0]
	if got.RequestID != "req-launch" || got.State != "admitted" || got.WorkerName != "launch-code-goroutine" ||
		got.Backend != types.BackendGoroutine || got.Attempts != 1 {
		t.Fatalf("unexpected launch lifecycle summary: %#v", got)
	}
	if got.LaunchedAt == nil || !got.LaunchedAt.Equal(time.Unix(20, 0)) {
		t.Fatalf("launch timestamps should be cloned, got %#v", got.LaunchedAt)
	}
}
