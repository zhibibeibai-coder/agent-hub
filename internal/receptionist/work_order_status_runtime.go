package receptionist

type WorkOrderRuntimeObservations struct {
	WorkerFleet       *WorkOrderWorkerFleet
	AgentRoster       *WorkOrderAgentRoster
	DaemonQueue       *WorkOrderDaemonQueue
	DispatchCapacity  *WorkOrderDispatchCapacity
	WorkerProcesses   *WorkOrderWorkerProcessSupervision
	DAGPlans          *WorkOrderDAGPlans
	PipelineTemplates *WorkOrderPipelineTemplates
	DAGNodes          *WorkOrderDAGNodes
	DAGMetrics        *WorkOrderDAGMetrics
	MemoryMounts      *WorkOrderMemoryMounts
	SessionStore      *WorkOrderSessionStore
	VaultRefs         *WorkOrderVaultRefs
	SkillRefs         *WorkOrderSkillRefs
	EnvironmentRefs   *WorkOrderEnvironmentRefs
	ModelEfficiency   *WorkOrderModelEfficiency
	TokenPolicy       *WorkOrderTokenPolicy
	WorkerLaunches    []WorkOrderLaunchStatus
}
