package worker

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type WorkerProcessHeartbeat struct {
	WorkerName string            `json:"worker_name"`
	Backend    types.BackendType `json:"backend"`
	Health     string            `json:"health"`
	Readiness  string            `json:"readiness"`
	UpdatedAt  time.Time         `json:"updated_at"`
	LastError  string            `json:"last_error,omitempty"`
}

type WorkerProcessHeartbeatSink interface {
	Heartbeat(context.Context, WorkerProcessHeartbeat) error
}

type RegistryWorkerProcessHeartbeatSink struct {
	RegistryPath string
	Clock        func() time.Time
}

func NewRegistryWorkerProcessHeartbeatSink(path string) *RegistryWorkerProcessHeartbeatSink {
	if strings.TrimSpace(path) == "" {
		return nil
	}
	return &RegistryWorkerProcessHeartbeatSink{RegistryPath: path}
}

func (s *RegistryWorkerProcessHeartbeatSink) Heartbeat(ctx context.Context, hb WorkerProcessHeartbeat) error {
	if s == nil {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	hb.WorkerName = strings.TrimSpace(hb.WorkerName)
	if hb.WorkerName == "" {
		return fmt.Errorf("worker process heartbeat requires worker_name")
	}
	if hb.Backend == "" {
		hb.Backend = types.BackendSandbox
	}
	if strings.TrimSpace(hb.Health) == "" {
		hb.Health = "healthy"
	}
	if strings.TrimSpace(hb.Readiness) == "" {
		hb.Readiness = "ready"
	}
	at := hb.UpdatedAt
	if at.IsZero() {
		at = s.now()
	}
	return writeWorkerRegistryRegistration(s.RegistryPath, fileWorkerRegistration{
		Name:            hb.WorkerName,
		Type:            "worker-process",
		Backend:         string(hb.Backend),
		LastHeartbeat:   at.UTC().Format(time.RFC3339),
		ContractVersion: WorkerProcessContractV1,
		Health:          hb.Health,
		Readiness:       hb.Readiness,
	})
}

func (s *RegistryWorkerProcessHeartbeatSink) now() time.Time {
	if s.Clock == nil {
		return time.Now().UTC()
	}
	return s.Clock().UTC()
}
