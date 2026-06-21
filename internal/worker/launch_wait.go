package worker

import (
	"context"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func (p *Pool) waitForLaunchedWorker(ctx context.Context, spec types.ExecutionSpec) orchestrator.Worker {
	if p == nil || p.launchWait <= 0 {
		return nil
	}
	deadline := time.NewTimer(p.launchWait)
	defer deadline.Stop()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		if worker := p.pickWorker(spec); worker != nil {
			return worker
		}
		select {
		case <-ctx.Done():
			return nil
		case <-deadline.C:
			return p.pickWorker(spec)
		case <-ticker.C:
		}
	}
}
