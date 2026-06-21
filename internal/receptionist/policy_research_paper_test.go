package receptionist

import "testing"

func TestResearchPaperClarificationAcceptsV1DomainPacks(t *testing.T) {
	goals := []string{
		"generate a reproducible AI paper about retrieval augmented coding agents with local experiments",
		"generate a social science paper studying whether reminder timing affects survey response rates using causal statistics",
		"generate a complex systems paper simulating network contagion thresholds with reproducible local experiments",
	}
	for _, goal := range goals {
		if question, ok := NeedsControlledPaperClarification(goal); ok {
			t.Fatalf("V1 research paper goal should not be blocked by controlled ML comparison clarification:\ngoal: %s\nquestion: %s", goal, question)
		}
	}
}
