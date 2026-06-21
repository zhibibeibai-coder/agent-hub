package receptionist

import (
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestApplyTokenPolicyReplacementSuggestionsRecordsVisibleEvidence(t *testing.T) {
	task := &WorkOrder{
		NodeRuns: map[string]orchestrator.NodeRunRecord{
			"research": {
				NodeID: "research",
				TokenPolicy: types.TokenPolicyDecision{
					ReplacementPreference: "consider_replacement",
					Reason:                "history for role researcher is failing or degraded; do not blindly retry",
				},
			},
		},
	}

	ApplyTokenPolicyReplacementSuggestions(task, time.Unix(1, 0))
	ApplyTokenPolicyReplacementSuggestions(task, time.Unix(2, 0))

	if len(task.NodeReplacements) != 1 {
		t.Fatalf("expected one policy suggestion, got %#v", task.NodeReplacements)
	}
	suggestion := task.NodeReplacements[0]
	if suggestion.NodeID != "research" || suggestion.Status != "suggested_by_policy" {
		t.Fatalf("expected visible policy suggestion, got %#v", suggestion)
	}
	if !strings.Contains(RenderWorkOrderSummary(task), "node_replacements:") ||
		!strings.Contains(RenderWorkOrderSummary(task), "suggested_by_policy") {
		t.Fatalf("summary should render policy replacement evidence")
	}
}

func TestAcceptPolicyReplacementSuggestionCreatesPendingRerunIntent(t *testing.T) {
	task := &WorkOrder{
		Status: "failed",
		NodeRuns: map[string]orchestrator.NodeRunRecord{
			"research": {
				NodeID: "research",
				TokenPolicy: types.TokenPolicyDecision{
					ReplacementPreference: "consider_replacement",
					Reason:                "history for role researcher is failing or degraded",
				},
			},
		},
	}

	ApplyTokenPolicyReplacementSuggestions(task, time.Unix(1, 0))
	if err := AcceptPolicyReplacementSuggestion(task, "research", "Rerun research with verified source triangulation.", time.Unix(2, 0)); err != nil {
		t.Fatal(err)
	}

	if len(task.NodeReplacements) != 2 {
		t.Fatalf("expected suggestion plus accepted rerun intent, got %#v", task.NodeReplacements)
	}
	if task.NodeReplacements[0].Status != "accepted_by_user" {
		t.Fatalf("expected policy suggestion to be consumed, got %#v", task.NodeReplacements[0])
	}
	accepted := task.NodeReplacements[1]
	if accepted.Status != "pending_rerun" ||
		accepted.ReplacementGoal != "Rerun research with verified source triangulation." ||
		accepted.Reason != "accepted token policy replacement suggestion" {
		t.Fatalf("expected accepted pending rerun intent, got %#v", accepted)
	}
}

func TestAcceptPolicyReplacementSuggestionRejectsDuplicateAccept(t *testing.T) {
	task := &WorkOrder{
		Status: "failed",
		NodeRuns: map[string]orchestrator.NodeRunRecord{
			"research": {
				NodeID: "research",
				TokenPolicy: types.TokenPolicyDecision{
					ReplacementPreference: "consider_replacement",
					Reason:                "history for role researcher is failing or degraded",
				},
			},
		},
	}

	ApplyTokenPolicyReplacementSuggestions(task, time.Unix(1, 0))
	if err := AcceptPolicyReplacementSuggestion(task, "research", "First accepted replacement.", time.Unix(2, 0)); err != nil {
		t.Fatal(err)
	}
	err := AcceptPolicyReplacementSuggestion(task, "research", "Second accepted replacement.", time.Unix(3, 0))
	if err == nil || !strings.Contains(err.Error(), "already has an accepted token policy replacement") {
		t.Fatalf("expected duplicate accept rejection, got %v", err)
	}
	if pending := countReplacementStatus(task.NodeReplacements, "research", "pending_rerun"); pending != 1 {
		t.Fatalf("duplicate accept must not append another pending rerun, pending=%d replacements=%#v", pending, task.NodeReplacements)
	}
}

func TestAcceptPolicyReplacementSuggestionRejectsMissingSuggestion(t *testing.T) {
	task := &WorkOrder{Status: "failed"}

	err := AcceptPolicyReplacementSuggestion(task, "research", "Try again with better sources.", time.Unix(2, 0))
	if err == nil || !strings.Contains(err.Error(), "no token policy replacement suggestion") {
		t.Fatalf("expected missing suggestion rejection, got %v", err)
	}
	if len(task.NodeReplacements) != 0 {
		t.Fatalf("missing suggestion must not record replacement evidence, got %#v", task.NodeReplacements)
	}
}

func countReplacementStatus(replacements []NodeReplacement, nodeID, status string) int {
	count := 0
	for _, replacement := range replacements {
		if replacement.NodeID == nodeID && replacement.Status == status {
			count++
		}
	}
	return count
}
