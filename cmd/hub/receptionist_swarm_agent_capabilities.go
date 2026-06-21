package main

import (
	"fmt"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

type swarmAgentCapabilityStats struct {
	withPrompt         int
	withModel          int
	toolBindings       int
	uniqueTools        map[string]struct{}
	skillBindings      int
	requiredSkills     int
	uniqueSkills       map[string]struct{}
	mcpBindings        int
	requiredMCP        int
	uniqueMCP          map[string]struct{}
	formalHarnesses    int
	missingHarnesses   int
	capabilityProfiles map[string]struct{}
}

func (s *receptionistShell) renderSwarmAgentCapabilitiesLine() string {
	if s.hub == nil {
		return "agent_capabilities=unavailable\n"
	}
	stats := summarizeSwarmAgentCapabilities(s.hub.Roster())
	return fmt.Sprintf(
		"agent_capabilities=prompted:%d | fixed_model:%d | tool_bindings=%d | unique_tools=%d | skill_bindings=%d | required_skills=%d | unique_skills=%d | mcp_bindings=%d | required_mcp=%d | unique_mcp=%d | formal_harnesses=%d | missing_harnesses=%d | capability_profiles=%d\n",
		stats.withPrompt,
		stats.withModel,
		stats.toolBindings,
		len(stats.uniqueTools),
		stats.skillBindings,
		stats.requiredSkills,
		len(stats.uniqueSkills),
		stats.mcpBindings,
		stats.requiredMCP,
		len(stats.uniqueMCP),
		stats.formalHarnesses,
		stats.missingHarnesses,
		len(stats.capabilityProfiles),
	)
}

func summarizeSwarmAgentCapabilities(roster []types.AgentSpec) swarmAgentCapabilityStats {
	stats := swarmAgentCapabilityStats{
		uniqueTools:        map[string]struct{}{},
		uniqueSkills:       map[string]struct{}{},
		uniqueMCP:          map[string]struct{}{},
		capabilityProfiles: map[string]struct{}{},
	}
	for _, agent := range roster {
		if strings.TrimSpace(agent.SystemPrompt) != "" {
			stats.withPrompt++
		}
		if strings.TrimSpace(agent.Model) != "" {
			stats.withModel++
		}
		for _, tool := range agent.Tools {
			tool = strings.TrimSpace(tool)
			if tool == "" {
				continue
			}
			stats.toolBindings++
			stats.uniqueTools[tool] = struct{}{}
		}
		for _, skill := range agent.Skills {
			if !skill.Enabled || strings.TrimSpace(skill.Name) == "" {
				continue
			}
			stats.skillBindings++
			if skill.Required {
				stats.requiredSkills++
			}
			stats.uniqueSkills[skill.Name] = struct{}{}
		}
		for _, server := range agent.MCPServers {
			if !server.Enabled || strings.TrimSpace(server.Name) == "" {
				continue
			}
			stats.mcpBindings++
			if server.Required {
				stats.requiredMCP++
			}
			stats.uniqueMCP[server.Name] = struct{}{}
		}
		if worker.HarnessNameForRole(agent.Role) == "" {
			stats.missingHarnesses++
			continue
		}
		stats.formalHarnesses++
		profile := strings.Join(worker.CapabilityLabelsForRole(agent.Role), ",")
		if profile == "" {
			profile = "none"
		}
		stats.capabilityProfiles[profile] = struct{}{}
	}
	return stats
}
