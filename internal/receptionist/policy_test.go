package receptionist

import "testing"

func TestParseDeskActionUnderstandsNaturalLanguageTaskControls(t *testing.T) {
	tests := []struct {
		name   string
		line   string
		kind   DeskActionKind
		taskID int
	}{
		{name: "show task hall", line: "show tasks", kind: DeskActionShowTasks},
		{name: "show specific task", line: "show progress for task 8", kind: DeskActionShowTask, taskID: 8},
		{name: "approve task", line: "approve task 3", kind: DeskActionApprove, taskID: 3},
		{name: "reject task", line: "reject work order 4", kind: DeskActionReject, taskID: 4},
		{name: "rerun task", line: "rerun task 5", kind: DeskActionRerun, taskID: 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			action, ok := ParseDeskAction(tt.line)
			if !ok {
				t.Fatalf("expected desk action for %q", tt.line)
			}
			if action.Kind != tt.kind || action.TaskID != tt.taskID {
				t.Fatalf("unexpected action for %q: %#v", tt.line, action)
			}
		})
	}
}

func TestParseDeskActionDoesNotStealOrdinaryWorkOrders(t *testing.T) {
	ordinaryGoals := []string{
		"build a status dashboard for this project",
		"design a dashboard that shows active, blocked, and completed work",
		"compare AdamW vs SGD and write a paper with experiments",
	}
	for _, goal := range ordinaryGoals {
		if action, ok := ParseDeskAction(goal); ok {
			t.Fatalf("ordinary goal %q should not be parsed as desk action: %#v", goal, action)
		}
	}
}
