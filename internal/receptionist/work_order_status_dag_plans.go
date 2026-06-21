package receptionist

type WorkOrderDAGPlans struct {
	Nodes               int    `json:"nodes"`
	Edges               int    `json:"edges"`
	RootNodes           int    `json:"root_nodes"`
	JoinNodes           int    `json:"join_nodes"`
	ParallelReady       int    `json:"parallel_ready"`
	SandboxPlans        int    `json:"sandbox_plans"`
	CheckpointPlans     int    `json:"checkpoint_plans"`
	RetryPolicyNodes    int    `json:"retry_policy_nodes"`
	RetryBudget         int    `json:"retry_budget"`
	PlanDetailsRedacted bool   `json:"plan_details_redacted"`
	Scope               string `json:"scope"`
}

func cloneWorkOrderDAGPlans(plans *WorkOrderDAGPlans) *WorkOrderDAGPlans {
	if plans == nil {
		return nil
	}
	cloned := *plans
	return &cloned
}
