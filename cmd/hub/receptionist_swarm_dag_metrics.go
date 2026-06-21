package main

import (
	"fmt"
	"strings"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
)

type swarmDAGMetricStats struct {
	nodes           int
	tokenNodes      int
	totalTokens     int
	durationNodes   int
	totalDurationMS int64
	errorNodes      int
	artifacts       int
	memoryProposals int
	retryNodes      int
	retryBudget     int
	attemptNodes    int
	totalAttempts   int
	retryAttempts   int
}

func (s *receptionistShell) renderSwarmDAGMetricsLine() string {
	if s.store == nil {
		return "dag_metrics=unavailable\n"
	}
	stats := summarizeSwarmDAGMetrics(s.store.Snapshot())
	return fmt.Sprintf(
		"dag_metrics_nodes=%d | token_nodes=%d | total_tokens=%d | duration_nodes=%d | total_duration_ms=%d | error_nodes=%d | artifacts=%d | memory_proposals=%d | retry_contract_nodes=%d | retry_budget=%d | attempt_nodes=%d | total_attempts=%d | retry_attempts=%d\n",
		stats.nodes,
		stats.tokenNodes,
		stats.totalTokens,
		stats.durationNodes,
		stats.totalDurationMS,
		stats.errorNodes,
		stats.artifacts,
		stats.memoryProposals,
		stats.retryNodes,
		stats.retryBudget,
		stats.attemptNodes,
		stats.totalAttempts,
		stats.retryAttempts,
	)
}

func summarizeSwarmDAGMetrics(snapshot receptionistpolicy.WorkOrderSnapshot) swarmDAGMetricStats {
	stats := swarmDAGMetricStats{}
	for _, task := range snapshot.Tasks {
		if task == nil {
			continue
		}
		for _, run := range task.NodeRuns {
			stats.nodes++
			if run.Tokens > 0 {
				stats.tokenNodes++
				stats.totalTokens += run.Tokens
			}
			if run.Duration > 0 {
				stats.durationNodes++
				stats.totalDurationMS += run.Duration.Milliseconds()
			}
			if strings.TrimSpace(run.Error) != "" {
				stats.errorNodes++
			}
			stats.artifacts += positiveCount(run.ArtifactCount)
			stats.memoryProposals += positiveCount(run.MemoryProposalCount)
			if run.MaxRetries > 0 {
				stats.retryNodes++
				stats.retryBudget += run.MaxRetries
			}
			if run.Attempts > 0 {
				stats.attemptNodes++
				stats.totalAttempts += run.Attempts
				stats.retryAttempts += positiveCount(run.Attempts - 1)
			}
		}
	}
	return stats
}

func positiveCount(value int) int {
	if value < 0 {
		return 0
	}
	return value
}
