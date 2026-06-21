package main

import (
	"strings"
	"testing"
)

func TestReceptionistSwarmShowsSessionHeadSemanticScore(t *testing.T) {
	shell := newSessionTestShell(t)
	lowID := seedAgentSession(t, shell, "researcher", "early research", 100, "weak facts")
	seedAgentSession(t, shell, "researcher", "exhaustive research", 2400, "strong facts")
	cloneSessionForTest(t, shell, lowID, "current follow-up branch")
	seedAgentSession(t, shell, "coder", "stable coding state", 900, "working code")

	out := shell.renderSwarm()
	want := "session_heads=2 | semantic_score_candidates=2 | head_on_semantic_score=1 | head_drifted_from_semantic_score=1 | missing_head_state=0 | scope=local_semantic_scorer_v1"
	if !strings.Contains(out, want) {
		t.Fatalf("swarm output missing session head semantic-score summary %q:\n%s", want, out)
	}
	if strings.Contains(out, "semantic_smartest=true") {
		t.Fatalf("swarm output must not imply semantic smartest proof:\n%s", out)
	}
}
