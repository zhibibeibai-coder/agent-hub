package worker

import (
	"strings"
	"time"
)

func mergeLaunchRequestStatus(entry WorkerLaunchStatusEntry, req WorkerLaunchRequest, workerName string, now time.Time) WorkerLaunchStatusEntry {
	entry.ID = strings.TrimSpace(req.ID)
	if strings.TrimSpace(workerName) != "" {
		entry.WorkerName = workerName
	}
	if req.Backend != "" {
		entry.Backend = req.Backend
	}
	if req.AgentRole != "" {
		entry.AgentRole = req.AgentRole
		entry.Harness = launchHarnessSummary(req.AgentRole)
		entry.CapabilityProfile = launchCapabilityProfileSummary(req.AgentRole)
	}
	if req.ModelOverride != "" {
		entry.ModelOverride = req.ModelOverride
	}
	if req.SessionID != "" {
		entry.SessionID = req.SessionID
	}
	if req.InputCheckpointID != "" {
		entry.InputCheckpointID = req.InputCheckpointID
	}
	if req.SandboxTemplate != "" {
		entry.SandboxTemplate = req.SandboxTemplate
	}
	entry.SkillCount = len(req.Skills)
	entry.MCPServerCount = len(req.MCPServers)
	if entry.CreatedAt.IsZero() {
		if !req.CreatedAt.IsZero() {
			entry.CreatedAt = req.CreatedAt.UTC()
		} else {
			entry.CreatedAt = now
		}
	}
	return entry
}

func launchHarnessSummary(role string) string {
	if harnessName := HarnessNameForRole(role); harnessName != "" {
		return harnessName
	}
	return "missing"
}

func launchCapabilityProfileSummary(role string) string {
	if labels := CapabilityLabelsForRole(role); len(labels) > 0 {
		return strings.Join(labels, ",")
	}
	return "none"
}
