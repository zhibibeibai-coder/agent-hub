package main

import (
	"context"
	"os"
	"sort"
	"strings"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func workerLaunchStatusesFromEnv() []receptionistpolicy.WorkOrderLaunchStatus {
	return workerLaunchStatuses(os.Getenv("WORKER_LAUNCH_STATUS_PATH"))
}

func workerLaunchStatuses(path string) []receptionistpolicy.WorkOrderLaunchStatus {
	if strings.TrimSpace(path) == "" {
		return nil
	}
	entries, err := worker.NewWorkerLaunchStatusStore(path).LoadEntries(context.Background())
	if err != nil || len(entries) == 0 {
		return nil
	}
	ids := make([]string, 0, len(entries))
	for id := range entries {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]receptionistpolicy.WorkOrderLaunchStatus, 0, len(ids))
	for _, id := range ids {
		entry := entries[id]
		out = append(out, receptionistpolicy.WorkOrderLaunchStatus{
			RequestID:         entry.ID,
			State:             entry.State,
			WorkerName:        entry.WorkerName,
			Backend:           entry.Backend,
			AgentRole:         entry.AgentRole,
			Harness:           entry.Harness,
			CapabilityProfile: entry.CapabilityProfile,
			ModelOverride:     entry.ModelOverride,
			SessionID:         entry.SessionID,
			InputCheckpointID: entry.InputCheckpointID,
			SandboxTemplate:   entry.SandboxTemplate,
			SkillCount:        entry.SkillCount,
			MCPServerCount:    entry.MCPServerCount,
			Attempts:          entry.Attempts,
			LastError:         entry.LastError,
			CreatedAt:         entry.CreatedAt,
			UpdatedAt:         entry.UpdatedAt,
			LaunchedAt:        entry.LaunchedAt,
			AdmittedAt:        entry.AdmittedAt,
			RetiringAt:        entry.RetiringAt,
			RetiredAt:         entry.RetiredAt,
		})
	}
	return out
}
