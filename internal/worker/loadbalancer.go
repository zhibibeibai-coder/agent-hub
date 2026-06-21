package worker

import (
	"hash/fnv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

// LBStrategy selects the load balancing algorithm.
type LBStrategy string

const (
	LBLeastInFlight  LBStrategy = "least_in_flight"
	LBRoundRobin     LBStrategy = "round_robin"
	LBConsistentHash LBStrategy = "consistent_hash"
	LBWeightedRandom LBStrategy = "weighted_random"
	LBFirstAvailable LBStrategy = "first_available"
)

// LoadBalancer picks a worker for a given task.
type LoadBalancer interface {
	Pick(spec types.ExecutionSpec) orchestrator.Worker
	Feedback(workerName string, latency time.Duration, err error)
}

func newLoadBalancer(strategy LBStrategy, workers []orchestrator.Worker) LoadBalancer {
	switch strategy {
	case LBRoundRobin:
		return &roundRobinLB{workers: workers}
	case LBConsistentHash:
		return &consistentHashLB{workers: workers}
	case LBWeightedRandom:
		return &weightedRandomLB{workers: workers}
	case LBFirstAvailable:
		return &firstAvailableLB{workers: workers}
	case LBLeastInFlight:
		fallthrough
	default:
		return &leastInFlightLB{workers: workers, inflight: make(map[string]*atomic.Int64)}
	}
}

type leastInFlightLB struct {
	workers  []orchestrator.Worker
	inflight map[string]*atomic.Int64
	mu       sync.RWMutex
}

func (lb *leastInFlightLB) Pick(spec types.ExecutionSpec) orchestrator.Worker {
	lb.mu.RLock()
	defer lb.mu.RUnlock()

	if len(lb.workers) == 0 {
		return nil
	}

	var best orchestrator.Worker
	minInFlight := int64(1<<63 - 1)

	for _, w := range lb.workers {
		c, ok := lb.inflight[w.Name()]
		if !ok {
			return w
		}
		n := c.Load()
		if n < minInFlight {
			minInFlight = n
			best = w
		}
	}
	if best == nil {
		return lb.workers[0]
	}
	return best
}

func (lb *leastInFlightLB) Feedback(workerName string, latency time.Duration, err error) {}

type roundRobinLB struct {
	workers []orchestrator.Worker
	counter atomic.Int64
}

func (lb *roundRobinLB) Pick(spec types.ExecutionSpec) orchestrator.Worker {
	if len(lb.workers) == 0 {
		return nil
	}
	idx := lb.counter.Add(1) % int64(len(lb.workers))
	return lb.workers[idx]
}

func (lb *roundRobinLB) Feedback(workerName string, latency time.Duration, err error) {}

type consistentHashLB struct {
	workers []orchestrator.Worker
}

func (lb *consistentHashLB) Pick(spec types.ExecutionSpec) orchestrator.Worker {
	if len(lb.workers) == 0 {
		return nil
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(spec.Agent.Role))
	idx := int(h.Sum32()) % len(lb.workers)
	return lb.workers[idx]
}

func (lb *consistentHashLB) Feedback(workerName string, latency time.Duration, err error) {}

type weightedRandomLB struct {
	workers  []orchestrator.Worker
	latency  []atomic.Int64
	weights  []float64
	failures []atomic.Int64
	mu       sync.RWMutex
}

func (lb *weightedRandomLB) Pick(spec types.ExecutionSpec) orchestrator.Worker {
	lb.mu.RLock()
	defer lb.mu.RUnlock()

	if len(lb.workers) == 0 {
		return nil
	}

	weights := make([]float64, len(lb.workers))
	for i := range lb.workers {
		avgLat := float64(lb.latency[i].Load())
		fails := float64(lb.failures[i].Load())
		if avgLat < 1 {
			avgLat = 100000
		}
		w := 1_000_000 / avgLat
		if fails > 0 {
			w *= (1.0 - 0.1*fails)
		}
		if w < 1 {
			w = 1
		}
		weights[i] = w
	}

	bestIdx := 0
	bestW := 0.0
	for i, w := range weights {
		if w > bestW {
			bestW = w
			bestIdx = i
		}
	}
	return lb.workers[bestIdx]
}

func (lb *weightedRandomLB) Feedback(workerName string, latency time.Duration, err error) {
	for i, w := range lb.workers {
		if w.Name() == workerName {
			curr := float64(lb.latency[i].Load())
			if curr < 1 {
				curr = float64(latency.Microseconds())
			} else {
				curr = 0.8*curr + 0.2*float64(latency.Microseconds())
			}
			lb.latency[i].Store(int64(curr))
			if err != nil {
				lb.failures[i].Add(1)
			}
			return
		}
	}
}

type firstAvailableLB struct {
	workers []orchestrator.Worker
}

func (lb *firstAvailableLB) Pick(spec types.ExecutionSpec) orchestrator.Worker {
	if len(lb.workers) == 0 {
		return nil
	}
	return lb.workers[0]
}

func (lb *firstAvailableLB) Feedback(workerName string, latency time.Duration, err error) {}
