package main

import (
	"fmt"
	"strings"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func (s *receptionistShell) renderEnvironments() string {
	launches := workerLaunchStatusesFromEnv()
	if s.pool == nil {
		if len(launches) == 0 {
			return "Worker environment pool is not available for this receptionist.\n"
		}
		return renderEnvironmentInventory(worker.FleetSnapshot{}, launches)
	}
	return renderEnvironmentInventory(s.pool.FleetSnapshot(), launches)
}

func renderEnvironmentInventory(snapshot worker.FleetSnapshot, launches []receptionistpolicy.WorkOrderLaunchStatus) string {
	var b strings.Builder
	b.WriteString("Worker execution environments\n")
	b.WriteString(fmt.Sprintf(
		"pool_size=%d | active=%d | queue_depth=%d | total_dispatched=%d | total_completed=%d | total_failed=%d | peak_queue_depth=%d\n",
		snapshot.PoolSize,
		snapshot.Active,
		snapshot.QueueDepth,
		snapshot.TotalDispatched,
		snapshot.TotalCompleted,
		snapshot.TotalFailed,
		snapshot.PeakQueueDepth,
	))
	if len(snapshot.Workers) == 0 {
		b.WriteString("No worker environments are currently registered.\n")
	} else {
		for _, workerSnapshot := range snapshot.Workers {
			b.WriteString(renderEnvironmentWorkerLine(workerSnapshot))
		}
	}
	if len(launches) == 0 {
		b.WriteString("No worker launch lifecycle records are available.\n")
		return b.String()
	}
	b.WriteString(fmt.Sprintf("Worker launch lifecycle (%d)\n", len(launches)))
	for _, launch := range launches {
		b.WriteString(renderEnvironmentLaunchLine(launch))
	}
	return b.String()
}

func renderEnvironmentWorkerLine(snapshot worker.WorkerSnapshot) string {
	parts := []string{
		"worker=" + blankAs(snapshot.Name, "(unnamed)"),
		"environments=" + joinedOrNone(environmentLabels(snapshot)),
		"backends=" + joinedOrNone(environmentBackends(snapshot)),
		fmt.Sprintf("in_flight=%d", snapshot.InFlight),
		fmt.Sprintf("backend_capable=%t", snapshot.BackendCapable),
	}
	if snapshot.BackendBlind {
		parts = append(parts, "backend_blind=true")
	}
	return strings.Join(parts, " | ") + "\n"
}

func renderEnvironmentLaunchLine(launch receptionistpolicy.WorkOrderLaunchStatus) string {
	parts := []string{
		"request=" + blankAs(launch.RequestID, "(unknown)"),
		"state=" + blankAs(launch.State, "unknown"),
		"worker=" + blankAs(launch.WorkerName, "pending"),
		"backend=" + blankAs(string(launch.Backend), "unknown"),
		fmt.Sprintf("attempts=%d", launch.Attempts),
	}
	if strings.TrimSpace(launch.AgentRole) != "" {
		parts = append(parts, "role="+compactEnvironmentField(launch.AgentRole))
	}
	if strings.TrimSpace(launch.Harness) != "" {
		parts = append(parts, "harness="+compactEnvironmentField(launch.Harness))
	}
	if strings.TrimSpace(launch.CapabilityProfile) != "" {
		parts = append(parts, "capabilities="+compactEnvironmentField(launch.CapabilityProfile))
	}
	if strings.TrimSpace(launch.ModelOverride) != "" {
		parts = append(parts, "model="+compactEnvironmentField(launch.ModelOverride))
	}
	if strings.TrimSpace(launch.SessionID) != "" {
		parts = append(parts, "session="+compactEnvironmentField(launch.SessionID))
	}
	if strings.TrimSpace(launch.InputCheckpointID) != "" {
		parts = append(parts, "input_checkpoint="+compactEnvironmentField(launch.InputCheckpointID))
	}
	if strings.TrimSpace(launch.SandboxTemplate) != "" {
		parts = append(parts, "sandbox_template="+compactEnvironmentField(launch.SandboxTemplate))
	}
	if launch.SkillCount > 0 {
		parts = append(parts, fmt.Sprintf("skills=%d", launch.SkillCount))
	}
	if launch.MCPServerCount > 0 {
		parts = append(parts, fmt.Sprintf("mcp_servers=%d", launch.MCPServerCount))
	}
	if strings.TrimSpace(launch.LastError) != "" {
		parts = append(parts, "last_error="+compactEnvironmentField(launch.LastError))
	}
	return strings.Join(parts, " | ") + "\n"
}

func environmentLabels(snapshot worker.WorkerSnapshot) []string {
	var labels []string
	if snapshot.SupportsSandbox {
		labels = append(labels, "sandbox")
	}
	if snapshot.SupportsGoroutine {
		labels = append(labels, "goroutine")
	}
	if snapshot.BackendBlind {
		labels = append(labels, "legacy")
	}
	return labels
}

func environmentBackends(snapshot worker.WorkerSnapshot) []string {
	names := make([]string, 0, len(snapshot.Backends))
	for _, backend := range snapshot.Backends {
		names = append(names, string(backend))
	}
	return names
}

func compactEnvironmentField(value string) string {
	value = strings.Join(strings.Fields(value), " ")
	value = strings.ReplaceAll(value, "|", "/")
	if len(value) > 96 {
		return value[:96] + "..."
	}
	return value
}
