package session

import (
	"path/filepath"
	"testing"
)

func TestTokenFeedbackPersistsAndReturnsCopy(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.json")
	store := NewStore()
	if err := store.EnablePersistence(path); err != nil {
		t.Fatal(err)
	}
	store.RecordTokenFeedback(TokenFeedback{
		Role:      "coder",
		Model:     "cheap-model",
		Sentiment: "negative",
		Reason:    "regressed tests",
	})

	listed := store.ListTokenFeedback()
	if len(listed) != 1 || listed[0].Reason != "regressed tests" {
		t.Fatalf("expected token feedback, got %#v", listed)
	}
	listed[0].Reason = "mutated"
	if store.ListTokenFeedback()[0].Reason != "regressed tests" {
		t.Fatalf("token feedback list must be copy-isolated")
	}

	reloaded := NewStore()
	if err := reloaded.Load(path); err != nil {
		t.Fatal(err)
	}
	feedback := reloaded.ListTokenFeedback()
	if len(feedback) != 1 || feedback[0].Model != "cheap-model" || feedback[0].Sentiment != "negative" {
		t.Fatalf("expected persisted token feedback, got %#v", feedback)
	}
}
