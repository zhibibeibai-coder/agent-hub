package receptionist

import (
	"fmt"
	"strings"
	"time"
)

func RenderWorkOrderTimeline(task *WorkOrder, limit int) string {
	if task == nil || len(task.Timeline) == 0 {
		return ""
	}
	if limit <= 0 || limit > len(task.Timeline) {
		limit = len(task.Timeline)
	}
	start := len(task.Timeline) - limit
	var b strings.Builder
	b.WriteString("timeline:\n")
	for _, event := range task.Timeline[start:] {
		b.WriteString(fmt.Sprintf("  - %s %s", event.At.Format(time.RFC3339), event.Kind))
		if event.Sequence > 0 {
			b.WriteString(fmt.Sprintf(" seq=%d", event.Sequence))
		}
		if event.Status != "" {
			b.WriteString(" status=" + event.Status)
		}
		if event.Summary != "" {
			b.WriteString(" summary=" + truncateTimelineText(event.Summary, 120))
		}
		if event.Waiting != "" {
			b.WriteString(" waiting=" + truncateTimelineText(event.Waiting, 80))
		}
		if event.Error != "" {
			b.WriteString(" error=" + truncateTimelineText(event.Error, 80))
		}
		if event.Detail != "" {
			b.WriteString(" detail=" + event.Detail)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func latestWorkOrderTimelineEvent(task *WorkOrder) (WorkOrderTimelineEvent, bool) {
	if task == nil || len(task.Timeline) == 0 {
		return WorkOrderTimelineEvent{}, false
	}
	return task.Timeline[len(task.Timeline)-1], true
}

func truncateTimelineText(s string, n int) string {
	s = strings.ReplaceAll(strings.TrimSpace(s), "\n", " ")
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
