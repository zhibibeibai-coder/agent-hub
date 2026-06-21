package main

import (
	"time"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func workOrderDaemonQueueStatus(snapshot receptionistpolicy.WorkOrderSnapshot, now time.Time) *receptionistpolicy.WorkOrderDaemonQueue {
	stats := summarizeSwarmDaemonQueue(snapshot, now, receptionistRunningHeartbeatTTL)
	return &receptionistpolicy.WorkOrderDaemonQueue{
		Queued:                  stats.queued,
		Runnable:                stats.runnable,
		ApprovalBlocked:         stats.approvalBlocked,
		StaleRunningRecoverable: stats.staleRecoverable,
		FreshRunningActive:      stats.freshRunningActive,
		ResumeAttempts:          stats.resumeAttempts,
		Scope:                   "local_work_order_daemon",
	}
}

func workOrderDispatchCapacityStatus(snapshot receptionistpolicy.WorkOrderSnapshot, pool *worker.Pool, now time.Time) *receptionistpolicy.WorkOrderDispatchCapacity {
	if pool == nil {
		return nil
	}
	daemonStats := summarizeSwarmDaemonQueue(snapshot, now, receptionistRunningHeartbeatTTL)
	stats := summarizeSwarmDispatchCapacity(daemonStats, pool.FleetSnapshot())
	stats.daemonMaxInFlight = daemonMaxInFlightForPool(pool)
	return &receptionistpolicy.WorkOrderDispatchCapacity{
		Pressure:               stats.pressure,
		RunnableTasks:          stats.runnableTasks,
		IdleSlots:              stats.idleSlots,
		PoolQueueDepth:         stats.queueDepth,
		SandboxWorkers:         stats.sandboxWorkers,
		GoroutineWorkers:       stats.goroutineWorkers,
		DaemonMaxInFlight:      stats.daemonMaxInFlight,
		ProvisioningController: false,
	}
}
