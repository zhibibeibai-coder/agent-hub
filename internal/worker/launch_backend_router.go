package worker

import (
	"context"
	"fmt"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type BackendRoutingLauncher struct {
	goroutine WorkerLauncher
	sandbox   WorkerLauncher
}

func NewBackendRoutingLauncher(goroutineLauncher, sandboxLauncher WorkerLauncher) *BackendRoutingLauncher {
	if goroutineLauncher == nil && sandboxLauncher == nil {
		return nil
	}
	return &BackendRoutingLauncher{goroutine: goroutineLauncher, sandbox: sandboxLauncher}
}

func (l *BackendRoutingLauncher) LaunchWorker(ctx context.Context, req WorkerLaunchRequest) error {
	switch req.Backend {
	case "", types.BackendGoroutine:
		if l.goroutine == nil {
			return fmt.Errorf("goroutine launcher unavailable")
		}
		return l.goroutine.LaunchWorker(ctx, req)
	case types.BackendSandbox:
		if l.sandbox == nil {
			return fmt.Errorf("sandbox launcher unavailable")
		}
		return l.sandbox.LaunchWorker(ctx, req)
	default:
		return fmt.Errorf("unsupported backend %q", req.Backend)
	}
}
