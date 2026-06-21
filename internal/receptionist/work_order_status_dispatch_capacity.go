package receptionist

type WorkOrderDispatchCapacity struct {
	Pressure               string `json:"pressure"`
	RunnableTasks          int    `json:"runnable_tasks"`
	IdleSlots              int    `json:"idle_slots"`
	PoolQueueDepth         int64  `json:"pool_queue_depth"`
	SandboxWorkers         int    `json:"sandbox_workers"`
	GoroutineWorkers       int    `json:"goroutine_workers"`
	DaemonMaxInFlight      int    `json:"daemon_max_in_flight,omitempty"`
	ProvisioningController bool   `json:"provisioning_controller"`
}

func cloneWorkOrderDispatchCapacity(dispatch *WorkOrderDispatchCapacity) *WorkOrderDispatchCapacity {
	if dispatch == nil {
		return nil
	}
	cloned := *dispatch
	return &cloned
}
