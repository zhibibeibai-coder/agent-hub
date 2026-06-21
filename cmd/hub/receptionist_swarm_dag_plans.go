package main

import (
	"fmt"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
)

type swarmDAGPlanStats struct {
	nodes           int
	edges           int
	roots           int
	joins           int
	parallelReady   int
	sandboxPlans    int
	checkpointPlans int
	retryNodes      int
	retryBudget     int
}

func (s *receptionistShell) renderSwarmDAGPlansLine() string {
	if s.store == nil {
		return "dag_plans=unavailable\n"
	}
	stats := summarizeSwarmDAGPlans(s.store.Snapshot())
	return fmt.Sprintf(
		"dag_plan_nodes=%d | edges=%d | root_nodes=%d | join_nodes=%d | parallel_ready=%d | sandbox_plans=%d | checkpoint_plans=%d | retry_policy_nodes=%d | retry_budget=%d\n",
		stats.nodes,
		stats.edges,
		stats.roots,
		stats.joins,
		stats.parallelReady,
		stats.sandboxPlans,
		stats.checkpointPlans,
		stats.retryNodes,
		stats.retryBudget,
	)
}

func summarizeSwarmDAGPlans(snapshot receptionistpolicy.WorkOrderSnapshot) swarmDAGPlanStats {
	stats := swarmDAGPlanStats{}
	for _, task := range snapshot.Tasks {
		if task == nil || len(task.Plan.Nodes) == 0 {
			continue
		}
		if task.Plan.RequiresSandbox {
			stats.sandboxPlans++
		}
		if task.Plan.RequiresCheckpoint {
			stats.checkpointPlans++
		}
		for _, node := range task.Plan.Nodes {
			stats.nodes++
			deps := len(node.DependsOn)
			stats.edges += deps
			if deps == 0 {
				stats.roots++
				stats.parallelReady++
			}
			if deps > 1 {
				stats.joins++
			}
			if node.MaxRetries > 0 {
				stats.retryNodes++
				stats.retryBudget += node.MaxRetries
			}
		}
	}
	return stats
}
