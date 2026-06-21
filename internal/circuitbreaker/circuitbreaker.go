// Package circuitbreaker implements a sliding-window circuit breaker.
package circuitbreaker

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

// Config defines the sliding window parameters.
type Config struct {
	BucketSize     time.Duration
	WindowSize     time.Duration
	ErrorRate      float64
	MinSamples     int64
	CoolDownTime   time.Duration
	CostRatePerMin float64
}

// DefaultConfig returns Kitex-compatible defaults.
func DefaultConfig() Config {
	return Config{
		BucketSize:     5 * time.Millisecond,
		WindowSize:     10 * time.Second,
		ErrorRate:      0.5,
		MinSamples:     200,
		CoolDownTime:   30 * time.Second,
		CostRatePerMin: 0,
	}
}

// Breaker is a circuit breaker with sliding window statistics.
type Breaker struct {
	config     Config
	window     *Window
	state      atomic.Int32
	openedAt   atomic.Value
	probeCount atomic.Int32
	mu         sync.Mutex
}

// NewBreaker creates a circuit breaker.
func NewBreaker(cfg Config) *Breaker {
	b := &Breaker{
		config: cfg,
		window: NewWindow(cfg),
	}
	b.state.Store(int32(types.CBClosed))
	b.openedAt.Store(time.Time{})
	return b
}

// Allow checks if a request should be allowed through.
func (b *Breaker) Allow() bool {
	state := types.CBState(b.state.Load())
	switch state {
	case types.CBClosed:
		return true
	case types.CBOpen:
		openedAt, _ := b.openedAt.Load().(time.Time)
		if time.Since(openedAt) > b.config.CoolDownTime {
			b.transitionTo(types.CBHalfOpen)
			return true
		}
		return false
	case types.CBHalfOpen:
		count := b.probeCount.Add(1)
		if count <= 3 {
			return true
		}
		b.probeCount.Add(-1)
		return false
	default:
		return true
	}
}

// RecordSuccess marks a successful request. In HALF_OPEN, this closes the breaker.
func (b *Breaker) RecordSuccess(cost float64, tokens int64) {
	b.window.RecordSuccess(cost, tokens)
	if types.CBState(b.state.Load()) == types.CBHalfOpen {
		b.transitionTo(types.CBClosed)
		b.probeCount.Store(0)
	}
	b.checkTrip()
}

// RecordFailure marks a failed request. May trip the breaker.
func (b *Breaker) RecordFailure(err error) {
	b.window.RecordFailure(err)
	if types.CBState(b.state.Load()) == types.CBHalfOpen {
		b.transitionTo(types.CBOpen)
		b.openedAt.Store(time.Now())
		b.probeCount.Store(0)
		return
	}
	b.checkTrip()
}

// State returns the current breaker state.
func (b *Breaker) State() types.CBState {
	return types.CBState(b.state.Load())
}

// Stats returns current statistics.
func (b *Breaker) Stats() map[string]any {
	return map[string]any{
		"state":           b.State().String(),
		"error_rate":      b.window.ErrorRate(),
		"cost_per_minute": b.window.CostPerMinute(),
		"tokens_per_min":  b.window.TokensPerMinute(),
		"total_requests":  b.window.totalReqs.Load(),
		"total_errors":    b.window.totalErrs.Load(),
	}
}

func (b *Breaker) checkTrip() {
	errRate := b.window.ErrorRate()
	samples := b.window.totalReqs.Load()
	if errRate > b.config.ErrorRate && samples >= b.config.MinSamples {
		b.transitionTo(types.CBOpen)
		b.openedAt.Store(time.Now())
		return
	}

	if b.config.CostRatePerMin > 0 {
		costRate := b.window.CostPerMinute()
		if costRate > b.config.CostRatePerMin && samples >= 10 {
			b.transitionTo(types.CBOpen)
			b.openedAt.Store(time.Now())
			return
		}
	}
}

func (b *Breaker) transitionTo(state types.CBState) {
	b.state.Store(int32(state))
}

// Middleware wraps a WorkerEndpoint with circuit breaker protection.
func (b *Breaker) Middleware() types.WorkerMiddleware {
	return func(next types.WorkerEndpoint) types.WorkerEndpoint {
		return func(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
			if !b.Allow() {
				return types.Result{
					TaskID: spec.TaskID,
					Error:  "circuit breaker OPEN - request rejected",
				}, nil
			}

			res, err := next(ctx, spec)
			if err != nil {
				b.RecordFailure(err)
			} else {
				b.RecordSuccess(0, int64(res.Tokens))
			}
			return res, err
		}
	}
}

// AgentBreaker tracks failures per agent type.
type AgentBreaker struct {
	modelLevel    *Breaker
	agentLevel    *Breaker
	instanceLevel *Breaker
}

// NewAgentBreaker creates a three-tier breaker for multi-agent systems.
func NewAgentBreaker(agentName string) *AgentBreaker {
	baseCfg := DefaultConfig()
	agentCfg := baseCfg
	agentCfg.ErrorRate = 0.3

	return &AgentBreaker{
		modelLevel:    NewBreaker(baseCfg),
		agentLevel:    NewBreaker(agentCfg),
		instanceLevel: NewBreaker(baseCfg),
	}
}

// Allow checks all three tiers.
func (ab *AgentBreaker) Allow() bool {
	return ab.modelLevel.Allow() && ab.agentLevel.Allow() && ab.instanceLevel.Allow()
}

// RecordSuccess records across all three tiers.
func (ab *AgentBreaker) RecordSuccess(cost float64, tokens int64) {
	ab.modelLevel.RecordSuccess(cost, tokens)
	ab.agentLevel.RecordSuccess(cost, tokens)
	ab.instanceLevel.RecordSuccess(cost, tokens)
}

// RecordFailure records across all three tiers.
func (ab *AgentBreaker) RecordFailure(err error) {
	ab.modelLevel.RecordFailure(err)
	ab.agentLevel.RecordFailure(err)
	ab.instanceLevel.RecordFailure(err)
}

// Stats returns combined statistics.
func (ab *AgentBreaker) Stats() map[string]any {
	return map[string]any{
		"model":    ab.modelLevel.Stats(),
		"agent":    ab.agentLevel.Stats(),
		"instance": ab.instanceLevel.Stats(),
	}
}
