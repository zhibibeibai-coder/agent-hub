package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// SandboxFactory manages dynamic CubeSandbox MicroVM lifecycle.
//
// Design (CloudWeGo-inspired):
//
//	Warm pool: N pre-started sandboxes for instant task dispatch
//	Per-task: create鈫抏xecute鈫抎estroy, no sandbox reused across tasks
//	Retry: exponential backoff on create failure (CubeSandbox may be under load)
//
// Metrics track full lifecycle: creates, destroys, failures, avg lifetime, peak concurrent.
type SandboxFactory struct {
	apiURL     string
	apiKey     string
	templateID string
	httpClient *http.Client

	// Metrics
	totalCreated   atomic.Int64
	totalDestroyed atomic.Int64
	totalFailed    atomic.Int64
	peakConcurrent atomic.Int64
	activeCount    atomic.Int64

	// Warm pool: pre-started sandboxes for instant dispatch
	warmPool chan *SandboxHandle
	warmSize int
	fillMu   sync.Mutex
}

// SandboxFactoryConfig controls the factory.
type SandboxFactoryConfig struct {
	APIURL       string // CubeAPI URL (default: http://localhost:3000)
	APIKey       string // default: dummy
	TemplateID   string // pre-created template
	WarmPoolSize int    // pre-start N sandboxes (default: 0)
}

// NewSandboxFactory creates a sandbox lifecycle manager.
func NewSandboxFactory(cfg SandboxFactoryConfig) *SandboxFactory {
	if cfg.APIURL == "" {
		cfg.APIURL = "http://localhost:3000"
	}
	if cfg.APIKey == "" {
		cfg.APIKey = "dummy"
	}
	if cfg.WarmPoolSize < 0 {
		cfg.WarmPoolSize = 0
	}

	f := &SandboxFactory{
		apiURL:     cfg.APIURL,
		apiKey:     cfg.APIKey,
		templateID: cfg.TemplateID,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		warmPool:   make(chan *SandboxHandle, cfg.WarmPoolSize*2),
		warmSize:   cfg.WarmPoolSize,
	}

	// On constrained VMs, eager warm-pool creation can exhaust capacity before the DAG starts.
	if f.warmSize > 0 {
		go f.fillWarmPool()
	}
	return f
}

// Acquire gets a sandbox for a task. Uses warm pool if available,
// otherwise creates a fresh one.
func (f *SandboxFactory) Acquire(ctx context.Context) (*SandboxHandle, error) {
	// Try warm pool first (non-blocking)
	select {
	case h := <-f.warmPool:
		if h.IsAlive(ctx) {
			f.totalCreated.Add(1)
			f.incActive()
			return h, nil
		}
		// Dead sandbox 鈥?destroy and fall through to create
		h.Destroy()
		f.totalDestroyed.Add(1)
	default:
	}

	// Create fresh sandbox with retry
	return f.createWithRetry(ctx)
}

// Release returns a sandbox to the pool. If the sandbox is still healthy
// and the warm pool has room, it's kept for reuse. Otherwise destroyed.
func (f *SandboxFactory) Release(h *SandboxHandle) {
	f.decActive()

	// Don't reuse 鈥?per-task isolation means destroy after use
	// (warm pool is refilled separately with fresh sandboxes)
	go func() {
		h.Destroy()
		f.totalDestroyed.Add(1)
		if f.warmSize > 0 {
			f.fillWarmPool()
		}
	}()
}

// HealthCheck verifies CubeSandbox API is reachable.
func (f *SandboxFactory) HealthCheck(ctx context.Context) error {
	req, _ := http.NewRequestWithContext(ctx, "GET", f.apiURL+"/health", nil)
	resp, err := f.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("CubeSandbox unreachable: %w", err)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("CubeSandbox unhealthy: HTTP %d", resp.StatusCode)
	}
	return nil
}

// Stats returns factory-wide metrics.
func (f *SandboxFactory) Stats() map[string]any {
	return map[string]any{
		"created":         f.totalCreated.Load(),
		"destroyed":       f.totalDestroyed.Load(),
		"failed":          f.totalFailed.Load(),
		"active":          f.activeCount.Load(),
		"peak_concurrent": f.peakConcurrent.Load(),
		"warm_pool":       len(f.warmPool),
	}
}

// 鈹€鈹€鈹€ Internal 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

func (f *SandboxFactory) createWithRetry(ctx context.Context) (*SandboxHandle, error) {
	var lastErr error
	backoff := 500 * time.Millisecond
	maxAttempts := 3

	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			log.Printf("[sandbox-factory] retry %d/%d after %v", attempt, maxAttempts, backoff)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
			}
			backoff *= 2
		}

		h, err := f.rawCreate(ctx)
		if err == nil {
			f.totalCreated.Add(1)
			f.incActive()
			return h, nil
		}
		lastErr = err
		f.totalFailed.Add(1)
		if isSandboxResourceExhausted(err) {
			maxAttempts = 6
			if backoff < 2*time.Second {
				backoff = 2 * time.Second
			}
		}
	}

	return nil, fmt.Errorf("sandbox create failed after %d retries: %w", maxAttempts, lastErr)
}

func isSandboxResourceExhausted(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "no more resource")
}

func (f *SandboxFactory) rawCreate(ctx context.Context) (*SandboxHandle, error) {
	start := time.Now()

	body := map[string]any{
		"templateID":          f.templateID,
		"timeout":             600, // 10 min max per task
		"allowInternetAccess": true,
	}

	payload, _ := json.Marshal(body)
	req, _ := http.NewRequestWithContext(ctx, "POST", f.apiURL+"/sandboxes", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", f.apiKey)

	resp, err := f.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("POST /sandboxes: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("POST /sandboxes HTTP %d: %s", resp.StatusCode,
			string(respBody[:min(len(respBody), 300)]))
	}

	var sr struct {
		SandboxID string `json:"sandboxID"`
		Domain    string `json:"domain"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&sr); err != nil {
		return nil, fmt.Errorf("parse sandbox response: %w", err)
	}

	elapsed := time.Since(start)
	log.Printf("[sandbox-factory] created %s in %v", sr.SandboxID, elapsed.Round(time.Millisecond))

	return &SandboxHandle{
		ID:        sr.SandboxID,
		factory:   f,
		createdAt: time.Now(),
	}, nil
}

func (f *SandboxFactory) fillWarmPool() {
	f.fillMu.Lock()
	defer f.fillMu.Unlock()

	toFill := f.warmSize - len(f.warmPool)
	for i := 0; i < toFill; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		h, err := f.rawCreate(ctx)
		cancel()
		if err != nil {
			log.Printf("[sandbox-factory] warm pool fill failed: %v", err)
			return
		}
		select {
		case f.warmPool <- h:
		default:
			h.Destroy() // pool full, discard
		}
	}
}

func (f *SandboxFactory) incActive() {
	n := f.activeCount.Add(1)
	for {
		p := f.peakConcurrent.Load()
		if n <= p {
			break
		}
		if f.peakConcurrent.CompareAndSwap(p, n) {
			break
		}
	}
}

func (f *SandboxFactory) decActive() {
	f.activeCount.Add(-1)
}

// 鈹€鈹€鈹€ Sandbox Handle 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€
