package circuitbreaker

import (
	"math"
	"sync"
	"sync/atomic"
	"time"
)

func loadFloat64(a *atomic.Uint64) float64 {
	return math.Float64frombits(a.Load())
}

func addFloat64(a *atomic.Uint64, delta float64) {
	for {
		old := a.Load()
		new := math.Float64frombits(old) + delta
		if a.CompareAndSwap(old, math.Float64bits(new)) {
			return
		}
	}
}

// Window implements sliding time-window statistics with bucket granularity.
type Window struct {
	buckets       []bucket
	bucketSize    time.Duration
	windowSize    time.Duration
	numBuckets    int
	currentIdx    atomic.Int64
	lastAdvance   atomic.Int64
	totalReqs     atomic.Int64
	totalErrs     atomic.Int64
	totalCostBits atomic.Uint64
	totalTokens   atomic.Int64
	mu            sync.Mutex
}

type bucket struct {
	requests int64
	errors   int64
	cost     float64
	tokens   int64
}

// NewWindow creates a sliding window statistics engine.
func NewWindow(cfg Config) *Window {
	numBuckets := int(cfg.WindowSize / cfg.BucketSize)
	if numBuckets < 1 {
		numBuckets = 2000
	}
	return &Window{
		buckets:    make([]bucket, numBuckets),
		bucketSize: cfg.BucketSize,
		windowSize: cfg.WindowSize,
		numBuckets: numBuckets,
	}
}

// RecordSuccess logs a successful request with cost and token info.
func (w *Window) RecordSuccess(cost float64, tokens int64) {
	w.advance()
	idx := w.currentIdx.Load() % int64(w.numBuckets)
	b := &w.buckets[idx]
	atomic.AddInt64(&b.requests, 1)
	w.totalReqs.Add(1)
	addFloat64(&w.totalCostBits, cost)
	w.totalTokens.Add(tokens)
}

// RecordFailure logs a failed request.
func (w *Window) RecordFailure(err error) {
	_ = err
	w.advance()
	idx := w.currentIdx.Load() % int64(w.numBuckets)
	b := &w.buckets[idx]
	atomic.AddInt64(&b.requests, 1)
	atomic.AddInt64(&b.errors, 1)
	w.totalReqs.Add(1)
	w.totalErrs.Add(1)
}

// ErrorRate returns the error rate over the sliding window.
func (w *Window) ErrorRate() float64 {
	w.advance()
	total := w.totalReqs.Load()
	if total == 0 {
		return 0
	}
	errs := w.totalErrs.Load()
	return float64(errs) / float64(total)
}

// CostPerMinute returns the cost burn rate.
func (w *Window) CostPerMinute() float64 {
	w.advance()
	total := loadFloat64(&w.totalCostBits)
	windowMinutes := w.windowSize.Minutes()
	if windowMinutes <= 0 {
		return 0
	}
	return total / windowMinutes
}

// TokensPerMinute returns the token burn rate.
func (w *Window) TokensPerMinute() float64 {
	w.advance()
	total := w.totalTokens.Load()
	windowMinutes := w.windowSize.Minutes()
	if windowMinutes <= 0 {
		return 0
	}
	return float64(total) / windowMinutes
}

func (w *Window) advance() {
	now := time.Now().UnixNano()
	last := w.lastAdvance.Load()
	if last == 0 {
		w.lastAdvance.Store(now)
		return
	}
	elapsed := time.Duration(now - last)
	steps := int(elapsed / w.bucketSize)
	if steps <= 0 {
		return
	}
	for i := 0; i < steps && i < w.numBuckets; i++ {
		nextIdx := (w.currentIdx.Load() + 1) % int64(w.numBuckets)
		oldBucket := &w.buckets[nextIdx]
		w.totalReqs.Add(-oldBucket.requests)
		w.totalErrs.Add(-oldBucket.errors)
		addFloat64(&w.totalCostBits, -oldBucket.cost)
		w.totalTokens.Add(-oldBucket.tokens)
		*oldBucket = bucket{}
		w.currentIdx.Store(nextIdx)
	}
	w.lastAdvance.Store(now)
}
