package main

import (
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/rostercontract"
)

func workOrderAgentRosterStatus(hub *orchestrator.Hub) *receptionistpolicy.WorkOrderAgentRoster {
	if hub == nil {
		return nil
	}
	roster := hub.Roster()
	contract := "ok"
	if err := hub.RosterValidationError(); err != nil {
		contract = "invalid"
	}
	stats := summarizeSwarmAgentCapabilities(roster)
	return &receptionistpolicy.WorkOrderAgentRoster{
		Agents:             len(roster),
		MaxRoster:          rostercontract.MaxAgents,
		RosterContract:     contract,
		Prompted:           stats.withPrompt,
		FixedModel:         stats.withModel,
		ToolBindings:       stats.toolBindings,
		UniqueTools:        len(stats.uniqueTools),
		SkillBindings:      stats.skillBindings,
		RequiredSkills:     stats.requiredSkills,
		UniqueSkills:       len(stats.uniqueSkills),
		MCPBindings:        stats.mcpBindings,
		RequiredMCP:        stats.requiredMCP,
		UniqueMCP:          len(stats.uniqueMCP),
		FormalHarnesses:    stats.formalHarnesses,
		MissingHarnesses:   stats.missingHarnesses,
		CapabilityProfiles: len(stats.capabilityProfiles),
	}
}
