package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func (s *receptionistShell) renderAgentRoster() string {
	if s.hub == nil {
		return "Coordinator roster is not available for this receptionist.\n"
	}
	roster := s.hub.Roster()
	if len(roster) == 0 {
		return "Coordinator roster is empty or not configured.\n"
	}
	sort.SliceStable(roster, func(i, j int) bool {
		return strings.ToLower(roster[i].Role) < strings.ToLower(roster[j].Role)
	})

	var b strings.Builder
	b.WriteString(fmt.Sprintf("Coordinator agent roster (%d)\n", len(roster)))
	if err := s.hub.RosterValidationError(); err != nil {
		b.WriteString("roster_contract=invalid | error=" + compactEnvironmentField(err.Error()) + "\n")
	} else {
		b.WriteString("roster_contract=ok\n")
	}
	for _, agent := range roster {
		b.WriteString(renderAgentRosterLine(agent))
	}
	return b.String()
}

func renderAgentRosterLine(agent types.AgentSpec) string {
	parts := []string{
		"role=" + blankAs(agent.Role, "(unnamed)"),
		"name=" + blankAs(agent.Name, "(unnamed)"),
		"model=" + blankAs(agent.Model, "default"),
		"harness=" + blankAs(worker.HarnessNameForRole(agent.Role), "missing"),
		"capabilities=" + joinedOrNone(worker.CapabilityLabelsForRole(agent.Role)),
		fmt.Sprintf("retries=%d", agent.MaxRetries),
		"tools=" + joinedOrNone(agent.Tools),
		"skills=" + joinedSkillNames(agent.Skills),
		"mcp=" + joinedMCPNames(agent.MCPServers),
	}
	return strings.Join(parts, " | ") + "\n"
}

func joinedOrNone(values []string) string {
	if len(values) == 0 {
		return "none"
	}
	out := append([]string(nil), values...)
	sort.Strings(out)
	return strings.Join(out, ",")
}

func joinedSkillNames(skills []types.SkillBinding) string {
	names := make([]string, 0, len(skills))
	for _, skill := range skills {
		if skill.Enabled && strings.TrimSpace(skill.Name) != "" {
			names = append(names, skill.Name)
		}
	}
	return joinedOrNone(names)
}

func joinedMCPNames(servers []types.MCPServerBinding) string {
	names := make([]string, 0, len(servers))
	for _, server := range servers {
		if server.Enabled && strings.TrimSpace(server.Name) != "" {
			names = append(names, server.Name)
		}
	}
	return joinedOrNone(names)
}

func blankAs(value, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}
	return value
}
