package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func TestReceptionistStatusFileIncludesDispatchCapacity(t *testing.T) {
	t.Setenv("WORKER_LAUNCH_STATUS_PATH", "")
	dir := t.TempDir()
	store := receptionistpolicy.NewWorkOrderStore(filepath.Join(dir, "state.json"))
	store.Create("first runnable task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})
	store.Create("second runnable task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})
	waiting := store.Create("approval task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})
	store.Update(waiting.ID, func(task *workOrder) {
		task.Status = "waiting"
		task.WaitingOn = "approval"
	})
	stale := store.Create("stale running task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})
	store.Update(stale.ID, func(task *workOrder) {
		task.Status = "running"
		task.LastHeartbeat = time.Now().Add(-10 * time.Minute)
		task.ResumeCount = 2
	})
	fresh := store.Create("fresh running task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})
	store.Update(fresh.ID, func(task *workOrder) {
		task.Status = "running"
		task.LastHeartbeat = time.Now()
		task.ResumeCount = 1
	})
	dag := store.Create("DAG metrics task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "software-development", Route: "dag:software-watch"})
	store.Update(dag.ID, func(task *workOrder) {
		task.NodeRuns["code"] = orchestrator.NodeRunRecord{
			NodeID:              "code",
			Status:              "completed",
			Backend:             types.BackendSandbox,
			RequireSandbox:      true,
			Model:               "code-model",
			MaxRetries:          2,
			Attempts:            2,
			Tokens:              11,
			Duration:            1500 * time.Millisecond,
			ArtifactCount:       2,
			MemoryProposalCount: 1,
		}
		task.NodeRuns["review"] = orchestrator.NodeRunRecord{
			NodeID:     "review",
			Status:     "failed",
			Backend:    types.BackendSandbox,
			Model:      "review-model",
			MaxRetries: 3,
			Attempts:   4,
			Tokens:     3,
			Duration:   500 * time.Millisecond,
			Error:      "secret failure transcript should stay out",
		}
		task.NodeRuns["test"] = orchestrator.NodeRunRecord{
			NodeID:         "test",
			Status:         "running",
			Backend:        types.BackendGoroutine,
			RequireSandbox: true,
			Model:          "code-model",
			Degraded:       true,
			Recovered:      true,
			Error:          "outputs/secret-test.log",
		}
	})
	pool := worker.NewPool([]orchestrator.Worker{
		environmentTestWorker{name: "sandbox-a", backend: types.BackendSandbox},
		environmentTestWorker{name: "goroutine-b", backend: types.BackendGoroutine},
	}, worker.PoolConfig{Size: 1})
	statusPath := filepath.Join(dir, "status.json")

	writeWorkOrderStatusFile(store, pool, statusPath)

	data, err := os.ReadFile(statusPath)
	if err != nil {
		t.Fatal(err)
	}
	var status receptionistpolicy.WorkOrderStatus
	if err := json.Unmarshal(data, &status); err != nil {
		t.Fatalf("parse status json: %v\n%s", err, data)
	}
	if status.DispatchCapacity == nil {
		t.Fatalf("expected dispatch capacity in status file:\n%s", data)
	}
	if status.DaemonQueue == nil {
		t.Fatalf("expected daemon queue in status file:\n%s", data)
	}
	queue := status.DaemonQueue
	if queue.Queued != 3 || queue.Runnable != 3 || queue.ApprovalBlocked != 1 ||
		queue.StaleRunningRecoverable != 1 || queue.FreshRunningActive != 1 ||
		queue.ResumeAttempts != 3 || queue.Scope != "local_work_order_daemon" {
		t.Fatalf("unexpected daemon queue summary: %#v\n%s", queue, data)
	}
	got := status.DispatchCapacity
	if got.Pressure != "saturated" || got.RunnableTasks != 4 || got.IdleSlots != 1 ||
		got.PoolQueueDepth != 0 || got.SandboxWorkers != 1 || got.GoroutineWorkers != 1 ||
		got.DaemonMaxInFlight != 1 || got.ProvisioningController {
		t.Fatalf("unexpected dispatch capacity summary: %#v\n%s", got, data)
	}
	nodes := status.DAGNodes
	if nodes == nil || nodes.Total != 3 || nodes.Running != 1 || nodes.Completed != 1 ||
		nodes.Failed != 1 || nodes.SandboxRequired != 2 || nodes.SandboxBackend != 2 ||
		nodes.GoroutineBackend != 1 || nodes.Degraded != 1 || nodes.Recovered != 1 ||
		nodes.Models != 2 {
		t.Fatalf("unexpected DAG node summary: %#v\n%s", nodes, data)
	}
	metrics := status.DAGMetrics
	if metrics == nil || metrics.Nodes != 3 || metrics.TokenNodes != 2 ||
		metrics.TotalTokens != 14 || metrics.DurationNodes != 2 ||
		metrics.TotalDurationMS != 2000 || metrics.ErrorNodes != 2 ||
		metrics.Artifacts != 2 || metrics.MemoryProposals != 1 ||
		metrics.RetryContractNodes != 2 || metrics.RetryBudget != 5 ||
		metrics.AttemptNodes != 2 || metrics.TotalAttempts != 6 ||
		metrics.RetryAttempts != 4 {
		t.Fatalf("unexpected DAG metrics summary: %#v\n%s", metrics, data)
	}
	for _, forbidden := range []string{"secret failure transcript", "outputs/secret-test.log", "code-model"} {
		if strings.Contains(string(data), forbidden) {
			t.Fatalf("status JSON DAG summary leaked detail %q:\n%s", forbidden, data)
		}
	}
}
