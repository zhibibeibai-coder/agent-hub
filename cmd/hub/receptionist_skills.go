package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func (s *receptionistShell) renderSkills() string {
	if s.hub == nil {
		return "Coordinator skill roster is not available for this receptionist.\n"
	}
	roster := s.hub.Roster()
	if len(roster) == 0 {
		return "Coordinator roster is empty or not configured.\n"
	}
	bindings, declaredBy := collectRosterSkillBindings(roster)
	if len(bindings) == 0 {
		return "No enabled skills are declared in the Coordinator roster.\n"
	}
	contexts := worker.NewDefaultSkillResolver().ResolveSkills(bindings)
	return renderSkillInventory(bindings, declaredBy, contexts)
}

func collectRosterSkillBindings(roster []types.AgentSpec) ([]types.SkillBinding, map[string][]string) {
	declaredBy := make(map[string][]string)
	required := make(map[string]bool)
	for _, agent := range roster {
		role := blankAs(agent.Role, agent.Name)
		for _, skill := range agent.Skills {
			name := strings.TrimSpace(skill.Name)
			if name == "" || !skill.Enabled {
				continue
			}
			declaredBy[name] = appendUniqueString(declaredBy[name], role)
			required[name] = required[name] || skill.Required
		}
	}
	names := make([]string, 0, len(declaredBy))
	for name := range declaredBy {
		names = append(names, name)
	}
	sort.Strings(names)
	bindings := make([]types.SkillBinding, 0, len(names))
	for _, name := range names {
		sort.Strings(declaredBy[name])
		bindings = append(bindings, types.SkillBinding{Name: name, Enabled: true, Required: required[name]})
	}
	return bindings, declaredBy
}

func renderSkillInventory(bindings []types.SkillBinding, declaredBy map[string][]string, contexts []harness.SkillContext) string {
	contextByName := make(map[string]harness.SkillContext, len(contexts))
	for _, ctx := range contexts {
		contextByName[ctx.Name] = ctx
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Coordinator declared skills (%d)\n", len(bindings)))
	for _, binding := range bindings {
		ctx := contextByName[binding.Name]
		parts := []string{
			"skill=" + binding.Name,
			"declared_by=" + joinedOrNone(declaredBy[binding.Name]),
		}
		if binding.Required {
			parts = append(parts, "required=true")
		}
		if ctx.Available {
			parts = append(parts, "status=available")
			parts = append(parts, "source="+blankAs(ctx.Source, "unknown"))
			if strings.TrimSpace(ctx.Description) != "" {
				parts = append(parts, "description="+compactSkillField(ctx.Description))
			}
		} else {
			parts = append(parts, "status=unavailable")
			parts = append(parts, "error="+compactSkillField(blankAs(ctx.Error, "not materialized")))
		}
		b.WriteString(strings.Join(parts, " | ") + "\n")
	}
	return b.String()
}

func compactSkillField(value string) string {
	value = strings.Join(strings.Fields(value), " ")
	value = strings.ReplaceAll(value, "|", "/")
	if len(value) > 96 {
		return value[:96] + "..."
	}
	if value == "" {
		return "none"
	}
	return value
}

func appendUniqueString(values []string, value string) []string {
	value = strings.TrimSpace(value)
	if value == "" {
		value = "(unnamed)"
	}
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}
