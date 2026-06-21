package worker

import (
	"sort"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type FleetSnapshot struct {
	PoolSize        int              `json:"pool_size"`
	Active          int              `json:"active"`
	QueueDepth      int64            `json:"queue_depth"`
	TotalDispatched int64            `json:"total_dispatched"`
	TotalCompleted  int64            `json:"total_completed"`
	TotalFailed     int64            `json:"total_failed"`
	PeakQueueDepth  int64            `json:"peak_queue_depth"`
	Workers         []WorkerSnapshot `json:"workers,omitempty"`
}

type WorkerSnapshot struct {
	Name              string              `json:"name"`
	Backends          []types.BackendType `json:"backends,omitempty"`
	BackendCapable    bool                `json:"backend_capable"`
	BackendBlind      bool                `json:"backend_blind,omitempty"`
	InFlight          int64               `json:"in_flight"`
	SupportsSandbox   bool                `json:"supports_sandbox"`
	SupportsGoroutine bool                `json:"supports_goroutine"`
}

func (p *Pool) FleetSnapshot() FleetSnapshot {
	if p == nil {
		return FleetSnapshot{}
	}
	metrics := p.Metrics()
	inFlight := p.InFlight()
	workers := p.Workers()
	snapshot := FleetSnapshot{
		PoolSize:        p.Size(),
		Active:          p.Active(),
		QueueDepth:      p.QueueDepth(),
		TotalDispatched: metrics.TotalDispatched.Load(),
		TotalCompleted:  metrics.TotalCompleted.Load(),
		TotalFailed:     metrics.TotalFailed.Load(),
		PeakQueueDepth:  metrics.PeakQueueDepth.Load(),
		Workers:         make([]WorkerSnapshot, 0, len(workers)),
	}
	for _, w := range workers {
		if w == nil {
			continue
		}
		workerSnapshot := WorkerSnapshot{
			Name:     w.Name(),
			InFlight: inFlight[w.Name()],
		}
		if capable, ok := w.(orchestrator.BackendCapableWorker); ok {
			workerSnapshot.BackendCapable = true
			if capable.SupportsBackend(types.BackendSandbox) {
				workerSnapshot.Backends = append(workerSnapshot.Backends, types.BackendSandbox)
				workerSnapshot.SupportsSandbox = true
			}
			if capable.SupportsBackend(types.BackendGoroutine) {
				workerSnapshot.Backends = append(workerSnapshot.Backends, types.BackendGoroutine)
				workerSnapshot.SupportsGoroutine = true
			}
		} else {
			workerSnapshot.BackendBlind = true
		}
		snapshot.Workers = append(snapshot.Workers, workerSnapshot)
	}
	sort.SliceStable(snapshot.Workers, func(i, j int) bool {
		return snapshot.Workers[i].Name < snapshot.Workers[j].Name
	})
	return snapshot
}
