package main

import (
	"fmt"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

type swarmDispatchCapacityStats struct {
	runnableTasks     int
	idleSlots         int
	queueDepth        int64
	sandboxWorkers    int
	goroutineWorkers  int
	daemonMaxInFlight int
	pressure          string
}

func (s *receptionistShell) renderSwarmDispatchCapacityLine() string {
	if s.store == nil || s.pool == nil {
		return "dispatch_capacity=unavailable\n"
	}
	daemonStats := summarizeSwarmDaemonQueue(s.store.Snapshot(), time.Now(), receptionistRunningHeartbeatTTL)
	stats := summarizeSwarmDispatchCapacity(daemonStats, s.pool.FleetSnapshot())
	stats.daemonMaxInFlight = daemonMaxInFlightForPool(s.pool)
	return fmt.Sprintf(
		"dispatch_capacity=%s | runnable_tasks=%d | idle_slots=%d | pool_queue_depth=%d | sandbox_workers=%d | goroutine_workers=%d | daemon_max_in_flight=%d | provisioning_controller=false\n",
		stats.pressure,
		stats.runnableTasks,
		stats.idleSlots,
		stats.queueDepth,
		stats.sandboxWorkers,
		stats.goroutineWorkers,
		stats.daemonMaxInFlight,
	)
}

func summarizeSwarmDispatchCapacity(daemon swarmDaemonStats, fleet worker.FleetSnapshot) swarmDispatchCapacityStats {
	idleSlots := fleet.PoolSize - fleet.Active
	if idleSlots < 0 || len(fleet.Workers) == 0 {
		idleSlots = 0
	}
	stats := swarmDispatchCapacityStats{
		runnableTasks:     daemon.runnable + daemon.staleRecoverable,
		idleSlots:         idleSlots,
		queueDepth:        fleet.QueueDepth,
		daemonMaxInFlight: daemonMaxInFlightFromFleet(fleet),
		pressure:          "idle",
	}
	for _, workerSnapshot := range fleet.Workers {
		if workerSnapshot.SupportsSandbox {
			stats.sandboxWorkers++
		}
		if workerSnapshot.SupportsGoroutine {
			stats.goroutineWorkers++
		}
	}
	if stats.runnableTasks > 0 {
		stats.pressure = "balanced"
	}
	if stats.queueDepth > 0 || stats.runnableTasks > stats.idleSlots {
		stats.pressure = "saturated"
	}
	return stats
}
