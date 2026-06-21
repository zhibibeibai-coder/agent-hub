package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestReceptionistForkSessionClonesTaskNodeSession(t *testing.T) {
	shell := newSessionTestShell(t)
	sourceID := seedTaskNodeSession(t, shell, "research", "collect durable swarm memory")

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/fork-session 1 research investigate only session-store rollback") {
			t.Fatal("expected /fork-session to be handled")
		}
	})
	if !strings.Contains(out, "session cloned") || !strings.Contains(out, "source_session: "+sourceID) {
		t.Fatalf("clone output missing lineage:\n%s", out)
	}

	cloneID := shell.hub.SessionStore().Current("researcher")
	if cloneID == "" || cloneID == sourceID {
		t.Fatalf("expected cloned researcher head, got %q from source %q", cloneID, sourceID)
	}
	clone := shell.hub.SessionStore().GetNode(cloneID)
	if clone == nil || clone.ParentID != "" || clone.State == nil {
		t.Fatalf("expected independent cloned root session, got %#v", clone)
	}
	if clone.State.Goal != "investigate only session-store rollback" ||
		clone.State.AgentName != "researcher" ||
		clone.State.TaskResults["research"] != "session-store facts" ||
		len(clone.State.History) != 1 {
		t.Fatalf("clone did not preserve source state with new goal: %#v", clone.State)
	}
}

func TestReceptionistForkSessionRejectsMissingNodeSession(t *testing.T) {
	shell := newSessionTestShell(t)
	seedTaskNodeSession(t, shell, "research", "collect durable swarm memory")

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/fork-session 1 missing retry from missing node") {
			t.Fatal("expected /fork-session to be handled")
		}
	})
	if !strings.Contains(out, "has no recorded session for node missing") {
		t.Fatalf("missing node output should explain rejection:\n%s", out)
	}
	if got := len(shell.hub.SessionStore().ListSnapshots()); got != 1 {
		t.Fatalf("missing node must not clone sessions, snapshot count=%d", got)
	}
}

func TestReceptionistRollbackSessionRestoresTaskNodeAgentHead(t *testing.T) {
	shell := newSessionTestShell(t)
	sourceID := seedTaskNodeSession(t, shell, "research", "collect durable swarm memory")
	cloneID, err := shell.hub.SessionStore().CloneSession(sourceID, "wander into a less useful branch")
	if err != nil {
		t.Fatal(err)
	}
	if shell.hub.SessionStore().Current("researcher") != cloneID {
		t.Fatalf("test setup should move researcher head to clone %s", cloneID)
	}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/rollback-session 1 research") {
			t.Fatal("expected /rollback-session to be handled")
		}
	})
	if !strings.Contains(out, "session restored") ||
		!strings.Contains(out, "agent: researcher") ||
		!strings.Contains(out, "target_session: "+sourceID) {
		t.Fatalf("rollback output missing target evidence:\n%s", out)
	}
	if shell.hub.SessionStore().Current("researcher") != sourceID {
		t.Fatalf("researcher head should roll back to %s, got %s", sourceID, shell.hub.SessionStore().Current("researcher"))
	}
}

func TestReceptionistCloneSmartestSessionUsesSemanticScoreAgentState(t *testing.T) {
	shell := newSessionTestShell(t)
	lowID := seedAgentSession(t, shell, "researcher", "early search", 100, "weak facts")
	highID := seedAgentSession(t, shell, "researcher", "exhaustive search", 2400, "strong facts")

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/clone-smartest-session researcher write targeted architecture memo") {
			t.Fatal("expected /clone-smartest-session to be handled")
		}
	})
	if !strings.Contains(out, "Semantic-score researcher session cloned") ||
		!strings.Contains(out, "source_session: "+highID) ||
		strings.Contains(out, "source_session: "+lowID) ||
		!strings.Contains(out, "semantic_score: ") ||
		!strings.Contains(out, "selection_reason: success") ||
		!strings.Contains(out, "tokens: 2400") ||
		!strings.Contains(out, "selection_scope: local_semantic_scorer_v1") ||
		strings.Contains(out, "Highest-token researcher session cloned") ||
		strings.Contains(out, "semantic_smartest=true") {
		t.Fatalf("semantic-score clone output should identify local scorer source:\n%s", out)
	}
	cloneID := shell.hub.SessionStore().Current("researcher")
	if cloneID == "" || cloneID == highID || cloneID == lowID {
		t.Fatalf("expected fresh researcher clone head, got %q", cloneID)
	}
	clone := shell.hub.SessionStore().GetNode(cloneID)
	if clone == nil || clone.State == nil ||
		clone.State.Goal != "write targeted architecture memo" ||
		clone.State.TaskResults["summary"] != "strong facts" {
		t.Fatalf("clone should preserve semantic-score source state with new goal, got %#v", clone)
	}
}

func TestReceptionistCloneSmartestSessionRejectsUnknownAgent(t *testing.T) {
	shell := newSessionTestShell(t)

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/clone-smartest-session reviewer inspect new patch") {
			t.Fatal("expected /clone-smartest-session to be handled")
		}
	})
	if !strings.Contains(out, "No recorded session state found for agent reviewer") {
		t.Fatalf("unknown agent should be rejected clearly:\n%s", out)
	}
}

func TestReceptionistHelpShowsSessionControls(t *testing.T) {
	shell := newSessionTestShell(t)
	if !strings.Contains(shell.renderHelp(), "/fork-session <id> <node> <goal>") {
		t.Fatalf("help should advertise fork-session command:\n%s", shell.renderHelp())
	}
	if !strings.Contains(shell.renderHelp(), "/rollback-session <id> <node>") {
		t.Fatalf("help should advertise rollback-session command:\n%s", shell.renderHelp())
	}
	if !strings.Contains(shell.renderHelp(), "/clone-smartest-session <agent> <goal>") {
		t.Fatalf("help should advertise clone-smartest-session command:\n%s", shell.renderHelp())
	}
}

func newSessionTestShell(t *testing.T) *receptionistShell {
	t.Helper()
	return &receptionistShell{
		hub:   orchestrator.NewHub(nil, orchestrator.NewDAGEngine()),
		store: receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json")),
	}
}

func seedTaskNodeSession(t *testing.T, shell *receptionistShell, nodeID, goal string) string {
	t.Helper()
	task := shell.store.Create("completed research", "E:\\repo", receptionistpolicy.RouteDecision{
		TaskType: "deep-research",
		Route:    "dag:three-way-research",
	})
	sessionID := shell.hub.SessionStore().NewSession("researcher", goal)
	if err := shell.hub.SessionStore().Record(sessionID, []types.Message{
		{Role: "assistant", Content: "found session-store facts"},
	}, map[string]string{nodeID: "session-store facts"}, session.SessionMetrics{
		Tokens:  1200,
		Model:   "research-model",
		Success: true,
	}); err != nil {
		t.Fatal(err)
	}
	checkpointID, err := shell.hub.SessionStore().Snapshot(sessionID, "smartest")
	if err != nil {
		t.Fatal(err)
	}
	shell.store.Update(task.ID, func(task *workOrder) {
		task.Status = "completed"
		task.NodeSessions = map[string]string{nodeID: sessionID}
		task.NodeCheckpoints = map[string]string{nodeID: checkpointID}
	})
	return sessionID
}

func seedAgentSession(t *testing.T, shell *receptionistShell, agentName, goal string, tokens int, result string) string {
	t.Helper()
	sessionID := shell.hub.SessionStore().NewSession(agentName, goal)
	if err := shell.hub.SessionStore().Record(sessionID, []types.Message{
		{Role: "assistant", Content: result},
	}, map[string]string{"summary": result}, session.SessionMetrics{
		Tokens:  tokens,
		Model:   agentName + "-model",
		Success: true,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := shell.hub.SessionStore().Snapshot(sessionID, "smartest-candidate"); err != nil {
		t.Fatal(err)
	}
	return sessionID
}
