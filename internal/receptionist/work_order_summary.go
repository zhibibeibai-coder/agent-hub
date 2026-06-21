package receptionist

import (
	"fmt"
	"sort"
	"strings"
)

func RenderWorkOrderSummary(task *WorkOrder) string {
	if task == nil {
		return "Task not found.\n"
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("Current results for task #%d\n", task.ID))
	b.WriteString(fmt.Sprintf("status: %s | type: %s | route: %s\n", valueOrDash(task.Status), valueOrDash(task.TaskType), valueOrDash(task.Route)))
	if task.Summary != "" {
		b.WriteString("summary: " + task.Summary + "\n")
	}
	appendRunProgress(&b, task)
	appendEvidenceCounts(&b, task)
	appendWorktreeEvidence(&b, task)
	appendNotableNodes(&b, task)
	b.WriteString(RenderNodeReplacements(task))
	appendNextAction(&b, task)
	return b.String()
}

func appendRunProgress(b *strings.Builder, task *WorkOrder) {
	if len(task.NodeRuns) == 0 {
		b.WriteString("node_progress: no node run records yet\n")
		return
	}
	counts := map[string]int{}
	for _, run := range task.NodeRuns {
		status := strings.TrimSpace(run.Status)
		if status == "" {
			status = "unknown"
		}
		counts[status]++
	}
	parts := make([]string, 0, len(counts))
	for _, status := range sortedCountKeys(counts) {
		parts = append(parts, fmt.Sprintf("%s=%d", status, counts[status]))
	}
	b.WriteString("node_progress: " + strings.Join(parts, " | ") + "\n")
}

func appendEvidenceCounts(b *strings.Builder, task *WorkOrder) {
	b.WriteString(fmt.Sprintf(
		"evidence: checkpoints=%d | top_artifacts=%d | node_artifact_groups=%d | memory_proposals=%d | memory_reviews=%d\n",
		len(task.NodeCheckpoints),
		len(task.Artifacts)+len(task.ArtifactRefs),
		len(task.NodeArtifacts)+len(task.NodeArtifactRefs),
		countMemoryProposals(task),
		len(task.MemoryReviews),
	))
	if task.BaselineCheckpointID != "" {
		b.WriteString("baseline_checkpoint: " + task.BaselineCheckpointID + "\n")
	}
}

func appendWorktreeEvidence(b *strings.Builder, task *WorkOrder) {
	if len(task.NodeRuns) == 0 {
		return
	}
	var lines []string
	for _, nodeID := range sortedNodeRunIDs(task.NodeRuns) {
		report := task.NodeRuns[nodeID].Worktree
		if !report.Enabled {
			continue
		}
		status := valueOrDash(report.Status)
		branch := valueOrDash(report.Branch)
		merged := "false"
		if report.Merged {
			merged = "true"
		}
		lines = append(lines, fmt.Sprintf("  %s: status=%s | merged=%s | branch=%s", nodeID, status, merged, branch))
	}
	if len(lines) == 0 {
		return
	}
	b.WriteString("worktrees:\n")
	for _, line := range lines {
		b.WriteString(line + "\n")
	}
}

func appendNotableNodes(b *strings.Builder, task *WorkOrder) {
	if len(task.NodeRuns) == 0 {
		return
	}
	b.WriteString("notable_nodes:\n")
	for _, nodeID := range sortedNodeRunIDs(task.NodeRuns) {
		run := task.NodeRuns[nodeID]
		if run.Status == "completed" && run.Error == "" && !run.Degraded {
			continue
		}
		b.WriteString(fmt.Sprintf("  %s: %s\n", nodeID, renderNodeRun(run)))
	}
}

func appendNextAction(b *strings.Builder, task *WorkOrder) {
	switch task.Status {
	case "waiting":
		b.WriteString("next_action: approve, reject, or refine the proposed plan\n")
	case "queued":
		b.WriteString("next_action: waiting for runner/daemon claim; use /cancel <id> to stop before execution\n")
	case "running":
		b.WriteString("next_action: monitor progress or use /cancel <id> if this run should stop\n")
	case "failed", "interrupted":
		b.WriteString("next_action: inspect failures, then rerun or replace the affected node\n")
	case "completed":
		b.WriteString("next_action: inspect artifacts/checkpoints and decide whether to accept or start a follow-up\n")
	default:
		b.WriteString("next_action: inspect task detail for current state\n")
	}
}

func countMemoryProposals(task *WorkOrder) int {
	total := 0
	for _, proposals := range task.NodeMemoryProposals {
		total += len(proposals)
	}
	return total
}

func sortedCountKeys(src map[string]int) []string {
	keys := make([]string, 0, len(src))
	for key := range src {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
