package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func TestReceptionistSwarmShowsDispatchCapacityPressure(t *testing.T) {
	shell := &receptionistShell{
		store: receptionistpolicy.NewWorkOrderStore(""),
		pool: worker.NewPool([]orchestrator.Worker{
			environmentTestWorker{name: "sandbox-a", backend: types.BackendSandbox},
			environmentTestWorker{name: "goroutine-b", backend: types.BackendGoroutine},
		}, worker.PoolConfig{Size: 1}),
	}
	shell.store.Create("first runnable task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})
	shell.store.Create("second runnable task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})

	out := shell.renderSwarm()
	want := "dispatch_capacity=saturated | runnable_tasks=2 | idle_slots=1 | pool_queue_depth=0 | sandbox_workers=1 | goroutine_workers=1 | daemon_max_in_flight=1 | provisioning_controller=false"
	if !strings.Contains(out, want) {
		t.Fatalf("swarm output missing dispatch capacity pressure %q:\n%s", want, out)
	}
	if strings.Contains(out, "auto_scaling=true") {
		t.Fatalf("swarm output must not claim auto scaling:\n%s", out)
	}
}

func TestReceptionistSwarmDispatchCapacityTreatsEmptyWorkerPoolAsSaturated(t *testing.T) {
	shell := &receptionistShell{
		store: receptionistpolicy.NewWorkOrderStore(""),
		pool:  worker.NewPool(nil, worker.PoolConfig{Size: 1}),
	}
	shell.store.Create("queued without workers", "E:\\repo", receptionistpolicy.RouteDecision{
		TaskType: "general",
		Route:    "hub:auto",
	})

	out := shell.renderSwarm()
	want := "dispatch_capacity=saturated | runnable_tasks=1 | idle_slots=0 | pool_queue_depth=0 | sandbox_workers=0 | goroutine_workers=0 | daemon_max_in_flight=0 | provisioning_controller=false"
	if !strings.Contains(out, want) {
		t.Fatalf("empty worker pool should not advertise idle slots %q:\n%s", want, out)
	}
}

func TestReceptionistSwarmDispatchCapacityShowsLaunchAdmissionGuard(t *testing.T) {
	shell := &receptionistShell{
		store: receptionistpolicy.NewWorkOrderStore(""),
		pool: worker.NewPool(nil, worker.PoolConfig{
			Size:           2,
			LaunchRequests: worker.NewJSONLWorkerLaunchRequestStore(filepath.Join(t.TempDir(), "launch.jsonl")),
		}),
	}
	shell.store.Create("queued launch-backed task", "E:\\repo", receptionistpolicy.RouteDecision{
		TaskType: "general",
		Route:    "hub:auto",
	})

	out := shell.renderSwarm()
	want := "dispatch_capacity=saturated | runnable_tasks=1 | idle_slots=0 | pool_queue_depth=0 | sandbox_workers=0 | goroutine_workers=0 | daemon_max_in_flight=2 | provisioning_controller=false"
	if !strings.Contains(out, want) {
		t.Fatalf("launch-capable empty pool should show daemon admission guard without idle workers %q:\n%s", want, out)
	}
}
