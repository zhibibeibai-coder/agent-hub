package main

import (
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/pipeline"
)

func TestPrintPipelineResultShowsCredibilityRubricScore(t *testing.T) {
	result := &pipeline.PipelineResult{
		Success:         true,
		CompletedStages: 1,
		Acceptance: &pipeline.PaperAcceptance{
			Verdict:              "ACCEPT",
			Score:                30,
			ReproducibilityScore: 5,
		},
	}

	out := captureStdout(t, func() {
		printPipelineResult(result, 1)
	})
	if !strings.Contains(out, "Score: 30/35") {
		t.Fatalf("pipeline output should show the 35-point credibility score:\n%s", out)
	}
	if strings.Contains(out, "Score: 30/25") {
		t.Fatalf("pipeline output should not show the old 25-point score:\n%s", out)
	}
}
