package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/session"
)

func TestReceptionistStatusFileIncludesSessionStoreSummary(t *testing.T) {
	t.Setenv("WORKER_LAUNCH_STATUS_PATH", "")
	shell := newSessionTestShell(t)
	lowID := seedAgentSession(t, shell, "researcher", "early hidden goal should stay out", 100, "weak hidden result should stay out")
	highID := seedAgentSession(t, shell, "researcher", "exhaustive hidden goal should stay out", 2400, "strong hidden result should stay out")
	driftID := cloneSessionForTest(t, shell, lowID, "current hidden drift branch should stay out")
	coderID := seedAgentSession(t, shell, "coder", "stable coding hidden goal should stay out", 900, "working hidden code should stay out")
	checkpointID, err := shell.hub.SessionStore().NewCheckpoint(coderID, &session.Checkpoint{
		AgentName: "coder",
		Goal:      "checkpoint goal should stay out",
		ModelUsed: "checkpoint-model-should-stay-out",
		MemoryIDs: []string{"memory-ref-should-stay-out"},
		History: []session.CheckpointMessage{{
			Role:    "assistant",
			Content: "checkpoint content should stay out",
		}},
		Success: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	workOrders := receptionistpolicy.NewWorkOrderStore(filepath.Join(dir, "state.json"))
	statusPath := filepath.Join(dir, "status.json")
	writeWorkOrderStatusFileWithHub(shell.hub, workOrders, nil, statusPath)

	data, err := os.ReadFile(statusPath)
	if err != nil {
		t.Fatal(err)
	}
	var status receptionistpolicy.WorkOrderStatus
	if err := json.Unmarshal(data, &status); err != nil {
		t.Fatalf("parse status json: %v\n%s", err, data)
	}
	sessionStatus := status.SessionStore
	if sessionStatus == nil || sessionStatus.Sessions != 4 ||
		sessionStatus.AgentsWithSessions != 2 ||
		sessionStatus.OverTargetAgents != 0 ||
		sessionStatus.SessionTargetPerAgent != 10 ||
		sessionStatus.SessionSnapshots != 4 ||
		sessionStatus.ExecutionCheckpoints != 1 ||
		sessionStatus.SessionHeads != 2 ||
		sessionStatus.HighestTokenCandidates != 2 ||
		sessionStatus.HeadOnHighestToken != 1 ||
		sessionStatus.HeadDriftedFromHighestToken != 1 ||
		sessionStatus.MissingHeadState != 0 ||
		sessionStatus.Scope != "local_semantic_scorer_v1" {
		t.Fatalf("unexpected session store status: %#v\n%s", sessionStatus, data)
	}
	raw := string(data)
	for _, forbidden := range []string{
		lowID,
		highID,
		driftID,
		coderID,
		checkpointID,
		"early hidden goal",
		"exhaustive hidden goal",
		"current hidden drift branch",
		"stable coding hidden goal",
		"researcher-model",
		"coder-model",
		"checkpoint-model-should-stay-out",
		"memory-ref-should-stay-out",
		"checkpoint content should stay out",
		"semantic_smartest=true",
	} {
		if strings.Contains(raw, forbidden) {
			t.Fatalf("status JSON session store summary leaked detail %q:\n%s", forbidden, data)
		}
	}
}
