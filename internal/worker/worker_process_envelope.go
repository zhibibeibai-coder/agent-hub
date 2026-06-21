package worker

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

const WorkerProcessLogArtifactName = "worker.log"

type WorkerProcessTaskEnvelope struct {
	TaskID               string            `json:"task_id"`
	NodeID               string            `json:"node_id"`
	SessionID            string            `json:"session_id"`
	CheckpointID         string            `json:"checkpoint_id"`
	WorkspaceSnapshotRef string            `json:"workspace_snapshot_ref"`
	Backend              types.BackendType `json:"backend"`
}

type WorkerProcessResultEnvelope struct {
	TaskID       string                       `json:"task_id"`
	Status       string                       `json:"status"`
	Duration     time.Duration                `json:"duration"`
	ArtifactRefs map[string]types.ArtifactRef `json:"artifact_refs"`
	LogRef       types.ArtifactRef            `json:"log_ref"`
}

type WorkerProcessContractWorker struct {
	worker orchestrator.Worker
}

func NewWorkerProcessContractWorker(worker orchestrator.Worker) *WorkerProcessContractWorker {
	if worker == nil {
		return nil
	}
	return &WorkerProcessContractWorker{worker: worker}
}

func (w *WorkerProcessContractWorker) Name() string {
	return w.worker.Name()
}

func (w *WorkerProcessContractWorker) SupportsBackend(backend types.BackendType) bool {
	if capable, ok := w.worker.(orchestrator.BackendCapableWorker); ok {
		return capable.SupportsBackend(backend)
	}
	return backend == ""
}

func (w *WorkerProcessContractWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	if err := ValidateWorkerProcessTaskEnvelope(NewWorkerProcessTaskEnvelope(spec)); err != nil {
		return types.Result{TaskID: spec.TaskID}, err
	}
	res, err := w.worker.Execute(ctx, spec)
	if validationErr := ValidateWorkerProcessResultEnvelope(NewWorkerProcessResultEnvelope(res)); validationErr != nil {
		if err != nil {
			return res, fmt.Errorf("%w; worker process result contract: %v", err, validationErr)
		}
		return res, validationErr
	}
	return res, err
}

func NewWorkerProcessTaskEnvelope(spec types.ExecutionSpec) WorkerProcessTaskEnvelope {
	return WorkerProcessTaskEnvelope{
		TaskID:               spec.TaskID,
		NodeID:               spec.NodeID,
		SessionID:            spec.InputSessionID,
		CheckpointID:         spec.InputCheckpointID,
		WorkspaceSnapshotRef: spec.WorkspaceSnapshotRef,
		Backend:              spec.Backend,
	}
}

func ValidateWorkerProcessTaskEnvelope(envelope WorkerProcessTaskEnvelope) error {
	if strings.TrimSpace(envelope.TaskID) == "" {
		return fmt.Errorf("worker process task envelope requires task_id")
	}
	if strings.TrimSpace(envelope.NodeID) == "" {
		return fmt.Errorf("worker process task envelope requires node_id")
	}
	if strings.TrimSpace(envelope.SessionID) == "" {
		return fmt.Errorf("worker process task envelope requires session_id")
	}
	if strings.TrimSpace(envelope.CheckpointID) == "" {
		return fmt.Errorf("worker process task envelope requires checkpoint_id")
	}
	if strings.TrimSpace(envelope.WorkspaceSnapshotRef) == "" {
		return fmt.Errorf("worker process task envelope requires workspace_snapshot_ref")
	}
	if envelope.Backend != types.BackendSandbox && envelope.Backend != types.BackendGoroutine {
		return fmt.Errorf("worker process task envelope backend %q is not supported", envelope.Backend)
	}
	return nil
}

func NewWorkerProcessResultEnvelope(res types.Result) WorkerProcessResultEnvelope {
	status := "succeeded"
	if strings.TrimSpace(res.Error) != "" {
		status = "failed"
	}
	return WorkerProcessResultEnvelope{
		TaskID:       res.TaskID,
		Status:       status,
		Duration:     res.Duration,
		ArtifactRefs: res.ArtifactRefs,
		LogRef:       res.ArtifactRefs[WorkerProcessLogArtifactName],
	}
}

func ValidateWorkerProcessResultEnvelope(envelope WorkerProcessResultEnvelope) error {
	if strings.TrimSpace(envelope.TaskID) == "" {
		return fmt.Errorf("worker process result envelope requires task_id")
	}
	if envelope.Status != "succeeded" && envelope.Status != "failed" && envelope.Status != "canceled" {
		return fmt.Errorf("worker process result envelope status %q is not supported", envelope.Status)
	}
	if envelope.Duration <= 0 {
		return fmt.Errorf("worker process result envelope requires positive duration")
	}
	if len(envelope.ArtifactRefs) == 0 {
		return fmt.Errorf("worker process result envelope requires artifact refs")
	}
	if strings.TrimSpace(envelope.LogRef.Ref) == "" {
		return fmt.Errorf("worker process result envelope requires log ref")
	}
	return nil
}
