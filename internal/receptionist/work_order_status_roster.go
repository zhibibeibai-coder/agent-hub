package receptionist

type WorkOrderAgentRoster struct {
	Agents             int    `json:"agents"`
	MaxRoster          int    `json:"max_roster"`
	RosterContract     string `json:"roster_contract"`
	Prompted           int    `json:"prompted"`
	FixedModel         int    `json:"fixed_model"`
	ToolBindings       int    `json:"tool_bindings"`
	UniqueTools        int    `json:"unique_tools"`
	SkillBindings      int    `json:"skill_bindings"`
	RequiredSkills     int    `json:"required_skills"`
	UniqueSkills       int    `json:"unique_skills"`
	MCPBindings        int    `json:"mcp_bindings"`
	RequiredMCP        int    `json:"required_mcp"`
	UniqueMCP          int    `json:"unique_mcp"`
	FormalHarnesses    int    `json:"formal_harnesses"`
	MissingHarnesses   int    `json:"missing_harnesses"`
	CapabilityProfiles int    `json:"capability_profiles"`
}

func cloneWorkOrderAgentRoster(roster *WorkOrderAgentRoster) *WorkOrderAgentRoster {
	if roster == nil {
		return nil
	}
	cloned := *roster
	return &cloned
}
