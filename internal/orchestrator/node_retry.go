package orchestrator

import (
	"context"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func executeNodeWithRetries(ctx context.Context, spec types.ExecutionSpec, endpoint types.WorkerEndpoint, maxRetries int) (types.Result, error) {
	if maxRetries < 0 {
		maxRetries = 0
	}

	var lastRes types.Result
	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if err := ctx.Err(); err != nil {
			return lastRes, err
		}

		res, err := endpoint(ctx, spec)
		if err == nil {
			err = enforceRequiredSandboxResult(spec, &res)
		}
		if err == nil {
			return res, nil
		}

		lastRes = res
		lastErr = err
	}
	return lastRes, lastErr
}

func localNodeRetryBudget(spec types.ExecutionSpec, middleware []types.WorkerMiddleware) int {
	if len(middleware) > 0 {
		return 0
	}
	return spec.Agent.MaxRetries
}
