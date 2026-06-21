package main

import (
	"os"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func workOrderVaultRefsStatus(hub *orchestrator.Hub) *receptionistpolicy.WorkOrderVaultRefs {
	stats := &receptionistpolicy.WorkOrderVaultRefs{
		ProcessEnvRefs: len(processVaultEnvRefs),
		Redacted:       true,
		Scope:          "local_credential_boundary",
	}
	for _, ref := range processVaultEnvRefs {
		if strings.TrimSpace(os.Getenv(ref.Name)) == "" {
			stats.ProcessEnvUnset++
			continue
		}
		stats.ProcessEnvSet++
	}
	if hub == nil {
		return stats
	}
	mcpRefs := collectMCPVaultRefs(hub.Roster())
	stats.MCPBindingsWithEnv = len(mcpRefs)
	for _, ref := range mcpRefs {
		stats.MCPEnvRefs += len(ref.EnvKeys)
	}
	return stats
}

func workOrderSkillRefsStatus(hub *orchestrator.Hub) *receptionistpolicy.WorkOrderSkillRefs {
	if hub == nil {
		return nil
	}
	roster := hub.Roster()
	bindings, _ := collectRosterSkillBindings(roster)
	if len(bindings) == 0 {
		return &receptionistpolicy.WorkOrderSkillRefs{
			SkillNamesRedacted:  true,
			SkillBodiesRedacted: true,
			Scope:               "local_skill_boundary",
		}
	}
	required := make(map[string]bool, len(bindings))
	for _, binding := range bindings {
		if binding.Required {
			required[binding.Name] = true
		}
	}
	contexts := worker.NewDefaultSkillResolver().ResolveSkills(bindings)
	stats := &receptionistpolicy.WorkOrderSkillRefs{
		DeclaredSkills:      len(bindings),
		AgentsWithSkills:    agentsWithEnabledSkills(roster),
		RequiredSkills:      len(required),
		SkillNamesRedacted:  true,
		SkillBodiesRedacted: true,
		Scope:               "local_skill_boundary",
	}
	for _, ctx := range contexts {
		if ctx.Available {
			stats.AvailableSkills++
			continue
		}
		stats.UnavailableSkills++
		if required[ctx.Name] {
			stats.RequiredUnavailable++
		}
	}
	return stats
}

func agentsWithEnabledSkills(roster []types.AgentSpec) int {
	var count int
	for _, agent := range roster {
		for _, skill := range agent.Skills {
			if skill.Enabled && strings.TrimSpace(skill.Name) != "" {
				count++
				break
			}
		}
	}
	return count
}

func workOrderEnvironmentRefsStatus(pool *worker.Pool, launches []receptionistpolicy.WorkOrderLaunchStatus) *receptionistpolicy.WorkOrderEnvironmentRefs {
	stats := &receptionistpolicy.WorkOrderEnvironmentRefs{
		ProvisioningController: false,
		Redacted:               true,
		Scope:                  "local_environment_boundary",
	}
	if pool != nil {
		snapshot := pool.FleetSnapshot()
		stats.PoolAvailable = true
		stats.PoolSize = snapshot.PoolSize
		stats.RegisteredWorkers = len(snapshot.Workers)
		for _, workerSnapshot := range snapshot.Workers {
			if workerSnapshot.SupportsSandbox {
				stats.SandboxWorkers++
			}
			if workerSnapshot.SupportsGoroutine {
				stats.GoroutineWorkers++
			}
			if workerSnapshot.BackendCapable {
				stats.BackendCapableWorkers++
			}
			if workerSnapshot.BackendBlind {
				stats.BackendBlindWorkers++
			}
		}
	}
	stats.LaunchRecords = len(launches)
	for _, launch := range launches {
		if strings.TrimSpace(launch.ModelOverride) != "" {
			stats.ModelBound++
		}
		if strings.TrimSpace(launch.SessionID) != "" {
			stats.SessionBound++
		}
		if strings.TrimSpace(launch.InputCheckpointID) != "" {
			stats.CheckpointBound++
		}
		if strings.TrimSpace(launch.SandboxTemplate) != "" {
			stats.SandboxTemplateBound++
		}
		if launch.SkillCount > 0 {
			stats.SkillBound++
		}
		if launch.MCPServerCount > 0 {
			stats.MCPBound++
		}
		switch strings.TrimSpace(launch.Harness) {
		case "":
		case "missing":
			stats.MissingHarnesses++
		default:
			stats.FormalHarnesses++
		}
	}
	return stats
}
