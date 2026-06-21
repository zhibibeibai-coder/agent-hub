package main

import (
	"strings"
	"testing"
	"time"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
)

func TestReceptionistSwarmShowsDaemonQueueReadiness(t *testing.T) {
	now := time.Unix(1000, 0)
	snapshot := receptionistpolicy.WorkOrderSnapshot{Tasks: []*receptionistpolicy.WorkOrder{
		{ID: 1, Status: "queued"},
		{ID: 2, Status: "queued", WaitingOn: "approval", ResumeCount: 1},
		{ID: 3, Status: "waiting", WaitingOn: "policy"},
		{ID: 4, Status: "running", LastHeartbeat: now.Add(-3 * time.Minute), ResumeCount: 2},
		{ID: 5, Status: "running", LastHeartbeat: now.Add(-30 * time.Second)},
		{ID: 6, Status: "completed", ResumeCount: 4},
	}}

	stats := summarizeSwarmDaemonQueue(snapshot, now, receptionistRunningHeartbeatTTL)
	if stats.queued != 2 || stats.runnable != 1 || stats.approvalBlocked != 2 ||
		stats.staleRecoverable != 1 || stats.freshRunningActive != 1 || stats.resumeAttempts != 7 {
		t.Fatalf("unexpected daemon queue stats: %#v", stats)
	}
}

func TestReceptionistSwarmRendersDaemonQueueWithoutClaimingLiveFleet(t *testing.T) {
	shell := &receptionistShell{store: receptionistpolicy.NewWorkOrderStore("")}
	shell.store.Create("queued background task", "E:\\repo", receptionistpolicy.RouteDecision{
		TaskType: "general",
		Route:    "hub:auto",
	})

	out := shell.renderSwarm()
	want := "daemon_queue=1 | runnable=1 | approval_blocked=0 | stale_running_recoverable=0 | fresh_running_active=0 | resume_attempts=0 | scope=local_work_order_daemon"
	if !strings.Contains(out, want) {
		t.Fatalf("swarm output missing daemon queue readiness %q:\n%s", want, out)
	}
	for _, forbidden := range []string{"production_fleet=true", "live_cubesandbox_two_worker_proven=true"} {
		if strings.Contains(out, forbidden) {
			t.Fatalf("swarm output overstated live fleet evidence %q:\n%s", forbidden, out)
		}
	}
}
