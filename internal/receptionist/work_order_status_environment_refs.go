package receptionist

type WorkOrderEnvironmentRefs struct {
	PoolAvailable          bool   `json:"pool_available"`
	PoolSize               int    `json:"pool_size"`
	RegisteredWorkers      int    `json:"registered_workers"`
	SandboxWorkers         int    `json:"sandbox_workers"`
	GoroutineWorkers       int    `json:"goroutine_workers"`
	BackendCapableWorkers  int    `json:"backend_capable_workers"`
	BackendBlindWorkers    int    `json:"backend_blind_workers"`
	LaunchRecords          int    `json:"launch_records"`
	ModelBound             int    `json:"model_bound"`
	SessionBound           int    `json:"session_bound"`
	CheckpointBound        int    `json:"checkpoint_bound"`
	SandboxTemplateBound   int    `json:"sandbox_template_bound"`
	SkillBound             int    `json:"skill_bound"`
	MCPBound               int    `json:"mcp_bound"`
	FormalHarnesses        int    `json:"formal_harnesses"`
	MissingHarnesses       int    `json:"missing_harnesses"`
	ProvisioningController bool   `json:"provisioning_controller"`
	Redacted               bool   `json:"redacted"`
	Scope                  string `json:"scope"`
}

func cloneWorkOrderEnvironmentRefs(refs *WorkOrderEnvironmentRefs) *WorkOrderEnvironmentRefs {
	if refs == nil {
		return nil
	}
	cloned := *refs
	return &cloned
}
