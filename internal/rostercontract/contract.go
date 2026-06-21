package rostercontract

import (
	"fmt"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

const MaxAgents = 20

func Validate(roster []types.AgentSpec) error {
	if len(roster) == 0 {
		return fmt.Errorf("coordinator roster is empty")
	}
	if len(roster) > MaxAgents {
		return fmt.Errorf("coordinator roster has %d agents; max is %d", len(roster), MaxAgents)
	}
	seen := make(map[string]bool, len(roster))
	for i, agent := range roster {
		role := strings.ToLower(strings.TrimSpace(agent.Role))
		if role == "" {
			return fmt.Errorf("agent %d has empty role", i)
		}
		if seen[role] {
			return fmt.Errorf("agent role %q is duplicated", role)
		}
		seen[role] = true
		if strings.TrimSpace(agent.Name) == "" {
			return fmt.Errorf("agent %s has empty name", role)
		}
		if strings.TrimSpace(agent.SystemPrompt) == "" {
			return fmt.Errorf("agent %s has empty system prompt", role)
		}
		if err := validateSkillBindings(role, agent.Skills); err != nil {
			return err
		}
		if err := validateMCPBindings(role, agent.MCPServers); err != nil {
			return err
		}
	}
	return nil
}

func validateSkillBindings(role string, skills []types.SkillBinding) error {
	for i, skill := range skills {
		if strings.TrimSpace(skill.Name) == "" {
			return fmt.Errorf("agent %s skill binding %d has empty name", role, i)
		}
	}
	return nil
}

func validateMCPBindings(role string, servers []types.MCPServerBinding) error {
	for i, server := range servers {
		if strings.TrimSpace(server.Name) == "" {
			return fmt.Errorf("agent %s MCP binding %d has empty name", role, i)
		}
	}
	return nil
}
