package worker

import (
	"fmt"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func (p *Pool) hasRunnableWorkerForBackend(backend types.BackendType) bool {
	if p == nil {
		return false
	}
	p.mu.RLock()
	defer p.mu.RUnlock()
	for _, w := range p.workers {
		declared, supported := workerBackendSupport(w, backend)
		if declared && supported {
			return true
		}
	}
	return false
}

func (p *Pool) canRequestLaunchForBackend(backend types.BackendType) bool {
	if p == nil || p.launchRequests == nil {
		return false
	}
	return backend != "" || p.launchWait > 0
}

func noWorkerAvailableError(message, launchRequestID string) error {
	if launchRequestID == "" {
		return fmt.Errorf("%s", message)
	}
	return fmt.Errorf("%s; launch_request=%s", message, launchRequestID)
}
