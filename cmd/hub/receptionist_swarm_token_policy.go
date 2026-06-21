package main

import (
	"fmt"
	"strings"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type swarmTokenPolicyStats struct {
	decisions              int
	modelOverrides         int
	checkpointPreferences  int
	semanticReviewRetries  int
	replacementSuggestions int
	userFeedbackEvidence   int
}

func (s *receptionistShell) renderSwarmTokenPolicyLine() string {
	if s.store == nil {
		return "token_policy=unavailable\n"
	}
	stats := summarizeSwarmTokenPolicy(s.store.Snapshot())
	return fmt.Sprintf(
		"token_policy_decisions=%d | model_overrides=%d | checkpoint_preferences=%d | semantic_review_retries=%d | replacement_suggestions=%d | user_feedback_evidence=%d | scope=local_partial\n",
		stats.decisions,
		stats.modelOverrides,
		stats.checkpointPreferences,
		stats.semanticReviewRetries,
		stats.replacementSuggestions,
		stats.userFeedbackEvidence,
	)
}

func summarizeSwarmTokenPolicy(snapshot receptionistpolicy.WorkOrderSnapshot) swarmTokenPolicyStats {
	stats := swarmTokenPolicyStats{}
	for _, task := range snapshot.Tasks {
		if task == nil {
			continue
		}
		for _, run := range task.NodeRuns {
			decision := run.TokenPolicy
			if decision.IsZero() {
				continue
			}
			stats.decisions++
			if strings.TrimSpace(decision.ModelOverride) != "" {
				stats.modelOverrides++
			}
			if strings.TrimSpace(decision.CheckpointPreference) != "" {
				stats.checkpointPreferences++
			}
			if strings.TrimSpace(decision.RetryPreference) == "semantic_review" {
				stats.semanticReviewRetries++
			}
			if strings.TrimSpace(decision.ReplacementPreference) == "consider_replacement" {
				stats.replacementSuggestions++
			}
			stats.userFeedbackEvidence += countTokenPolicyEvidence(decision.Evidence, "user_feedback")
		}
	}
	return stats
}

func countTokenPolicyEvidence(evidence []types.TokenPolicyEvidence, kind string) int {
	count := 0
	for _, item := range evidence {
		if strings.TrimSpace(item.Kind) == kind {
			count++
		}
	}
	return count
}
