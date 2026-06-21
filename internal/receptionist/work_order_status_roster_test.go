package receptionist

import (
	"testing"
	"time"
)

func TestBuildWorkOrderStatusClonesAgentRosterObservation(t *testing.T) {
	agentRoster := &WorkOrderAgentRoster{
		Agents:             2,
		MaxRoster:          20,
		RosterContract:     "ok",
		Prompted:           2,
		FixedModel:         1,
		ToolBindings:       3,
		UniqueTools:        2,
		SkillBindings:      2,
		RequiredSkills:     1,
		UniqueSkills:       2,
		MCPBindings:        1,
		RequiredMCP:        1,
		UniqueMCP:          1,
		FormalHarnesses:    1,
		MissingHarnesses:   1,
		CapabilityProfiles: 1,
	}

	status := BuildWorkOrderStatusWithRuntimeObservations(WorkOrderSnapshot{}, time.Unix(1, 0), nil, agentRoster, nil, nil, nil, nil, nil, nil)
	agentRoster.Agents = 99

	if status.AgentRoster == nil || status.AgentRoster.Agents != 2 ||
		status.AgentRoster.MaxRoster != 20 || status.AgentRoster.RosterContract != "ok" ||
		status.AgentRoster.Prompted != 2 || status.AgentRoster.FixedModel != 1 ||
		status.AgentRoster.ToolBindings != 3 || status.AgentRoster.UniqueTools != 2 ||
		status.AgentRoster.SkillBindings != 2 || status.AgentRoster.RequiredSkills != 1 ||
		status.AgentRoster.UniqueSkills != 2 || status.AgentRoster.MCPBindings != 1 ||
		status.AgentRoster.RequiredMCP != 1 || status.AgentRoster.UniqueMCP != 1 ||
		status.AgentRoster.FormalHarnesses != 1 || status.AgentRoster.MissingHarnesses != 1 ||
		status.AgentRoster.CapabilityProfiles != 1 {
		t.Fatalf("expected cloned agent roster summary, got %#v", status.AgentRoster)
	}
}
