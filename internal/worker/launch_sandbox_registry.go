package worker

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type SandboxLaunchProbe interface {
	HealthCheck(context.Context) error
}

type SandboxRegistryLauncher struct {
	path  string
	probe SandboxLaunchProbe
	clock func() time.Time
}

func NewSandboxRegistryLauncher(path string, probe SandboxLaunchProbe) *SandboxRegistryLauncher {
	path = strings.TrimSpace(path)
	if path == "" || probe == nil {
		return nil
	}
	return &SandboxRegistryLauncher{path: path, probe: probe, clock: time.Now}
}

func (l *SandboxRegistryLauncher) WithClock(clock func() time.Time) *SandboxRegistryLauncher {
	clone := *l
	if clock != nil {
		clone.clock = clock
	}
	return &clone
}

func (l *SandboxRegistryLauncher) LaunchWorker(ctx context.Context, req WorkerLaunchRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if req.Backend != types.BackendSandbox {
		return fmt.Errorf("sandbox registry launcher only supports sandbox backend requests")
	}
	registration := fileWorkerRegistration{
		Name:            launchWorkerName(req),
		Type:            "sandbox",
		LastHeartbeat:   l.clock().UTC().Format(time.RFC3339),
		ContractVersion: WorkerProcessContractV1,
		Health:          "healthy",
		Readiness:       "ready",
		LaunchRequestID: req.ID,
		SandboxTemplate: req.SandboxTemplate,
		Provisioner:     "cubesandbox",
	}
	if provisioner, ok := l.probe.(SandboxLaunchProvisioner); ok {
		evidence, err := provisioner.ProvisionSandboxWorker(ctx)
		if err != nil {
			return fmt.Errorf("sandbox provision failed: %w", err)
		}
		registration.LastSandboxID = evidence.SandboxID
		registration.ProvisionedAt = l.clock().UTC().Format(time.RFC3339)
	} else if err := l.probe.HealthCheck(ctx); err != nil {
		return fmt.Errorf("sandbox launch probe failed: %w", err)
	}
	return writeWorkerRegistryRegistration(l.path, registration)
}
