package receptionist

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
)

func TestBuildWorkOrderStatusCountsStates(t *testing.T) {
	now := time.Date(2026, 6, 7, 12, 0, 0, 0, time.UTC)
	eventAt := now.Add(-time.Minute)
	status := BuildWorkOrderStatus(WorkOrderSnapshot{
		NextTaskID:        7,
		NextEventSequence: 42,
		Foreground:        2,
		Tasks: []*WorkOrder{
			{
				ID:       1,
				Goal:     "queued goal",
				Status:   "queued",
				Priority: 10,
				Timeline: []WorkOrderTimelineEvent{{
					Sequence: 40,
					At:       eventAt,
					Kind:     "created",
					Status:   "queued",
					Summary:  "queued summary",
				}},
			},
			{
				ID:            2,
				RunID:         "run-2",
				Goal:          "running goal",
				TaskType:      "research-paper",
				Route:         "science-paper",
				Status:        "running",
				Priority:      30,
				Summary:       "running summary",
				LastHeartbeat: now.Add(-10 * time.Second),
				NodeRuns: map[string]orchestrator.NodeRunRecord{
					"align": {NodeID: "align"},
				},
				NodeCheckpoints: map[string]string{"align": "ckpt-1"},
				Timeline: []WorkOrderTimelineEvent{{
					Sequence: 41,
					At:       eventAt.Add(time.Second),
					Kind:     "claimed",
					Status:   "running",
					Summary:  "running summary",
				}},
			},
			{
				ID:        3,
				Status:    "waiting",
				Priority:  20,
				WaitingOn: "approval",
				Timeline: []WorkOrderTimelineEvent{{
					Sequence: 42,
					At:       eventAt.Add(2 * time.Second),
					Kind:     "status_changed",
					Status:   "waiting",
					Waiting:  "approval",
				}},
			},
			{ID: 4, Status: "completed"},
			{ID: 5, Status: "failed", Err: "boom"},
			{ID: 6, Status: "rejected"},
			{ID: 7, Status: "interrupted", ResumeCount: 2},
			{ID: 8, Status: "custom"},
		},
	}, now)

	if status.At != now || status.NextTaskID != 7 || status.NextEventSequence != 42 || status.Foreground != 2 {
		t.Fatalf("status metadata mismatch: %#v", status)
	}
	if status.Total != 8 || status.Queued != 1 || status.Running != 1 || status.Waiting != 1 ||
		status.Completed != 1 || status.Failed != 1 || status.Rejected != 1 ||
		status.Interrupted != 1 || status.Other != 1 {
		t.Fatalf("unexpected status counts: %#v", status)
	}
	if status.LatestEventSequence != 42 || len(status.LatestEvents) != 3 {
		t.Fatalf("expected latest event cursor and summaries, got %#v", status)
	}
	if len(status.ActiveTasks) != 5 {
		t.Fatalf("expected queued/running/waiting/failed/interrupted active summaries, got %#v", status.ActiveTasks)
	}
	if status.ActiveTasks[0].ID != 2 || status.ActiveTasks[0].RunID != "run-2" ||
		status.ActiveTasks[0].NodeRunCount != 1 || status.ActiveTasks[0].NodeCheckpointCount != 1 ||
		status.ActiveTasks[0].LastEventSequence != 41 {
		t.Fatalf("expected high-priority running task summary first, got %#v", status.ActiveTasks[0])
	}
	if status.ActiveTasks[1].ID != 3 || status.ActiveTasks[1].WaitingOn != "approval" {
		t.Fatalf("expected waiting task summary second, got %#v", status.ActiveTasks[1])
	}
	if status.LatestEvents[2].TaskID != 3 || status.LatestEvents[2].Sequence != 42 {
		t.Fatalf("expected latest event to identify waiting task, got %#v", status.LatestEvents)
	}
}

func TestWriteWorkOrderStatusFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "status.json")
	now := time.Date(2026, 6, 7, 12, 0, 0, 0, time.UTC)
	if err := WriteWorkOrderStatusFile(path, WorkOrderSnapshot{
		NextTaskID: 1,
		Tasks:      []*WorkOrder{{ID: 1, Status: "queued"}},
	}, now); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var status WorkOrderStatus
	if err := json.Unmarshal(data, &status); err != nil {
		t.Fatal(err)
	}
	if status.Queued != 1 || status.Total != 1 {
		t.Fatalf("unexpected persisted status: %#v", status)
	}
}

func TestBuildWorkOrderStatusWithFleetIncludesWorkerObservation(t *testing.T) {
	fleet := &WorkOrderWorkerFleet{
		PoolSize:          2,
		Active:            1,
		QueueDepth:        3,
		TotalDispatched:   8,
		TotalCompleted:    6,
		TotalFailed:       2,
		PeakQueueDepth:    4,
		DaemonMaxInFlight: 2,
		Workers: []WorkOrderWorkerStatus{{
			Name:              "sandbox-1",
			Backends:          []string{"sandbox"},
			BackendCapable:    true,
			InFlight:          1,
			SupportsSandbox:   true,
			SupportsGoroutine: false,
		}},
	}

	status := BuildWorkOrderStatusWithFleet(WorkOrderSnapshot{}, time.Unix(1, 0), fleet)
	fleet.Workers[0].Backends[0] = "mutated"

	if status.WorkerFleet == nil || status.WorkerFleet.PoolSize != 2 ||
		status.WorkerFleet.TotalDispatched != 8 || status.WorkerFleet.DaemonMaxInFlight != 2 ||
		len(status.WorkerFleet.Workers) != 1 {
		t.Fatalf("expected worker fleet summary, got %#v", status.WorkerFleet)
	}
	if status.WorkerFleet.Workers[0].Name != "sandbox-1" ||
		status.WorkerFleet.Workers[0].Backends[0] != "sandbox" ||
		!status.WorkerFleet.Workers[0].SupportsSandbox {
		t.Fatalf("expected cloned sandbox worker observation, got %#v", status.WorkerFleet.Workers[0])
	}
}

func TestBuildWorkOrderStatusWithRuntimeObservationsIncludesDispatchCapacity(t *testing.T) {
	daemon := &WorkOrderDaemonQueue{
		Queued:                  4,
		Runnable:                2,
		ApprovalBlocked:         1,
		StaleRunningRecoverable: 1,
		FreshRunningActive:      1,
		ResumeAttempts:          3,
		Scope:                   "local_work_order_daemon",
	}
	dispatch := &WorkOrderDispatchCapacity{
		Pressure:               "saturated",
		RunnableTasks:          3,
		IdleSlots:              1,
		PoolQueueDepth:         2,
		SandboxWorkers:         1,
		GoroutineWorkers:       1,
		DaemonMaxInFlight:      2,
		ProvisioningController: false,
	}
	dagNodes := &WorkOrderDAGNodes{
		Total:            3,
		Running:          1,
		Completed:        1,
		Failed:           1,
		SandboxRequired:  2,
		SandboxBackend:   2,
		GoroutineBackend: 1,
		Degraded:         1,
		Recovered:        1,
		Models:           2,
	}
	dagMetrics := &WorkOrderDAGMetrics{
		Nodes:              3,
		TokenNodes:         2,
		TotalTokens:        14,
		DurationNodes:      2,
		TotalDurationMS:    2000,
		ErrorNodes:         1,
		Artifacts:          2,
		MemoryProposals:    1,
		RetryContractNodes: 2,
		RetryBudget:        5,
		AttemptNodes:       2,
		TotalAttempts:      6,
		RetryAttempts:      4,
	}
	memoryMounts := &WorkOrderMemoryMounts{
		Stores:             2,
		MountedCheckpoints: 1,
		MountedSessions:    2,
		MountedAgents:      1,
		UnconfiguredRefs:   1,
		VaultRefsRedacted:  true,
	}

	status := BuildWorkOrderStatusWithRuntimeObservations(WorkOrderSnapshot{}, time.Unix(1, 0), nil, nil, daemon, dispatch, dagNodes, dagMetrics, memoryMounts, nil)
	daemon.Scope = "mutated"
	dispatch.Pressure = "mutated"
	dagNodes.Total = 99
	dagMetrics.Nodes = 99
	memoryMounts.Stores = 99

	if status.DaemonQueue == nil || status.DaemonQueue.Queued != 4 ||
		status.DaemonQueue.Runnable != 2 || status.DaemonQueue.ApprovalBlocked != 1 ||
		status.DaemonQueue.StaleRunningRecoverable != 1 || status.DaemonQueue.FreshRunningActive != 1 ||
		status.DaemonQueue.ResumeAttempts != 3 || status.DaemonQueue.Scope != "local_work_order_daemon" {
		t.Fatalf("expected cloned daemon queue summary, got %#v", status.DaemonQueue)
	}
	if status.DispatchCapacity == nil || status.DispatchCapacity.Pressure != "saturated" ||
		status.DispatchCapacity.RunnableTasks != 3 || status.DispatchCapacity.IdleSlots != 1 ||
		status.DispatchCapacity.PoolQueueDepth != 2 || status.DispatchCapacity.DaemonMaxInFlight != 2 ||
		status.DispatchCapacity.ProvisioningController {
		t.Fatalf("expected cloned dispatch capacity summary, got %#v", status.DispatchCapacity)
	}
	if status.DAGNodes == nil || status.DAGNodes.Total != 3 || status.DAGNodes.Running != 1 ||
		status.DAGNodes.Completed != 1 || status.DAGNodes.Failed != 1 ||
		status.DAGNodes.SandboxRequired != 2 || status.DAGNodes.SandboxBackend != 2 ||
		status.DAGNodes.GoroutineBackend != 1 || status.DAGNodes.Degraded != 1 ||
		status.DAGNodes.Recovered != 1 || status.DAGNodes.Models != 2 {
		t.Fatalf("expected cloned DAG node summary, got %#v", status.DAGNodes)
	}
	if status.DAGMetrics == nil || status.DAGMetrics.Nodes != 3 ||
		status.DAGMetrics.TokenNodes != 2 || status.DAGMetrics.TotalTokens != 14 ||
		status.DAGMetrics.DurationNodes != 2 || status.DAGMetrics.TotalDurationMS != 2000 ||
		status.DAGMetrics.ErrorNodes != 1 || status.DAGMetrics.Artifacts != 2 ||
		status.DAGMetrics.MemoryProposals != 1 || status.DAGMetrics.RetryContractNodes != 2 ||
		status.DAGMetrics.RetryBudget != 5 || status.DAGMetrics.AttemptNodes != 2 ||
		status.DAGMetrics.TotalAttempts != 6 || status.DAGMetrics.RetryAttempts != 4 {
		t.Fatalf("expected cloned DAG metric summary, got %#v", status.DAGMetrics)
	}
	if status.MemoryMounts == nil || status.MemoryMounts.Stores != 2 ||
		status.MemoryMounts.MountedCheckpoints != 1 || status.MemoryMounts.MountedSessions != 2 ||
		status.MemoryMounts.MountedAgents != 1 || status.MemoryMounts.UnconfiguredRefs != 1 ||
		!status.MemoryMounts.VaultRefsRedacted {
		t.Fatalf("expected cloned memory mount summary, got %#v", status.MemoryMounts)
	}
}

func TestBuildWorkOrderStatusKeepsLatestEventsBounded(t *testing.T) {
	task := &WorkOrder{ID: 1, Status: "running"}
	for i := int64(1); i <= 25; i++ {
		task.Timeline = append(task.Timeline, WorkOrderTimelineEvent{
			Sequence: i,
			At:       time.Unix(i, 0),
			Kind:     "event",
		})
	}

	status := BuildWorkOrderStatus(WorkOrderSnapshot{
		NextEventSequence: 25,
		Tasks:             []*WorkOrder{task},
	}, time.Unix(30, 0))

	if len(status.LatestEvents) != 20 {
		t.Fatalf("expected latest events to be bounded, got %d", len(status.LatestEvents))
	}
	if status.LatestEvents[0].Sequence != 6 || status.LatestEvents[19].Sequence != 25 {
		t.Fatalf("expected last 20 event sequence window, got %#v", status.LatestEvents)
	}
}
