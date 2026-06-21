package receptionist

type WorkOrderVaultRefs struct {
	ProcessEnvRefs     int    `json:"process_env_refs"`
	ProcessEnvSet      int    `json:"process_env_set"`
	ProcessEnvUnset    int    `json:"process_env_unset"`
	MCPEnvRefs         int    `json:"mcp_env_refs"`
	MCPBindingsWithEnv int    `json:"mcp_bindings_with_env"`
	Redacted           bool   `json:"redacted"`
	Scope              string `json:"scope"`
}

func cloneWorkOrderVaultRefs(vaultRefs *WorkOrderVaultRefs) *WorkOrderVaultRefs {
	if vaultRefs == nil {
		return nil
	}
	cloned := *vaultRefs
	return &cloned
}
