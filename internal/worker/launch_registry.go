package worker

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type RegistryHeartbeatLauncher struct {
	path  string
	clock func() time.Time
}

func NewRegistryHeartbeatLauncher(path string) *RegistryHeartbeatLauncher {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}
	return &RegistryHeartbeatLauncher{path: path, clock: time.Now}
}

func (l *RegistryHeartbeatLauncher) WithClock(clock func() time.Time) *RegistryHeartbeatLauncher {
	clone := *l
	if clock != nil {
		clone.clock = clock
	}
	return &clone
}

func (l *RegistryHeartbeatLauncher) LaunchWorker(ctx context.Context, req WorkerLaunchRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if req.Backend != "" && req.Backend != types.BackendGoroutine {
		return fmt.Errorf("registry heartbeat launcher only supports goroutine backend requests")
	}
	return writeWorkerRegistryRegistration(l.path, fileWorkerRegistration{
		Name:            launchWorkerName(req),
		Type:            "goroutine",
		LastHeartbeat:   l.clock().UTC().Format(time.RFC3339),
		LaunchRequestID: req.ID,
	})
}

func launchWorkerName(req WorkerLaunchRequest) string {
	parts := []string{"launch", req.NodeID, string(req.Backend), req.ID}
	for i, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			part = "worker"
		}
		parts[i] = safeWorkerNamePart(part)
	}
	return strings.Join(parts, "-")
}

func safeWorkerNamePart(value string) string {
	var b strings.Builder
	for _, r := range value {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "worker"
	}
	return b.String()
}
