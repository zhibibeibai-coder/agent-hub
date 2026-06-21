package receptionist

type WorkOrderDAGNodes struct {
	Total            int `json:"total"`
	Running          int `json:"running"`
	Completed        int `json:"completed"`
	Failed           int `json:"failed"`
	SandboxRequired  int `json:"sandbox_required"`
	SandboxBackend   int `json:"sandbox_backend"`
	GoroutineBackend int `json:"goroutine_backend"`
	Degraded         int `json:"degraded"`
	Recovered        int `json:"recovered"`
	Models           int `json:"models"`
}

type WorkOrderDAGMetrics struct {
	Nodes              int   `json:"nodes"`
	TokenNodes         int   `json:"token_nodes"`
	TotalTokens        int   `json:"total_tokens"`
	DurationNodes      int   `json:"duration_nodes"`
	TotalDurationMS    int64 `json:"total_duration_ms"`
	ErrorNodes         int   `json:"error_nodes"`
	Artifacts          int   `json:"artifacts"`
	MemoryProposals    int   `json:"memory_proposals"`
	RetryContractNodes int   `json:"retry_contract_nodes"`
	RetryBudget        int   `json:"retry_budget"`
	AttemptNodes       int   `json:"attempt_nodes"`
	TotalAttempts      int   `json:"total_attempts"`
	RetryAttempts      int   `json:"retry_attempts"`
}

func cloneWorkOrderDAGNodes(nodes *WorkOrderDAGNodes) *WorkOrderDAGNodes {
	if nodes == nil {
		return nil
	}
	cloned := *nodes
	return &cloned
}

func cloneWorkOrderDAGMetrics(metrics *WorkOrderDAGMetrics) *WorkOrderDAGMetrics {
	if metrics == nil {
		return nil
	}
	cloned := *metrics
	return &cloned
}
