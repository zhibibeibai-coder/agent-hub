package tokenpolicy

import "testing"

func TestPolicyUsesDurationWhenTokenAveragesTie(t *testing.T) {
	decision := New().Decide(Input{
		Role:            "coder",
		ConfiguredModel: "slow-model",
		History: []RunMetric{
			{Role: "coder", Model: "slow-model", Success: true, Tokens: 200, DurationMillis: 900},
			{Role: "coder", Model: "slow-model", Success: true, Tokens: 200, DurationMillis: 800},
			{Role: "coder", Model: "fast-model", Success: true, Tokens: 200, DurationMillis: 120},
			{Role: "coder", Model: "fast-model", Success: true, Tokens: 200, DurationMillis: 100},
		},
	})

	if !decision.Applied || decision.ModelOverride != "fast-model" {
		t.Fatalf("expected faster model when token cost ties, got %#v", decision)
	}
	foundDurationEvidence := false
	for _, evidence := range decision.Evidence {
		if evidence.Kind == "history" && evidence.Model == "fast-model" && evidence.DurationMillis == 110 {
			foundDurationEvidence = true
		}
	}
	if !foundDurationEvidence {
		t.Fatalf("expected duration evidence for selected model, got %#v", decision.Evidence)
	}
}
