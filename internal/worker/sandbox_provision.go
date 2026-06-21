package worker

import (
	"context"
	"fmt"
	"time"
)

type SandboxProvisionEvidence struct {
	SandboxID string
	Stats     map[string]any
}

type SandboxLaunchProvisioner interface {
	ProvisionSandboxWorker(context.Context) (SandboxProvisionEvidence, error)
}

func (w *SandboxWorker) ProvisionSandboxWorker(ctx context.Context) (SandboxProvisionEvidence, error) {
	if w == nil || w.runtime == nil {
		return SandboxProvisionEvidence{}, fmt.Errorf("sandbox runtime unavailable")
	}
	if err := w.runtime.HealthCheck(ctx); err != nil {
		return SandboxProvisionEvidence{}, fmt.Errorf("sandbox provision health check failed: %w", err)
	}
	before := w.runtime.Stats()
	handle, err := w.runtime.Acquire(ctx)
	if err != nil {
		return SandboxProvisionEvidence{}, fmt.Errorf("sandbox provision acquire failed: %w", err)
	}
	evidence := SandboxProvisionEvidence{SandboxID: sandboxSessionID(handle)}
	w.runtime.Release(handle)
	if err := waitForSandboxProvisionRelease(ctx, w.runtime, before); err != nil {
		evidence.Stats = w.runtime.Stats()
		return evidence, err
	}
	evidence.Stats = w.runtime.Stats()
	return evidence, nil
}

func sandboxSessionID(handle sandboxSession) string {
	switch h := handle.(type) {
	case *SandboxHandle:
		return h.ID
	case interface{ SandboxID() string }:
		return h.SandboxID()
	default:
		return ""
	}
}

func waitForSandboxProvisionRelease(ctx context.Context, runtime sandboxRuntime, before map[string]any) error {
	if runtime == nil {
		return nil
	}
	beforeDestroyed, ok := sandboxStatInt64(before, "destroyed")
	if !ok {
		return nil
	}
	deadline := time.NewTimer(30 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		stats := runtime.Stats()
		destroyed, destroyedOK := sandboxStatInt64(stats, "destroyed")
		active, activeOK := sandboxStatInt64(stats, "active")
		if destroyedOK && destroyed > beforeDestroyed && (!activeOK || active == 0) {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			return fmt.Errorf("sandbox provision release did not finish before timeout")
		case <-ticker.C:
		}
	}
}

func sandboxStatInt64(stats map[string]any, key string) (int64, bool) {
	if stats == nil {
		return 0, false
	}
	switch value := stats[key].(type) {
	case int64:
		return value, true
	case int:
		return int64(value), true
	case int32:
		return int64(value), true
	case float64:
		return int64(value), true
	default:
		return 0, false
	}
}
