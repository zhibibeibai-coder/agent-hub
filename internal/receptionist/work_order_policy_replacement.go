package receptionist

import (
	"fmt"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
)

func ApplyTokenPolicyReplacementSuggestions(task *WorkOrder, now time.Time) {
	if task == nil || len(task.NodeRuns) == 0 {
		return
	}
	if now.IsZero() {
		now = time.Now()
	}
	for _, nodeID := range sortedNodeRunIDs(task.NodeRuns) {
		run := task.NodeRuns[nodeID]
		if !wantsReplacementReview(run) || hasReplacementEvidence(task, nodeID) {
			continue
		}
		task.NodeReplacements = append(task.NodeReplacements, NodeReplacement{
			NodeID:          nodeID,
			ReplacementGoal: "Define a replacement goal after semantic review before rerun.",
			Status:          "suggested_by_policy",
			Reason:          tokenPolicyReplacementReason(run),
			CreatedAt:       now,
		})
	}
}

func AcceptPolicyReplacementSuggestion(task *WorkOrder, nodeID, replacementGoal string, now time.Time) error {
	if hasAcceptedPolicyReplacement(task, nodeID) {
		return fmt.Errorf("node %q already has an accepted token policy replacement", strings.TrimSpace(nodeID))
	}
	suggestionIdx := policyReplacementSuggestionIndex(task, nodeID)
	if suggestionIdx < 0 {
		return fmt.Errorf("node %q has no token policy replacement suggestion", strings.TrimSpace(nodeID))
	}
	if err := ApplyNodeReplacement(task, nodeID, replacementGoal, "accepted token policy replacement suggestion", now); err != nil {
		return err
	}
	task.NodeReplacements[suggestionIdx].Status = "accepted_by_user"
	return nil
}

func wantsReplacementReview(run orchestrator.NodeRunRecord) bool {
	return strings.TrimSpace(run.TokenPolicy.ReplacementPreference) == "consider_replacement"
}

func hasReplacementEvidence(task *WorkOrder, nodeID string) bool {
	for _, replacement := range task.NodeReplacements {
		if replacement.NodeID == nodeID {
			return true
		}
	}
	return false
}

func hasPolicyReplacementSuggestion(task *WorkOrder, nodeID string) bool {
	return policyReplacementSuggestionIndex(task, nodeID) >= 0
}

func policyReplacementSuggestionIndex(task *WorkOrder, nodeID string) int {
	if task == nil {
		return -1
	}
	nodeID = strings.TrimSpace(nodeID)
	for i, replacement := range task.NodeReplacements {
		if replacement.NodeID == nodeID && replacement.Status == "suggested_by_policy" {
			return i
		}
	}
	return -1
}

func hasAcceptedPolicyReplacement(task *WorkOrder, nodeID string) bool {
	if task == nil {
		return false
	}
	nodeID = strings.TrimSpace(nodeID)
	for _, replacement := range task.NodeReplacements {
		if replacement.NodeID != nodeID {
			continue
		}
		switch replacement.Status {
		case "accepted_by_user", "pending_rerun", "executed_target_node", "execution_failed":
			return true
		}
	}
	return false
}

func tokenPolicyReplacementReason(run orchestrator.NodeRunRecord) string {
	reason := strings.TrimSpace(run.TokenPolicy.Reason)
	if reason == "" {
		return "token policy requested semantic review before retry"
	}
	return "token policy: " + reason
}
