package main

import receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"

func workOrderDAGPlansStatus(snapshot receptionistpolicy.WorkOrderSnapshot) *receptionistpolicy.WorkOrderDAGPlans {
	stats := summarizeSwarmDAGPlans(snapshot)
	return &receptionistpolicy.WorkOrderDAGPlans{
		Nodes:               stats.nodes,
		Edges:               stats.edges,
		RootNodes:           stats.roots,
		JoinNodes:           stats.joins,
		ParallelReady:       stats.parallelReady,
		SandboxPlans:        stats.sandboxPlans,
		CheckpointPlans:     stats.checkpointPlans,
		RetryPolicyNodes:    stats.retryNodes,
		RetryBudget:         stats.retryBudget,
		PlanDetailsRedacted: true,
		Scope:               "local_plan_shape",
	}
}

func workOrderPipelineTemplatesStatus() *receptionistpolicy.WorkOrderPipelineTemplates {
	entries, err := loadPipelineCatalog(resolvePipelineCatalogRoot())
	if err != nil {
		return &receptionistpolicy.WorkOrderPipelineTemplates{
			DetailsRedacted: true,
			Scope:           "local_pipeline_catalog_unavailable",
		}
	}
	stats := summarizePipelineCatalog(entries)
	return &receptionistpolicy.WorkOrderPipelineTemplates{
		Templates:       stats.templates,
		DAGTemplates:    stats.dags,
		StagePipelines:  stats.stages,
		Unreadable:      stats.unreadable,
		DetailsRedacted: true,
		Scope:           "local_pipeline_catalog",
	}
}

func workOrderDAGNodesStatus(snapshot receptionistpolicy.WorkOrderSnapshot) *receptionistpolicy.WorkOrderDAGNodes {
	stats := summarizeSwarmDAGNodes(snapshot)
	return &receptionistpolicy.WorkOrderDAGNodes{
		Total:            stats.total,
		Running:          stats.running,
		Completed:        stats.completed,
		Failed:           stats.failed,
		SandboxRequired:  stats.sandboxRequired,
		SandboxBackend:   stats.sandboxBackend,
		GoroutineBackend: stats.goroutineBackend,
		Degraded:         stats.degraded,
		Recovered:        stats.recovered,
		Models:           len(stats.models),
	}
}

func workOrderDAGMetricsStatus(snapshot receptionistpolicy.WorkOrderSnapshot) *receptionistpolicy.WorkOrderDAGMetrics {
	stats := summarizeSwarmDAGMetrics(snapshot)
	return &receptionistpolicy.WorkOrderDAGMetrics{
		Nodes:              stats.nodes,
		TokenNodes:         stats.tokenNodes,
		TotalTokens:        stats.totalTokens,
		DurationNodes:      stats.durationNodes,
		TotalDurationMS:    stats.totalDurationMS,
		ErrorNodes:         stats.errorNodes,
		Artifacts:          stats.artifacts,
		MemoryProposals:    stats.memoryProposals,
		RetryContractNodes: stats.retryNodes,
		RetryBudget:        stats.retryBudget,
		AttemptNodes:       stats.attemptNodes,
		TotalAttempts:      stats.totalAttempts,
		RetryAttempts:      stats.retryAttempts,
	}
}

func workOrderModelEfficiencyStatus(snapshot receptionistpolicy.WorkOrderSnapshot) *receptionistpolicy.WorkOrderModelEfficiency {
	stats := summarizeSwarmModelEfficiency(snapshot)
	return &receptionistpolicy.WorkOrderModelEfficiency{
		Profiles:              stats.profiles,
		TokenTrackedModels:    stats.tokenTrackedModels,
		LowestAvgTokens:       stats.lowestAvgTokens,
		SuccessTrackedModels:  stats.successTrackedModels,
		HighestSuccessRatePct: stats.highestSuccessRatePct,
		ModelNamesRedacted:    true,
		Scope:                 "local_ledger_proxy",
	}
}

func workOrderTokenPolicyStatus(snapshot receptionistpolicy.WorkOrderSnapshot) *receptionistpolicy.WorkOrderTokenPolicy {
	stats := summarizeSwarmTokenPolicy(snapshot)
	return &receptionistpolicy.WorkOrderTokenPolicy{
		Decisions:              stats.decisions,
		ModelOverrides:         stats.modelOverrides,
		CheckpointPreferences:  stats.checkpointPreferences,
		SemanticReviewRetries:  stats.semanticReviewRetries,
		ReplacementSuggestions: stats.replacementSuggestions,
		UserFeedbackEvidence:   stats.userFeedbackEvidence,
		DetailsRedacted:        true,
		Scope:                  "local_partial",
	}
}
