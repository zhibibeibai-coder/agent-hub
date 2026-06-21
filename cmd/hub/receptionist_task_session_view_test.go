package main

import (
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/session"
)

func TestReceptionistTaskSessionsShowsAgentHeadsAndCheckpointMetrics(t *testing.T) {
	shell := newSessionTestShell(t)
	sessionID := seedTaskNodeSession(t, shell, "research", "collect | durable swarm memory")
	checkpointID, err := shell.hub.SessionStore().NewCheckpoint(sessionID, &session.Checkpoint{
		SessionID:  sessionID,
		AgentName:  "researcher",
		Goal:       "collect | durable swarm memory",
		MemoryIDs:  []string{"mem|unsafe\nid", "mem|unsafe id"},
		TokensUsed: 1200,
		ModelUsed:  "research-model",
		Success:    true,
	})
	if err != nil {
		t.Fatal(err)
	}
	currentHead := cloneSessionForTest(t, shell, sessionID, "new branch after task completion")
	shell.store.Update(1, func(task *workOrder) {
		task.NodeCheckpoints["research"] = checkpointID
		task.NodeRuns = map[string]orchestrator.NodeRunRecord{"research": {
			NodeID:             "research",
			AgentRole:          "researcher",
			Status:             "completed",
			OutputSessionID:    sessionID,
			OutputCheckpointID: checkpointID,
			Model:              "research-model",
			Tokens:             1200,
			Success:            true,
			Duration:           2 * time.Second,
		}}
	})

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/task-sessions 1") {
			t.Fatal("expected /task-sessions to be handled")
		}
	})

	for _, want := range []string{
		"Task #1 session/checkpoint view",
		"node=research",
		"session=" + sessionID,
		"checkpoint=" + checkpointID,
		"memory_mounts=1",
		"memory_ids=mem/unsafe id",
		"agent=researcher",
		"head=" + currentHead,
		"goal=collect / durable swarm memory",
		"model=research-model",
		"tokens=1200",
		"status=completed",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("task session view missing %q:\n%s", want, out)
		}
	}
}

func TestReceptionistTaskSessionsShowsStateMemoryRefsWithoutCheckpoint(t *testing.T) {
	shell := newSessionTestShell(t)
	sessionID := seedTaskNodeSession(t, shell, "research", "state memory branch")
	shell.hub.SessionStore().GetNode(sessionID).State.MemoryIDs = []string{"mem|task\nid", "mem|task id"}
	shell.store.Update(1, func(task *workOrder) {
		delete(task.NodeCheckpoints, "research")
	})

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/task-sessions 1") {
			t.Fatal("expected /task-sessions to be handled")
		}
	})
	for _, want := range []string{
		"node=research",
		"session=" + sessionID,
		"memory_mounts=1",
		"memory_ids=mem/task id",
		"agent=researcher",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("task session state memory refs missing %q:\n%s", want, out)
		}
	}
}

func TestReceptionistTaskSessionsShowsMissingSessionState(t *testing.T) {
	shell := newSessionTestShell(t)
	shell.store.Create("task with stale session ref", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})
	shell.store.Update(1, func(task *workOrder) {
		task.NodeSessions = map[string]string{"review": "session-missing"}
		task.NodeCheckpoints = map[string]string{"review": "ckpt-review"}
	})

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/task-sessions 1") {
			t.Fatal("expected /task-sessions to be handled")
		}
	})
	for _, want := range []string{"node=review", "session=session-missing", "checkpoint=ckpt-review", "session_state=missing"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing-state view should contain %q:\n%s", want, out)
		}
	}
}

func TestReceptionistTaskSessionsExplainsEmptyTask(t *testing.T) {
	shell := newSessionTestShell(t)
	shell.store.Create("empty task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/task-sessions 1") {
			t.Fatal("expected /task-sessions to be handled")
		}
	})
	if !strings.Contains(out, "Task #1 has no recorded node sessions or checkpoints") {
		t.Fatalf("empty task should explain missing session evidence:\n%s", out)
	}
}

func TestReceptionistTaskSessionsExplainsUnavailableSessionStore(t *testing.T) {
	shell := &receptionistShell{
		store: receptionistpolicy.NewWorkOrderStore(""),
	}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/task-sessions 1") {
			t.Fatal("expected /task-sessions to be handled")
		}
	})
	if !strings.Contains(out, "Session store is not available") {
		t.Fatalf("missing hub/session store should be clear:\n%s", out)
	}
}

func TestReceptionistHelpShowsTaskSessionView(t *testing.T) {
	shell := newSessionTestShell(t)
	if !strings.Contains(shell.renderHelp(), "/task-sessions <id>") {
		t.Fatalf("help should advertise task session view:\n%s", shell.renderHelp())
	}
}
