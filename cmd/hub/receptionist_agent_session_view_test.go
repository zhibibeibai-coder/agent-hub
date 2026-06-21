package main

import (
	"strings"
	"testing"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestReceptionistAgentSessionsShowsHeadSmartestAndMetrics(t *testing.T) {
	shell := newSessionTestShell(t)
	lowID := seedAgentSession(t, shell, "researcher", "early | shallow search", 100, "weak facts")
	highID := seedAgentSession(t, shell, "researcher", "exhaustive search", 2400, "strong facts")
	checkpointID, err := shell.hub.SessionStore().NewCheckpoint(highID, &session.Checkpoint{
		SessionID:  highID,
		AgentName:  "researcher",
		Goal:       "exhaustive search",
		MemoryIDs:  []string{"mem-alpha", " mem-alpha "},
		TokensUsed: 2400,
		ModelUsed:  "researcher-model",
		Success:    true,
	})
	if err != nil {
		t.Fatal(err)
	}
	currentID := cloneSessionForTest(t, shell, lowID, "current follow-up branch")

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/agent-sessions researcher") {
			t.Fatal("expected /agent-sessions to be handled")
		}
	})

	for _, want := range []string{
		"Agent researcher session states (3)",
		"session_count: 3/10",
		"current_head: " + currentID,
		"semantic_score_session: " + highID,
		"selection_scope: local_semantic_scorer_v1",
		"selection_reason: success",
		"session=" + lowID,
		"goal=early / shallow search",
		"session=" + highID,
		"checkpoint=" + checkpointID,
		"memory_mounts=1",
		"memory_ids=mem-alpha",
		"semantic_score_candidate=true",
		"semantic_score=",
		"tokens=2400",
		"model=researcher-model",
		"session=" + currentID,
		"current_head=true",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("agent session view missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "semantic_smartest=true") {
		t.Fatalf("agent session view must not imply semantic smartest proof:\n%s", out)
	}
}

func TestReceptionistAgentSessionsShowsStateMemoryRefsWithoutCheckpoint(t *testing.T) {
	shell := newSessionTestShell(t)
	sessionID := shell.hub.SessionStore().NewSession("researcher", "cloned memory branch")
	if err := shell.hub.SessionStore().Record(sessionID, []types.Message{
		{Role: "assistant", Content: "facts"},
	}, map[string]string{"research": "facts"}, session.SessionMetrics{
		Tokens:  9,
		Model:   "researcher-model",
		Success: true,
	}); err != nil {
		t.Fatal(err)
	}
	shell.hub.SessionStore().GetNode(sessionID).State.MemoryIDs = []string{"mem|cloned\nid", "mem|cloned id"}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/agent-sessions researcher") {
			t.Fatal("expected /agent-sessions to be handled")
		}
	})
	for _, want := range []string{
		"session=" + sessionID,
		"current_head=true",
		"memory_mounts=1",
		"memory_ids=mem/cloned id",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("agent session state memory refs missing %q:\n%s", want, out)
		}
	}
}

func TestReceptionistAgentSessionsFlagsOverTargetSessionCount(t *testing.T) {
	shell := newSessionTestShell(t)
	var firstID string
	for i := 0; i < 11; i++ {
		id := seedAgentSession(t, shell, "coder", "branch", 100+i, "result")
		if i == 0 {
			firstID = id
		}
	}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/agent-sessions coder") {
			t.Fatal("expected /agent-sessions to be handled")
		}
	})
	for _, want := range []string{"session_count: 11/10", "session_limit: over_target", "retain_sessions=", "trim_candidates=" + firstID} {
		if !strings.Contains(out, want) {
			t.Fatalf("over-target session count should show %q:\n%s", want, out)
		}
	}
}

func TestReceptionistAgentSessionsExplainsMissingAgent(t *testing.T) {
	shell := newSessionTestShell(t)

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/agent-sessions reviewer") {
			t.Fatal("expected /agent-sessions to be handled")
		}
	})
	if !strings.Contains(out, "No recorded session state found for agent reviewer") {
		t.Fatalf("missing agent should be clear:\n%s", out)
	}
}

func TestReceptionistAgentSessionsExplainsUnavailableSessionStore(t *testing.T) {
	shell := &receptionistShell{
		store: receptionistpolicy.NewWorkOrderStore(""),
	}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/agent-sessions researcher") {
			t.Fatal("expected /agent-sessions to be handled")
		}
	})
	if !strings.Contains(out, "Session store is not available") {
		t.Fatalf("missing session store should be clear:\n%s", out)
	}
}

func TestReceptionistHelpShowsAgentSessionView(t *testing.T) {
	shell := newSessionTestShell(t)
	if !strings.Contains(shell.renderHelp(), "/agent-sessions <agent>") {
		t.Fatalf("help should advertise agent session view:\n%s", shell.renderHelp())
	}
}
