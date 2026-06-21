package main

import (
	"fmt"
	"strings"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
)

type swarmLaunchStats struct {
	total            int
	launching        int
	launched         int
	failed           int
	admitted         int
	retiring         int
	retired          int
	retireFailed     int
	other            int
	withModel        int
	withSession      int
	withCheckpoint   int
	formalHarnesses  int
	missingHarnesses int
	withSkills       int
	withMCP          int
}

func (s *receptionistShell) renderSwarmLaunchesLine() string {
	stats := summarizeSwarmLaunches(workerLaunchStatusesFromEnv())
	return fmt.Sprintf(
		"launch_lifecycle_records=%d | launching=%d | launched=%d | failed=%d | admitted=%d | retiring=%d | retired=%d | retire_failed=%d | other=%d | model_bound=%d | session_bound=%d | checkpoint_bound=%d | formal_harnesses=%d | missing_harnesses=%d | skill_bound=%d | mcp_bound=%d\n",
		stats.total,
		stats.launching,
		stats.launched,
		stats.failed,
		stats.admitted,
		stats.retiring,
		stats.retired,
		stats.retireFailed,
		stats.other,
		stats.withModel,
		stats.withSession,
		stats.withCheckpoint,
		stats.formalHarnesses,
		stats.missingHarnesses,
		stats.withSkills,
		stats.withMCP,
	)
}

func summarizeSwarmLaunches(launches []receptionistpolicy.WorkOrderLaunchStatus) swarmLaunchStats {
	stats := swarmLaunchStats{total: len(launches)}
	for _, launch := range launches {
		switch strings.ToLower(strings.TrimSpace(launch.State)) {
		case "launching":
			stats.launching++
		case "launched":
			stats.launched++
		case "failed":
			stats.failed++
		case "admitted":
			stats.admitted++
		case "retiring":
			stats.retiring++
		case "retired":
			stats.retired++
		case "retire_failed":
			stats.retireFailed++
		default:
			stats.other++
		}
		if strings.TrimSpace(launch.ModelOverride) != "" {
			stats.withModel++
		}
		if strings.TrimSpace(launch.SessionID) != "" {
			stats.withSession++
		}
		if strings.TrimSpace(launch.InputCheckpointID) != "" {
			stats.withCheckpoint++
		}
		switch strings.ToLower(strings.TrimSpace(launch.Harness)) {
		case "":
		case "missing":
			stats.missingHarnesses++
		default:
			stats.formalHarnesses++
		}
		if launch.SkillCount > 0 {
			stats.withSkills++
		}
		if launch.MCPServerCount > 0 {
			stats.withMCP++
		}
	}
	return stats
}
