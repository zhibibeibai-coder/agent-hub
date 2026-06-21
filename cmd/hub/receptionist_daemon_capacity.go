package main

import (
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func daemonMaxInFlightForPool(pool *worker.Pool) int {
	if pool == nil {
		return 0
	}
	fleet := pool.FleetSnapshot()
	if max := daemonMaxInFlightFromFleet(fleet); max > 0 {
		return max
	}
	if fleet.PoolSize > 0 && (pool.SupportsBackend(types.BackendSandbox) || pool.SupportsBackend(types.BackendGoroutine)) {
		return fleet.PoolSize
	}
	return 0
}

func daemonMaxInFlightFromFleet(fleet worker.FleetSnapshot) int {
	if fleet.PoolSize <= 0 || len(fleet.Workers) == 0 {
		return 0
	}
	return fleet.PoolSize
}
