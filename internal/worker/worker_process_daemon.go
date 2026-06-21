package worker

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type WorkerProcessDaemon struct {
	Worker       orchestrator.Worker
	Queue        *FileWorkerProcessQueue
	RegistryPath string
	StatusPath   string
	DrainPath    string
	Backend      types.BackendType
	Clock        func() time.Time
}

type WorkerProcessDaemonStatus struct {
	WorkerName string            `json:"worker_name"`
	Backend    types.BackendType `json:"backend"`
	Health     string            `json:"health"`
	Readiness  string            `json:"readiness"`
	LastTaskID string            `json:"last_task_id,omitempty"`
	LastError  string            `json:"last_error,omitempty"`
	UpdatedAt  time.Time         `json:"updated_at"`
}

func (d WorkerProcessDaemon) RunOnce(ctx context.Context) (bool, error) {
	if d.Queue == nil {
		err := errors.New("worker process queue is required")
		_ = d.writeStatus(context.WithoutCancel(ctx), "unhealthy", "not-ready", "", err)
		return false, err
	}
	if d.Worker == nil {
		err := errors.New("worker process worker is required")
		_ = d.writeStatus(context.WithoutCancel(ctx), "unhealthy", "not-ready", "", err)
		return false, err
	}
	if d.shouldDrain() {
		return false, d.writeStatus(ctx, "healthy", "draining", "", nil)
	}
	if err := d.writeStatus(ctx, "healthy", "ready", "", nil); err != nil {
		return false, err
	}
	if err := d.writeReadyHeartbeat(ctx); err != nil {
		_ = d.writeStatus(ctx, "unhealthy", "ready", "", err)
		return false, err
	}
	ran, err := RunOneWorkerProcessTask(ctx, d.Queue, d.Worker)
	statusCtx := context.WithoutCancel(ctx)
	taskID := ""
	if ran {
		taskID = d.lastTaskID(statusCtx)
	}
	if err != nil {
		_ = d.writeStatus(statusCtx, "unhealthy", "ready", taskID, err)
		return ran, err
	}
	return ran, d.writeStatus(statusCtx, "healthy", "ready", taskID, nil)
}

func (d WorkerProcessDaemon) Retire(ctx context.Context) error {
	return d.writeStatus(context.WithoutCancel(ctx), "healthy", "retired", "", nil)
}

func (d WorkerProcessDaemon) writeReadyHeartbeat(ctx context.Context) error {
	if strings.TrimSpace(d.RegistryPath) == "" {
		return nil
	}
	return writeWorkerRegistryRegistration(d.RegistryPath, fileWorkerRegistration{
		Name:            d.Worker.Name(),
		Type:            string(d.backend()),
		LastHeartbeat:   d.now().Format(time.RFC3339),
		ContractVersion: WorkerProcessContractV1,
		Health:          "healthy",
		Readiness:       "ready",
	})
}

func (d WorkerProcessDaemon) shouldDrain() bool {
	if strings.TrimSpace(d.DrainPath) == "" {
		return false
	}
	_, err := os.Stat(d.DrainPath)
	return err == nil
}

func (d WorkerProcessDaemon) writeStatus(ctx context.Context, health, readiness, taskID string, cause error) error {
	if strings.TrimSpace(d.StatusPath) == "" {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	status := WorkerProcessDaemonStatus{
		WorkerName: d.workerName(),
		Backend:    d.backend(),
		Health:     health,
		Readiness:  readiness,
		LastTaskID: taskID,
		UpdatedAt:  d.now(),
	}
	if cause != nil {
		status.LastError = cause.Error()
	}
	data, err := json.MarshalIndent(status, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(d.StatusPath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(d.StatusPath, data, 0o644)
}

func (d WorkerProcessDaemon) lastTaskID(ctx context.Context) string {
	records, err := d.Queue.Records(ctx)
	if err != nil || len(records) == 0 {
		return ""
	}
	for i := len(records) - 1; i >= 0; i-- {
		if records[i].WorkerName == d.Worker.Name() {
			return records[i].ID
		}
	}
	return ""
}

func (d WorkerProcessDaemon) backend() types.BackendType {
	if d.Backend != "" {
		return d.Backend
	}
	return types.BackendSandbox
}

func (d WorkerProcessDaemon) workerName() string {
	if d.Worker == nil {
		return ""
	}
	return d.Worker.Name()
}

func (d WorkerProcessDaemon) now() time.Time {
	if d.Clock == nil {
		return time.Now().UTC()
	}
	return d.Clock().UTC()
}
