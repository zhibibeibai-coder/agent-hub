package receptionist

import "testing"

func TestParseDeskActionUnderstandsNodeReplacement(t *testing.T) {
	tests := []struct {
		line string
		id   int
		node string
		goal string
	}{
		{
			line: "replace node research-a in task 1 with search SEC filings instead",
			id:   1,
			node: "research-a",
			goal: "search SEC filings instead",
		},
		{
			line: "replace task 2 node experiment with use logistic regression baseline",
			id:   2,
			node: "experiment",
			goal: "use logistic regression baseline",
		},
	}

	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			action, ok := ParseDeskAction(tt.line)
			if !ok {
				t.Fatalf("expected replace action for %q", tt.line)
			}
			if action.Kind != DeskActionReplace || action.TaskID != tt.id ||
				action.NodeID != tt.node || action.ReplacementGoal != tt.goal {
				t.Fatalf("unexpected replace action: %#v", action)
			}
		})
	}
}
