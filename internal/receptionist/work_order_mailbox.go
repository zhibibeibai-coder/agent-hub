package receptionist

import (
	"fmt"
	"strings"
)

func RenderWorkOrderMailbox(snapshot WorkOrderSnapshot) string {
	groups := map[string][]*WorkOrder{
		"completed": {},
		"failed":    {},
		"waiting":   {},
		"running":   {},
		"queued":    {},
	}
	for _, task := range snapshot.Tasks {
		if task == nil {
			continue
		}
		switch task.Status {
		case "completed":
			groups["completed"] = append(groups["completed"], task)
		case "failed", "interrupted":
			groups["failed"] = append(groups["failed"], task)
		case "waiting":
			groups["waiting"] = append(groups["waiting"], task)
		case "running":
			groups["running"] = append(groups["running"], task)
		case "queued":
			groups["queued"] = append(groups["queued"], task)
		}
	}

	var b strings.Builder
	b.WriteString("=== Result Mailbox ===\n")
	b.WriteString(fmt.Sprintf("completed: %d | failed: %d | waiting: %d | running: %d | queued: %d\n",
		len(groups["completed"]), len(groups["failed"]), len(groups["waiting"]), len(groups["running"]), len(groups["queued"])))
	appendMailboxGroup(&b, "Completed", groups["completed"])
	appendMailboxGroup(&b, "Failed / Needs Inspection", groups["failed"])
	appendMailboxGroup(&b, "Waiting For Approval", groups["waiting"])
	appendMailboxGroup(&b, "Running", groups["running"])
	appendMailboxGroup(&b, "Queued", groups["queued"])
	return b.String()
}

func appendMailboxGroup(b *strings.Builder, title string, tasks []*WorkOrder) {
	if len(tasks) == 0 {
		return
	}
	b.WriteString("\n")
	b.WriteString(title)
	b.WriteString("\n")
	for _, task := range tasks {
		b.WriteString(fmt.Sprintf("#%d %s\n", task.ID, truncateForMailbox(task.Goal, 72)))
		switch {
		case task.WaitingOn != "":
			b.WriteString(fmt.Sprintf("  waiting_on: %s\n", task.WaitingOn))
		case task.Err != "":
			b.WriteString(fmt.Sprintf("  error: %s\n", task.Err))
		case task.Summary != "":
			b.WriteString(fmt.Sprintf("  summary: %s\n", task.Summary))
		}
		if len(task.Artifacts) > 0 {
			b.WriteString(fmt.Sprintf("  artifacts: %d recorded\n", len(task.Artifacts)))
		}
		if len(task.NodeArtifacts) > 0 {
			b.WriteString(fmt.Sprintf("  node_artifacts: %d node(s)\n", len(task.NodeArtifacts)))
		}
		if len(task.NodeRuns) > 0 {
			b.WriteString(fmt.Sprintf("  node_runs: %d recorded\n", len(task.NodeRuns)))
		}
		if len(task.MemoryReviews) > 0 {
			approved := 0
			for _, review := range task.MemoryReviews {
				if review.Approved {
					approved++
				}
			}
			b.WriteString(fmt.Sprintf("  memory_reviews: %d total, %d approved\n", len(task.MemoryReviews), approved))
		}
		if task.SessionID != "" {
			b.WriteString(fmt.Sprintf("  session: %s | checkpoints: %d\n", task.SessionID, len(task.NodeCheckpoints)))
		}
		if event, ok := latestWorkOrderTimelineEvent(task); ok {
			b.WriteString(fmt.Sprintf("  latest_event: %s status=%s\n", event.Kind, event.Status))
		}
	}
}

func truncateForMailbox(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
