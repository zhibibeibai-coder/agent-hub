package main

import (
	"strings"
	"testing"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestReceptionistSwarmLaunchSummaryCountsContractCoverage(t *testing.T) {
	stats := summarizeSwarmLaunches([]receptionistpolicy.WorkOrderLaunchStatus{{
		RequestID:         "req-formal",
		State:             "failed",
		Backend:           types.BackendSandbox,
		ModelOverride:     "lean-model",
		SessionID:         "session-7",
		InputCheckpointID: "ckpt-9",
		Harness:           "coder",
		CapabilityProfile: "read_fs,write_fs",
		SkillCount:        1,
		MCPServerCount:    1,
	}, {
		RequestID:         "req-missing",
		State:             "launching",
		Backend:           types.BackendSandbox,
		Harness:           "missing",
		CapabilityProfile: "none",
	}})

	if stats.total != 2 ||
		stats.launching != 1 ||
		stats.failed != 1 ||
		stats.withModel != 1 ||
		stats.withSession != 1 ||
		stats.withCheckpoint != 1 ||
		stats.formalHarnesses != 1 ||
		stats.missingHarnesses != 1 ||
		stats.withSkills != 1 ||
		stats.withMCP != 1 {
		t.Fatalf("unexpected launch stats: %#v", stats)
	}
}

func TestReceptionistSwarmLaunchSummaryDoesNotExposeSecretDetails(t *testing.T) {
	line := (&receptionistShell{}).renderSwarmLaunchesLine()
	for _, forbidden := range []string{"secret-command", "secret-token-value", "TOKEN"} {
		if strings.Contains(line, forbidden) {
			t.Fatalf("swarm launch summary leaked %q:\n%s", forbidden, line)
		}
	}
}
