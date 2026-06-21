package receptionist

type WorkOrderMemoryMounts struct {
	Stores             int  `json:"stores"`
	MountedCheckpoints int  `json:"mounted_checkpoints"`
	MountedSessions    int  `json:"mounted_sessions"`
	MountedAgents      int  `json:"mounted_agents"`
	UnconfiguredRefs   int  `json:"unconfigured_refs"`
	VaultRefsRedacted  bool `json:"vault_refs_redacted"`
}

func cloneWorkOrderMemoryMounts(memory *WorkOrderMemoryMounts) *WorkOrderMemoryMounts {
	if memory == nil {
		return nil
	}
	cloned := *memory
	return &cloned
}
