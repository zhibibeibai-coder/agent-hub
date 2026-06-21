package receptionist

import "testing"

func TestParseDeskActionUnderstandsTaskQuestions(t *testing.T) {
	tests := []struct {
		line   string
		kind   DeskActionKind
		taskID int
	}{
		{line: "why did task 9 stop", kind: DeskActionExplainTask, taskID: 9},
		{line: "show artifacts for task 10", kind: DeskActionShowArtifacts, taskID: 10},
		{line: "show checkpoints for task 11", kind: DeskActionShowCheckpoints, taskID: 11},
		{line: "show failed branch for task 12", kind: DeskActionShowFailures, taskID: 12},
		{line: "stop task 13", kind: DeskActionReject, taskID: 13},
		{line: "show result mailbox", kind: DeskActionShowMailbox},
		{line: "what needs approval", kind: DeskActionShowMailbox},
		{line: "any updates", kind: DeskActionShowEvents},
	}

	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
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
