package tokenpolicy

import "testing"

func TestPolicyChoosesLowerTokenSuccessfulModelFromHistory(t *testing.T) {
	decision := New().Decide(Input{
		Role:            "coder",
		ConfiguredModel: "expensive-model",
		History: []RunMetric{
			{Role: "coder", Model: "expensive-model", Success: true, Tokens: 900, DurationMillis: 90},
			{Role: "coder", Model: "expensive-model", Success: true, Tokens: 800, DurationMillis: 80},
			{Role: "coder", Model: "lean-model", Success: true, Tokens: 220, DurationMillis: 40},
			{Role: "coder", Model: "lean-model", Success: true, Tokens: 200, DurationMillis: 35},
			{Role: "tester", Model: "tester-model", Success: true, Tokens: 1},
		},
	})

	if !decision.Applied || decision.ModelOverride != "lean-model" {
		t.Fatalf("expected lean model override from history, got %#v", decision)
	}
	if decision.CheckpointPreference == "" || decision.Reason == "" || len(decision.Evidence) < 2 {
		t.Fatalf("expected checkpoint preference and evidence, got %#v", decision)
	}
}

func TestPolicyUsesNegativeFeedbackToAvoidModelAndPreferReplacement(t *testing.T) {
	decision := New().Decide(Input{
		Role:            "coder",
		ConfiguredModel: "cheap-model",
		History: []RunMetric{
			{Role: "coder", Model: "cheap-model", Success: true, Tokens: 100, DurationMillis: 10},
			{Role: "coder", Model: "cheap-model", Success: true, Tokens: 120, DurationMillis: 12},
			{Role: "coder", Model: "stable-model", Success: true, Tokens: 180, DurationMillis: 18},
			{Role: "coder", Model: "stable-model", Success: true, Tokens: 170, DurationMillis: 17},
		},
		Feedback: []UserFeedback{{
			Role:      "coder",
			Model:     "cheap-model",
			Sentiment: "negative",
			Reason:    "regressed code quality",
		}},
	})

	if !decision.Applied || decision.ModelOverride != "stable-model" {
		t.Fatalf("expected policy to avoid negatively reviewed model, got %#v", decision)
	}
	foundFeedback := false
	for _, ev := range decision.Evidence {
		if ev.Kind == "user_feedback" && ev.Model == "cheap-model" {
			foundFeedback = true
		}
	}
	if !foundFeedback {
		t.Fatalf("expected user feedback evidence, got %#v", decision.Evidence)
	}
}

func TestPolicyAvoidsBlindRetryWhenHistoryIsFailing(t *testing.T) {
	decision := New().Decide(Input{
		Role: "researcher",
		History: []RunMetric{
			{Role: "researcher", Model: "fast-model", Success: false, Tokens: 600},
			{Role: "researcher", Model: "deep-model", Success: true, Degraded: true, Tokens: 900},
		},
	})

	if !decision.Applied || decision.ModelOverride != "" || decision.RetryPreference != "semantic_review" {
		t.Fatalf("expected failing history to prefer semantic review, got %#v", decision)
	}
	if decision.ReplacementPreference != "consider_replacement" {
		t.Fatalf("expected replacement preference for failing history, got %#v", decision)
	}
}
