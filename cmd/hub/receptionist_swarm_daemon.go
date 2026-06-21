package main

import (
	"fmt"
	"strings"
	"time"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
)

type swarmDaemonStats struct {
	queued             int
	runnable           int
	approvalBlocked    int
	staleRecoverable   int
	freshRunningActive int
	resumeAttempts     int
}

func (s *receptionistShell) renderSwarmDaemonLine() string {
	if s.store == nil {
		return "daemon_queue=unavailable\n"
	}
	stats := summarizeSwarmDaemonQueue(s.store.Snapshot(), time.Now(), receptionistRunningHeartbeatTTL)
	return fmt.Sprintf(
		"daemon_queue=%d | runnable=%d | approval_blocked=%d | stale_running_recoverable=%d | fresh_running_active=%d | resume_attempts=%d | scope=local_work_order_daemon\n",
		stats.queued,
		stats.runnable,
		stats.approvalBlocked,
		stats.staleRecoverable,
		stats.freshRunningActive,
		stats.resumeAttempts,
	)
}

func summarizeSwarmDaemonQueue(snapshot receptionistpolicy.WorkOrderSnapshot, now time.Time, ttl time.Duration) swarmDaemonStats {
	stats := swarmDaemonStats{}
	for _, task := range snapshot.Tasks {
		if task == nil {
			continue
		}
		stats.resumeAttempts += task.ResumeCount
		status := strings.ToLower(strings.TrimSpace(task.Status))
		waiting := strings.TrimSpace(task.WaitingOn) != ""
		if status == "waiting" || waiting {
			stats.approvalBlocked++
		}
		switch status {
		case "queued":
			stats.queued++
			if !waiting {
				stats.runnable++
			}
		case "running":
			if waiting {
				continue
			}
			if isDaemonStaleRunning(task.LastHeartbeat, now, ttl) {
				stats.staleRecoverable++
			} else {
				stats.freshRunningActive++
			}
		}
	}
	return stats
}

func isDaemonStaleRunning(lastHeartbeat, now time.Time, ttl time.Duration) bool {
	return ttl <= 0 || lastHeartbeat.IsZero() || now.Sub(lastHeartbeat) > ttl
}
