package receptionist

type WorkOrderWorkerProcessSupervision struct {
	Scope    string                         `json:"scope"`
	Ready    bool                           `json:"ready"`
	ReadyN   int                            `json:"ready_count"`
	Draining int                            `json:"draining_count"`
	Retired  int                            `json:"retired_count"`
	Expired  int                            `json:"expired_count"`
	Invalid  int                            `json:"invalid_count"`
	Workers  []WorkOrderWorkerProcessStatus `json:"workers,omitempty"`
	Events   []WorkOrderWorkerProcessEvent  `json:"events,omitempty"`
	Error    string                         `json:"error,omitempty"`
}

type WorkOrderWorkerProcessStatus struct {
	Name            string `json:"name"`
	Backend         string `json:"backend,omitempty"`
	State           string `json:"state"`
	Health          string `json:"health,omitempty"`
	Readiness       string `json:"readiness,omitempty"`
	LastHeartbeat   string `json:"last_heartbeat,omitempty"`
	LaunchRequestID string `json:"launch_request_id,omitempty"`
}

type WorkOrderWorkerProcessEvent struct {
	Kind       string `json:"kind"`
	WorkerName string `json:"worker_name,omitempty"`
	From       string `json:"from,omitempty"`
	To         string `json:"to,omitempty"`
	Error      string `json:"error,omitempty"`
}

func cloneWorkOrderWorkerProcessSupervision(in *WorkOrderWorkerProcessSupervision) *WorkOrderWorkerProcessSupervision {
	if in == nil {
		return nil
	}
	cloned := *in
	if len(in.Workers) > 0 {
		cloned.Workers = append([]WorkOrderWorkerProcessStatus(nil), in.Workers...)
	}
	if len(in.Events) > 0 {
		cloned.Events = append([]WorkOrderWorkerProcessEvent(nil), in.Events...)
	}
	return &cloned
}
