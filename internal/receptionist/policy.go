package receptionist

import (
	"regexp"
	"strings"
)

type DeskActionKind string

const (
	DeskActionShowTasks       DeskActionKind = "show_tasks"
	DeskActionShowTask        DeskActionKind = "show_task"
	DeskActionShowMailbox     DeskActionKind = "show_mailbox"
	DeskActionShowEvents      DeskActionKind = "show_events"
	DeskActionExplainTask     DeskActionKind = "explain_task"
	DeskActionShowArtifacts   DeskActionKind = "show_artifacts"
	DeskActionShowCheckpoints DeskActionKind = "show_checkpoints"
	DeskActionShowFailures    DeskActionKind = "show_failures"
	DeskActionSummarizeTask   DeskActionKind = "summarize_task"
	DeskActionApprove         DeskActionKind = "approve"
	DeskActionReject          DeskActionKind = "reject"
	DeskActionCancel          DeskActionKind = "cancel"
	DeskActionReplace         DeskActionKind = "replace"
	DeskActionRerun           DeskActionKind = "rerun"
	DeskActionHelp            DeskActionKind = "help"
	DeskActionExit            DeskActionKind = "exit"
)

type DeskAction struct {
	Kind            DeskActionKind
	TaskID          int
	NodeID          string
	ReplacementGoal string
}

type RouteDecision struct {
	TaskType string
	Route    string
}

var taskIDPattern = regexp.MustCompile(`(?i)(?:#|task\s*|work\s*order\s*)?(\d+)`)

func ClassifyWorkOrder(goal string) RouteDecision {
	lower := strings.ToLower(goal)
	switch {
	case containsAny(lower, []string{"paper", "experiment"}):
		return RouteDecision{TaskType: "research-paper", Route: "pipeline:science-paper"}
	case containsAny(lower, []string{"ppt", "slides", "presentation"}):
		return RouteDecision{TaskType: "presentation", Route: "pipeline:science-paper"}
	case containsAny(lower, []string{"report", "research"}):
		return RouteDecision{TaskType: "deep-research", Route: "dag:three-way-research"}
	case containsAny(lower, []string{"documentation", "docs"}):
		return RouteDecision{TaskType: "documentation", Route: "hub:auto"}
	case containsAny(lower, []string{"bug", "code", "repo", "refactor"}):
		return RouteDecision{TaskType: "software-development", Route: "dag:software-watch"}
	case containsAny(lower, []string{"compare"}):
		return RouteDecision{TaskType: "deep-research", Route: "dag:three-way-research"}
	default:
		return RouteDecision{TaskType: "general", Route: "hub:auto"}
	}
}

func NeedsClarification(line string) (string, bool) {
	trimmed := strings.TrimSpace(line)
	lower := strings.ToLower(trimmed)
	ambiguousMarkers := []string{
		"continue this", "continue that", "do that one", "the other one", "same as before",
	}
	for _, marker := range ambiguousMarkers {
		if strings.Contains(trimmed, marker) || strings.Contains(lower, marker) {
			return "I need one clarification first: which specific task are you referring to, and what deliverable should this run produce?", true
		}
	}
	if len([]rune(trimmed)) < 6 {
		return "This goal is too short to dispatch safely. Please add one sentence describing the concrete deliverable you want.", true
	}
	return "", false
}

func NeedsControlledPaperClarification(line string) (string, bool) {
	decision := ClassifyWorkOrder(line)
	if decision.TaskType != "research-paper" || decision.Route != "pipeline:science-paper" {
		return "", false
	}
	lower := strings.ToLower(strings.TrimSpace(line))
	if !containsAny(lower, []string{"paper", "experiment", "algorithm", "model", "ml", "machine learning"}) {
		return "This looks like a paper task, but the ML/algorithm experiment target is not explicit. Please name the two methods/models to compare, or the ML method to validate.", true
	}
	if matchesV1ResearchPaperDomain(lower) {
		return "", false
	}
	if !containsAny(lower, []string{"vs", "versus", "compare"}) {
		return "Phase 2 paper acceptance is limited to controlled ML/algorithm comparison tasks. Please phrase it like: generate a paper comparing AdamW vs SGD, with local experiments, architecture diagram, and score report.", true
	}
	return "", false
}

func matchesV1ResearchPaperDomain(lower string) bool {
	return containsAny(lower, []string{
		"ai", "computer science", "coding agent", "retrieval augmented",
		"social science", "causal", "statistics", "survey",
		"complex systems", "network", "simulation", "simulating",
	})
}

func NeedsApproval(goal string) (string, bool) {
	lower := strings.ToLower(goal)
	dangerousPatterns := []struct {
		pattern string
		reason  string
	}{
		{"delete", "delete operation can be irreversible"},
		{"rm -rf", "recursive delete can be irreversible"},
		{"drop table", "database destructive operation"},
		{"deploy", "deployment has external side effects"},
		{"publish", "publishing has external side effects"},
		{"push", "pushing changes has external side effects"},
		{"send email", "sending email has external side effects"},
	}
	for _, dp := range dangerousPatterns {
		if strings.Contains(lower, dp.pattern) {
			return dp.reason, true
		}
	}
	return "", false
}

func ShouldAutoResume(status, waitingOn string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "queued", "running":
		return strings.TrimSpace(waitingOn) == ""
	default:
		return false
	}
}

func ParseDeskAction(line string) (DeskAction, bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return DeskAction{}, false
	}
	lower := strings.ToLower(trimmed)

	switch {
	case containsAny(lower, []string{"help", "how do i use", "what can i say"}):
		return DeskAction{Kind: DeskActionHelp}, true
	case lower == "exit" || lower == "quit":
		return DeskAction{Kind: DeskActionExit}, true
	}

	if action, ok := parseReplaceDeskAction(trimmed); ok {
		return action, true
	}

	taskID, hasTaskID := extractTaskID(trimmed)
	if !hasTaskID && isMailboxRequest(lower) {
		return DeskAction{Kind: DeskActionShowMailbox}, true
	}
	if !hasTaskID && isEventRequest(lower) {
		return DeskAction{Kind: DeskActionShowEvents}, true
	}
	if !hasTaskID && isTaskHallRequest(lower) {
		return DeskAction{Kind: DeskActionShowTasks}, true
	}

	if hasTaskID {
		switch {
		case containsAny(lower, []string{"approve", "allow", "dispatch"}):
			return DeskAction{Kind: DeskActionApprove, TaskID: taskID}, true
		case strings.Contains(lower, "cancel"):
			return DeskAction{Kind: DeskActionCancel, TaskID: taskID}, true
		case containsAny(lower, []string{"summary", "summarize", "current results", "current result"}):
			return DeskAction{Kind: DeskActionSummarizeTask, TaskID: taskID}, true
		case containsAny(lower, []string{"failed branch", "failure branch", "failed node", "failure"}):
			return DeskAction{Kind: DeskActionShowFailures, TaskID: taskID}, true
		case containsAny(lower, []string{"artifact", "artifacts", "output file", "outputs", "deliverable", "result file"}):
			return DeskAction{Kind: DeskActionShowArtifacts, TaskID: taskID}, true
		case containsAny(lower, []string{"checkpoint", "checkpoints", "session", "lineage"}):
			return DeskAction{Kind: DeskActionShowCheckpoints, TaskID: taskID}, true
		case containsAny(lower, []string{"why", "stopped", "blocked", "failed", "error", "what happened"}):
			return DeskAction{Kind: DeskActionExplainTask, TaskID: taskID}, true
		case containsAny(lower, []string{"reject", "stop"}):
			return DeskAction{Kind: DeskActionReject, TaskID: taskID}, true
		case containsAny(lower, []string{"rerun", "retry", "run again"}):
			return DeskAction{Kind: DeskActionRerun, TaskID: taskID}, true
		case containsAny(lower, []string{"show", "open", "expand", "detail", "progress", "task", "work order", "鐏炴洖绱戞禒璇插"}):
			return DeskAction{Kind: DeskActionShowTask, TaskID: taskID}, true
		}
	}
	if isTaskHallRequest(lower) {
		return DeskAction{Kind: DeskActionShowTasks}, true
	}
	return DeskAction{}, false
}

func isMailboxRequest(lower string) bool {
	return containsAny(lower, []string{
		"mailbox",
		"inbox",
		"what finished",
		"what completed",
		"what failed",
		"what needs approval",
		"pending approval",
		"completed tasks",
		"failed tasks",
		"result mailbox",
		"delivery mailbox",
	})
}

func isEventRequest(lower string) bool {
	return containsAny(lower, []string{
		"events",
		"notifications",
		"what changed",
		"what happened recently",
		"any updates",
		"recent updates",
		"new progress",
		"work order events",
	})
}

func isTaskHallRequest(lower string) bool {
	if lower == "status" || lower == "progress" || lower == "tasks" {
		return true
	}
	return containsAny(lower, []string{
		"task hall",
		"show tasks",
		"list tasks",
		"all tasks",
		"task list",
		"what is running",
		"what's running",
		"show progress",
		"閻婀呮禒璇插",
	})
}

func containsAny(s string, needles []string) bool {
	for _, needle := range needles {
		if strings.Contains(s, needle) {
			return true
		}
	}
	return false
}

func extractTaskID(line string) (int, bool) {
	m := taskIDPattern.FindStringSubmatch(line)
	if len(m) != 2 {
		return 0, false
	}
	id := 0
	for _, r := range m[1] {
		id = id*10 + int(r-'0')
	}
	if id <= 0 {
		return 0, false
	}
	return id, true
}
