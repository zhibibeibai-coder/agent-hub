package main

import (
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func workOrderRuntimeObservations(hub *orchestrator.Hub, snapshot receptionistpolicy.WorkOrderSnapshot, pool *worker.Pool, now time.Time) receptionistpolicy.WorkOrderRuntimeObservations {
	launches := workerLaunchStatusesFromEnv()
	return receptionistpolicy.WorkOrderRuntimeObservations{
		WorkerFleet:       workerFleetStatus(pool),
		AgentRoster:       workOrderAgentRosterStatus(hub),
		DaemonQueue:       workOrderDaemonQueueStatus(snapshot, now),
		DispatchCapacity:  workOrderDispatchCapacityStatus(snapshot, pool, now),
		DAGPlans:          workOrderDAGPlansStatus(snapshot),
		PipelineTemplates: workOrderPipelineTemplatesStatus(),
		DAGNodes:          workOrderDAGNodesStatus(snapshot),
		DAGMetrics:        workOrderDAGMetricsStatus(snapshot),
		MemoryMounts:      workOrderMemoryMountStatus(hub),
		SessionStore:      workOrderSessionStoreStatus(hub),
		VaultRefs:         workOrderVaultRefsStatus(hub),
		SkillRefs:         workOrderSkillRefsStatus(hub),
		EnvironmentRefs:   workOrderEnvironmentRefsStatus(pool, launches),
		ModelEfficiency:   workOrderModelEfficiencyStatus(snapshot),
		TokenPolicy:       workOrderTokenPolicyStatus(snapshot),
		WorkerLaunches:    launches,
	}
}
