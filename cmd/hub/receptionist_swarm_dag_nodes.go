package main

import (
	"fmt"
	"strings"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type swarmDAGNodeStats struct {
	total            int
	running          int
	completed        int
	failed           int
	sandboxRequired  int
	sandboxBackend   int
	goroutineBackend int
	degraded         int
	recovered        int
	models           map[string]struct{}
}

func (s *receptionistShell) renderSwarmDAGNodesLine() string {
	if s.store == nil {
		return "dag_nodes=unavailable\n"
	}
	stats := summarizeSwarmDAGNodes(s.store.Snapshot())
	return fmt.Sprintf(
		"dag_nodes=%d | running=%d | completed=%d | failed=%d | sandbox_required=%d | sandbox_backend=%d | goroutine_backend=%d | degraded=%d | recovered=%d | models=%d\n",
		stats.total,
		stats.running,
		stats.completed,
		stats.failed,
		stats.sandboxRequired,
		stats.sandboxBackend,
		stats.goroutineBackend,
		stats.degraded,
		stats.recovered,
		len(stats.models),
	)
}

func summarizeSwarmDAGNodes(snapshot receptionistpolicy.WorkOrderSnapshot) swarmDAGNodeStats {
	stats := swarmDAGNodeStats{models: map[string]struct{}{}}
	for _, task := range snapshot.Tasks {
		if task == nil {
			continue
		}
		for _, run := range task.NodeRuns {
			stats.total++
			switch strings.ToLower(strings.TrimSpace(run.Status)) {
			case "running":
				stats.running++
			case "completed":
				stats.completed++
			case "failed":
				stats.failed++
			}
			if run.RequireSandbox {
				stats.sandboxRequired++
			}
			switch run.Backend {
			case types.BackendSandbox:
				stats.sandboxBackend++
			case types.BackendGoroutine:
				stats.goroutineBackend++
			}
			if run.Degraded {
				stats.degraded++
			}
			if run.Recovered {
				stats.recovered++
			}
			if model := strings.TrimSpace(run.Model); model != "" {
				stats.models[model] = struct{}{}
			}
		}
	}
	return stats
}
