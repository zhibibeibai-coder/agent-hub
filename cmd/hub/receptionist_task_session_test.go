package main

import (
	"strings"
	"testing"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestReceptionistForkTaskSessionsClonesEveryRecordedNodeSession(t *testing.T) {
	shell := newSessionTestShell(t)
	researchID := seedTaskSessionNode(t, shell, 1, "research", "researcher", "collect facts", 1200)
	reviewID := seedTaskSessionNode(t, shell, 1, "review", "reviewer", "review facts", 800)

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/fork-task-sessions 1 prepare task-wide follow-up") {
			t.Fatal("expected /fork-task-sessions to be handled")
		}
	})
	if !strings.Contains(out, "session tree fork requested") ||
		!strings.Contains(out, "node research: "+researchID+" ->") ||
		!strings.Contains(out, "node review: "+reviewID+" ->") ||
		!strings.Contains(out, "cloned_sessions: 2") {
		t.Fatalf("task fork output missing all node session lineage:\n%s", out)
	}
	if got := shell.hub.SessionStore().Current("researcher"); got == "" || got == researchID {
		t.Fatalf("expected researcher head to move to cloned session, got %q", got)
	}
	if got := shell.hub.SessionStore().Current("reviewer"); got == "" || got == reviewID {
		t.Fatalf("expected reviewer head to move to cloned session, got %q", got)
	}
}

func TestReceptionistRollbackTaskSessionsRestoresDistinctTaskAgentHeads(t *testing.T) {
	shell := newSessionTestShell(t)
	lowResearchID := seedTaskSessionNode(t, shell, 1, "draft", "researcher", "draft facts", 100)
	researchID := seedTaskSessionNode(t, shell, 1, "research", "researcher", "collect facts", 1200)
	reviewID := seedTaskSessionNode(t, shell, 1, "review", "reviewer", "review facts", 800)
	researchClone := cloneSessionForTest(t, shell, researchID, "less useful research branch")
	reviewClone := cloneSessionForTest(t, shell, reviewID, "less useful review branch")
	if shell.hub.SessionStore().Current("researcher") != researchClone ||
		shell.hub.SessionStore().Current("reviewer") != reviewClone {
		t.Fatal("test setup should move both agent heads to clones")
	}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/rollback-task-sessions 1") {
			t.Fatal("expected /rollback-task-sessions to be handled")
		}
	})
	if !strings.Contains(out, "restored_agents: 2") ||
		!strings.Contains(out, "agent researcher: restored to node research session "+researchID) ||
		!strings.Contains(out, "agent reviewer: restored to node review session "+reviewID) {
		t.Fatalf("task rollback output missing restored agent evidence:\n%s", out)
	}
	if strings.Contains(out, lowResearchID) {
		t.Fatalf("task rollback should choose strongest recorded session per agent, not low-token branch:\n%s", out)
	}
	if shell.hub.SessionStore().Current("researcher") != researchID {
		t.Fatalf("researcher head should roll back to %s", researchID)
	}
	if shell.hub.SessionStore().Current("reviewer") != reviewID {
		t.Fatalf("reviewer head should roll back to %s", reviewID)
	}
}

func TestReceptionistCloneTaskSmartestSessionsUsesParticipatingAgents(t *testing.T) {
	shell := newSessionTestShell(t)
	taskResearchID := seedTaskSessionNode(t, shell, 1, "research", "researcher", "task facts", 200)
	taskReviewID := seedTaskSessionNode(t, shell, 1, "review", "reviewer", "task review", 300)
	bestResearchID := seedAgentSession(t, shell, "researcher", "global best research", 2400, "strong facts")
	bestReviewID := seedAgentSession(t, shell, "reviewer", "global best review", 1800, "strong review")
	bestCoderID := seedAgentSession(t, shell, "coder", "unrelated coding", 5000, "unrelated code")

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/clone-task-smartest-sessions 1 solve this task from best memories") {
			t.Fatal("expected /clone-task-smartest-sessions to be handled")
		}
	})
	if !strings.Contains(out, "Task #1 semantic-score participating sessions cloned.") ||
		!strings.Contains(out, "selection_scope: local_semantic_scorer_v1") ||
		!strings.Contains(out, "agent researcher: "+bestResearchID+" ->") ||
		!strings.Contains(out, "agent reviewer: "+bestReviewID+" ->") ||
		!strings.Contains(out, "semantic_score=") ||
		strings.Contains(out, bestCoderID) ||
		strings.Contains(out, "agent researcher: "+taskResearchID+" ->") ||
		strings.Contains(out, "agent reviewer: "+taskReviewID+" ->") ||
		!strings.Contains(out, "cloned_agents: 2") ||
		strings.Contains(out, "highest-token participating sessions") ||
		strings.Contains(out, "semantic_smartest=true") {
		t.Fatalf("semantic-score task clone should use only participating agents' local scorer sessions:\n%s", out)
	}
}

func TestReceptionistHelpShowsTaskLevelSessionControls(t *testing.T) {
	shell := newSessionTestShell(t)
	help := shell.renderHelp()
	for _, command := range []string{
		"/fork-task-sessions <id> <goal>",
		"/rollback-task-sessions <id>",
		"/clone-task-smartest-sessions <id> <goal>",
		"Clone the local semantic-score sessions for agents that participated in a task",
	} {
		if !strings.Contains(help, command) {
			t.Fatalf("help should advertise %s:\n%s", command, help)
		}
	}
}

func seedTaskSessionNode(t *testing.T, shell *receptionistShell, taskID int, nodeID, agentName, goal string, tokens int) string {
	t.Helper()
	ensureSessionTestTask(t, shell, taskID)
	sessionID := shell.hub.SessionStore().NewSession(agentName, goal)
	if err := shell.hub.SessionStore().Record(sessionID, []types.Message{
		{Role: "assistant", Content: nodeID + " result"},
	}, map[string]string{nodeID: nodeID + " result"}, session.SessionMetrics{
		Tokens:  tokens,
		Model:   agentName + "-model",
		Success: true,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := shell.hub.SessionStore().Snapshot(sessionID, "task-node"); err != nil {
		t.Fatal(err)
	}
	shell.store.Update(taskID, func(task *workOrder) {
		if task.NodeSessions == nil {
			task.NodeSessions = make(map[string]string)
		}
		task.NodeSessions[nodeID] = sessionID
	})
	return sessionID
}

func ensureSessionTestTask(t *testing.T, shell *receptionistShell, taskID int) {
	t.Helper()
	for {
		snapshot := shell.store.Snapshot()
		if snapshot.NextTaskID >= taskID {
			return
		}
		shell.store.Create("completed task session tree", "E:\\repo", receptionistpolicy.RouteDecision{
			TaskType: "deep-research",
			Route:    "dag:three-way-research",
		})
	}
}

func cloneSessionForTest(t *testing.T, shell *receptionistShell, sourceID, goal string) string {
	t.Helper()
	cloneID, err := shell.hub.SessionStore().CloneSession(sourceID, goal)
	if err != nil {
		t.Fatal(err)
	}
	return cloneID
}
