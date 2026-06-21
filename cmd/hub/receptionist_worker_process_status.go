package main

import (
	"context"
	"os"
	"strings"
	"time"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

type workOrderWorkerProcessStatusReader struct {
	discovery  *worker.FileWorkerProcessDiscovery
	supervisor *worker.WorkerProcessSupervisor
	launchSync worker.WorkerProcessLaunchStatusSync
}

func newWorkOrderWorkerProcessStatusReader() *workOrderWorkerProcessStatusReader {
	path := strings.TrimSpace(os.Getenv("WORKER_REGISTRY_PATH"))
	if path == "" {
		return nil
	}
	ttl := 30 * time.Second
	if value := strings.TrimSpace(os.Getenv("WORKER_REGISTRY_TTL")); value != "" {
		if parsed, err := time.ParseDuration(value); err == nil {
			ttl = parsed
		}
	}
	discovery := worker.NewFileWorkerProcessDiscovery(path, ttl)
	if discovery == nil {
		return nil
	}
	reader := &workOrderWorkerProcessStatusReader{
		discovery:  discovery,
		supervisor: worker.NewWorkerProcessSupervisor(discovery),
	}
	if path := strings.TrimSpace(os.Getenv("WORKER_LAUNCH_STATUS_PATH")); path != "" {
		reader.launchSync = worker.WorkerProcessLaunchStatusSync{
			Store: worker.NewWorkerLaunchStatusStore(path),
		}
	}
	return reader
}

func workOrderWorkerProcessStatus(now time.Time) *receptionistpolicy.WorkOrderWorkerProcessSupervision {
	return newWorkOrderWorkerProcessStatusReader().Snapshot(now)
}

func (r *workOrderWorkerProcessStatusReader) Snapshot(now time.Time) *receptionistpolicy.WorkOrderWorkerProcessSupervision {
	if r == nil || r.discovery == nil || r.supervisor == nil {
		return nil
	}
	r.discovery.Clock = func() time.Time { return now }
	report, err := r.supervisor.Refresh(context.Background())
	if err == nil {
		err = r.launchSync.Sync(context.Background(), report)
	}
	status := workerProcessSupervisionStatus(report)
	status.Scope = "local_worker_process_registry"
	if err != nil {
		status.Error = err.Error()
	}
	return status
}

func workerProcessSupervisionStatus(report worker.WorkerProcessSupervisionReport) *receptionistpolicy.WorkOrderWorkerProcessSupervision {
	snapshot := report.Snapshot
	status := &receptionistpolicy.WorkOrderWorkerProcessSupervision{
		Ready:    report.Ready,
		ReadyN:   snapshot.Ready,
		Draining: snapshot.Draining,
		Retired:  snapshot.Retired,
		Expired:  snapshot.Expired,
		Invalid:  snapshot.Invalid,
		Workers:  make([]receptionistpolicy.WorkOrderWorkerProcessStatus, 0, len(snapshot.Workers)),
		Events:   make([]receptionistpolicy.WorkOrderWorkerProcessEvent, 0, len(report.Events)),
	}
	for _, entry := range snapshot.Workers {
		status.Workers = append(status.Workers, receptionistpolicy.WorkOrderWorkerProcessStatus{
			Name:            entry.Name,
			Backend:         string(entry.Backend),
			State:           entry.State,
			Health:          entry.Health,
			Readiness:       entry.Readiness,
			LastHeartbeat:   entry.LastHeartbeat,
			LaunchRequestID: entry.LaunchRequestID,
		})
	}
	for _, event := range report.Events {
		status.Events = append(status.Events, receptionistpolicy.WorkOrderWorkerProcessEvent{
			Kind:       event.Kind,
			WorkerName: event.WorkerName,
			From:       event.From,
			To:         event.To,
			Error:      event.Error,
		})
	}
	return status
}
