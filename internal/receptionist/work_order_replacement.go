package receptionist

import (
	"fmt"
	"strings"
	"time"
)

type NodeReplacement struct {
	NodeID          string    `json:"node_id"`
	ReplacementGoal string    `json:"replacement_goal"`
	Status          string    `json:"status"`
	Reason          string    `json:"reason,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

func ApplyNodeReplacement(task *WorkOrder, nodeID, replacementGoal, reason string, now time.Time) error {
	if task == nil {
		return fmt.Errorf("work order is nil")
	}
	nodeID = strings.TrimSpace(nodeID)
	replacementGoal = strings.TrimSpace(replacementGoal)
	if nodeID == "" {
		return fmt.Errorf("replacement node id is required")
	}
	if replacementGoal == "" {
		return fmt.Errorf("replacement goal is required")
	}
	if now.IsZero() {
		now = time.Now()
	}
	replacement := NodeReplacement{
		NodeID:          nodeID,
		ReplacementGoal: replacementGoal,
		Status:          "recorded",
		Reason:          strings.TrimSpace(reason),
		CreatedAt:       now,
	}
	if task.Status == "waiting" {
		if !replacePlanNodeGoal(&task.Plan, nodeID, replacementGoal) {
			return fmt.Errorf("node %q was not found in the proposed plan", nodeID)
		}
		replacement.Status = "applied_to_plan"
		task.Summary = "Node replacement applied to the proposed plan; whole-plan approval is still required."
	} else if task.Status == "running" || task.Status == "queued" || task.Status == "failed" || task.Status == "interrupted" {
		replacement.Status = "pending_rerun"
		task.Summary = "Node replacement recorded; rerun or targeted node execution is required before it affects running work."
	}
	task.NodeReplacements = append(task.NodeReplacements, replacement)
	return nil
}

func replacePlanNodeGoal(plan *WorkOrderPlan, nodeID, replacementGoal string) bool {
	if plan == nil {
		return false
	}
	for i := range plan.Nodes {
		if plan.Nodes[i].ID == nodeID {
			plan.Nodes[i].Goal = replacementGoal
			return true
		}
	}
	return false
}

func cloneNodeReplacements(src []NodeReplacement) []NodeReplacement {
	if len(src) == 0 {
		return nil
	}
	dst := make([]NodeReplacement, len(src))
	copy(dst, src)
	return dst
}

func RenderNodeReplacements(task *WorkOrder) string {
	if task == nil || len(task.NodeReplacements) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("node_replacements:\n")
	for _, repl := range task.NodeReplacements {
		b.WriteString(fmt.Sprintf("  %s: status=%s | goal=%s", repl.NodeID, repl.Status, repl.ReplacementGoal))
		if repl.Reason != "" {
			b.WriteString(" | reason=" + repl.Reason)
		}
		b.WriteString("\n")
	}
	return b.String()
}
