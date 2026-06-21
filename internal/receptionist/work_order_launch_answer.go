package receptionist

import (
	"fmt"
	"regexp"
	"strings"
)

var launchRequestPattern = regexp.MustCompile(`launch_request=([A-Za-z0-9._:-]+)`)

func RenderWorkOrderAnswerWithLaunchStatuses(task *WorkOrder, kind DeskActionKind, launches []WorkOrderLaunchStatus) string {
	answer := RenderWorkOrderAnswer(task, kind)
	if kind != DeskActionExplainTask && kind != DeskActionShowFailures {
		return answer
	}
	lines := renderLaunchStatusMatches(task, launches)
	if len(lines) == 0 {
		return answer
	}
	var b strings.Builder
	b.WriteString(answer)
	if !strings.HasSuffix(answer, "\n") {
		b.WriteString("\n")
	}
	b.WriteString("worker_launch_status:\n")
	for _, line := range lines {
		b.WriteString(line)
		b.WriteString("\n")
	}
	return b.String()
}

func renderLaunchStatusMatches(task *WorkOrder, launches []WorkOrderLaunchStatus) []string {
	launchByID := make(map[string]WorkOrderLaunchStatus, len(launches))
	for _, launch := range launches {
		if id := strings.TrimSpace(launch.RequestID); id != "" {
			launchByID[id] = launch
		}
	}
	seen := map[string]struct{}{}
	var lines []string
	for _, id := range launchRequestIDsFromTask(task) {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		launch, ok := launchByID[id]
		if !ok {
			continue
		}
		lines = append(lines, renderLaunchStatusLine(launch))
	}
	return lines
}

func launchRequestIDsFromTask(task *WorkOrder) []string {
	if task == nil || task.Result == nil {
		return nil
	}
	var ids []string
	for _, errText := range task.Result.Errors {
		for _, match := range launchRequestPattern.FindAllStringSubmatch(errText, -1) {
			if len(match) > 1 {
				ids = append(ids, match[1])
			}
		}
	}
	return ids
}

func renderLaunchStatusLine(launch WorkOrderLaunchStatus) string {
	parts := []string{
		fmt.Sprintf("%s: state=%s", launch.RequestID, valueOrDash(launch.State)),
	}
	if launch.WorkerName != "" {
		parts = append(parts, "worker="+launch.WorkerName)
	}
	if launch.Backend != "" {
		parts = append(parts, "backend="+string(launch.Backend))
	}
	if launch.AgentRole != "" {
		parts = append(parts, "role="+compactLaunchField(launch.AgentRole))
	}
	if launch.Harness != "" {
		parts = append(parts, "harness="+compactLaunchField(launch.Harness))
	}
	if launch.CapabilityProfile != "" {
		parts = append(parts, "capabilities="+compactLaunchField(launch.CapabilityProfile))
	}
	if launch.Attempts > 0 {
		parts = append(parts, fmt.Sprintf("attempts=%d", launch.Attempts))
	}
	if lastError := compactLaunchError(launch.LastError, 160); lastError != "" {
		parts = append(parts, "last_error="+lastError)
	}
	return strings.Join(parts, " | ")
}

func compactLaunchError(errText string, limit int) string {
	return compactLaunchText(errText, limit)
}

func compactLaunchField(value string) string {
	value = strings.ReplaceAll(value, "|", "/")
	return compactLaunchText(value, 96)
}

func compactLaunchText(errText string, limit int) string {
	compact := strings.Join(strings.Fields(errText), " ")
	if limit <= 0 || len(compact) <= limit {
		return compact
	}
	if limit <= 3 {
		return compact[:limit]
	}
	return compact[:limit-3] + "..."
}
