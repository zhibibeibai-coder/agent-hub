package orchestrator

import (
	"github.com/zhibibeibai-coder/agent-hub/internal/rostercontract"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

// Roster returns the coordinator-declared agent roster for observability.
func (h *Hub) Roster() []types.AgentSpec {
	if h == nil || h.coordinator == nil {
		return nil
	}
	return cloneAgentRoster(h.coordinator.Roster())
}

// RosterValidationError validates the coordinator-declared roster for observability.
func (h *Hub) RosterValidationError() error {
	return rostercontract.Validate(h.Roster())
}

func cloneAgentRoster(roster []types.AgentSpec) []types.AgentSpec {
	if len(roster) == 0 {
		return nil
	}
	out := make([]types.AgentSpec, len(roster))
	for i, agent := range roster {
		out[i] = agent
		out[i].Tools = append([]string(nil), agent.Tools...)
		out[i].Skills = cloneRosterSkills(agent.Skills)
		out[i].MCPServers = cloneRosterMCPServers(agent.MCPServers)
	}
	return out
}

func cloneRosterSkills(src []types.SkillBinding) []types.SkillBinding {
	if len(src) == 0 {
		return nil
	}
	out := make([]types.SkillBinding, len(src))
	for i, binding := range src {
		out[i] = binding
		if len(binding.Config) > 0 {
			out[i].Config = make(map[string]any, len(binding.Config))
			for key, value := range binding.Config {
				out[i].Config[key] = value
			}
		}
	}
	return out
}

func cloneRosterMCPServers(src []types.MCPServerBinding) []types.MCPServerBinding {
	if len(src) == 0 {
		return nil
	}
	out := make([]types.MCPServerBinding, len(src))
	for i, binding := range src {
		out[i] = binding
		out[i].Args = append([]string(nil), binding.Args...)
		if len(binding.Env) > 0 {
			out[i].Env = make(map[string]string, len(binding.Env))
			for key, value := range binding.Env {
				out[i].Env[key] = value
			}
		}
	}
	return out
}
