// Package middleware implements the CloudWeGo-inspired onion middleware chain
// for agent execution pipelines.
package middleware

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

// Chain composes middleware in reverse order (outermost first).
// Maps to Kitex: func Chain(mws ...Middleware) Middleware
//
//	Chain(mw1, mw2, mw3)
//	Execution: mw1(pre) 鈫?mw2(pre) 鈫?mw3(pre) 鈫?endpoint 鈫?mw3(post) 鈫?mw2(post) 鈫?mw1(post)
func Chain(mws ...types.WorkerMiddleware) types.WorkerMiddleware {
	return func(next types.WorkerEndpoint) types.WorkerEndpoint {
		for i := len(mws) - 1; i >= 0; i-- {
			next = mws[i](next)
		}
		return next
	}
}

// 鈹€鈹€鈹€ Built-in Middleware 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

// TimeoutMiddleware cancels execution after the given duration.
// Maps to Kitex: timeout middleware (layer 3 in client chain).
func TimeoutMiddleware(timeout time.Duration) types.WorkerMiddleware {
	return func(next types.WorkerEndpoint) types.WorkerEndpoint {
		return func(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
			ctx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()

			resultCh := make(chan types.Result, 1)
			errCh := make(chan error, 1)

			go func() {
				res, err := next(ctx, spec)
				if err != nil {
					errCh <- err
				} else {
					resultCh <- res
				}
			}()

			select {
			case res := <-resultCh:
				return res, nil
			case err := <-errCh:
				return types.Result{TaskID: spec.TaskID}, err
			case <-ctx.Done():
				return types.Result{
					TaskID:   spec.TaskID,
					Error:    fmt.Sprintf("timeout after %v", timeout),
					Duration: timeout,
				}, ctx.Err()
			}
		}
	}
}

// RetryMiddleware retries failed tasks with exponential backoff.
// Maps to Kitex: Failure Retry strategy.
func RetryMiddleware(maxRetries int, baseBackoff time.Duration) types.WorkerMiddleware {
	return func(next types.WorkerEndpoint) types.WorkerEndpoint {
		return func(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
			retries := maxRetries
			if spec.Agent.MaxRetries > 0 {
				retries = spec.Agent.MaxRetries
			}
			if retries < 0 {
				retries = 0
			}

			var lastErr error
			for attempt := 0; attempt <= retries; attempt++ {
				if attempt > 0 {
					backoff := baseBackoff * time.Duration(1<<(attempt-1))
					log.Printf("[retry] %s attempt %d/%d, waiting %v", spec.TaskID, attempt, retries, backoff)
					select {
					case <-ctx.Done():
						return types.Result{TaskID: spec.TaskID}, ctx.Err()
					case <-time.After(backoff):
					}
				}

				res, err := next(ctx, spec)
				if err == nil {
					return res, nil
				}
				lastErr = err
				log.Printf("[retry] %s attempt %d failed: %v", spec.TaskID, attempt, err)
			}
			return types.Result{
				TaskID: spec.TaskID,
				Error:  fmt.Sprintf("exhausted %d retries: %v", retries, lastErr),
			}, fmt.Errorf("retry exhausted: %w", lastErr)
		}
	}
}

// LoggingMiddleware logs task execution start/end with timing.
// Maps to Kitex: observability middleware.
func LoggingMiddleware(next types.WorkerEndpoint) types.WorkerEndpoint {
	return func(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
		log.Printf("[task:%s] starting (agent: %s, role: %s, backend: %s, checkpoint: %s)",
			spec.TaskID, spec.Agent.Name, spec.Agent.Role, spec.Backend, spec.InputCheckpointID)
		start := time.Now()
		res, err := next(ctx, spec)
		elapsed := time.Since(start)
		if err != nil {
			log.Printf("[task:%s] FAILED after %v: %v", spec.TaskID, elapsed, err)
		} else {
			log.Printf("[task:%s] completed in %v (model: %s, tokens: %d, backend: %s, checkpoint: %s)",
				spec.TaskID, elapsed, res.Model, res.Tokens, res.Backend, res.CheckpointID)
		}
		return res, err
	}
}

// CostGuardMiddleware tracks token usage and warns on anomalies.
// Multi-agent specific: catches runaway token consumption per task.
func CostGuardMiddleware(maxTokensPerTask int) types.WorkerMiddleware {
	return func(next types.WorkerEndpoint) types.WorkerEndpoint {
		return func(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
			res, err := next(ctx, spec)
			if err == nil && res.Tokens > maxTokensPerTask {
				log.Printf("[cost-guard] WARNING: %s used %d tokens (limit: %d)",
					spec.TaskID, res.Tokens, maxTokensPerTask)
			}
			return res, err
		}
	}
}

// BackupRequestMiddleware sends a parallel backup request to a cheaper model
// if the primary hasn't responded within the delay. Whichever returns first wins.
// Maps to Kitex: Backup Request pattern.
func BackupRequestMiddleware(delay time.Duration, backupFn types.WorkerEndpoint) types.WorkerMiddleware {
	return func(next types.WorkerEndpoint) types.WorkerEndpoint {
		return func(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
			ctx, cancel := context.WithCancel(ctx)
			defer cancel()

			type outcome struct {
				res types.Result
				err error
			}

			primaryCh := make(chan outcome, 1)
			backupCh := make(chan outcome, 1)

			// Launch primary
			go func() {
				res, err := next(ctx, spec)
				primaryCh <- outcome{res, err}
			}()

			// Launch backup after delay
			go func() {
				select {
				case <-ctx.Done():
					return
				case <-time.After(delay):
				}
				specCopy := spec
				specCopy.TaskID = spec.TaskID + "-backup"
				specCopy.Task.ID = specCopy.TaskID
				res, err := backupFn(ctx, specCopy)
				backupCh <- outcome{res, err}
			}()

			// Race: whichever returns first
			select {
			case o := <-primaryCh:
				return o.res, o.err
			case o := <-backupCh:
				return o.res, o.err
			case <-ctx.Done():
				return types.Result{TaskID: spec.TaskID}, ctx.Err()
			}
		}
	}
}
