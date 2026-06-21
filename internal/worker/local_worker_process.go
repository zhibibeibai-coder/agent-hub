package worker

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/artifact"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type LocalWorkerProcessWorker struct {
	name    string
	backend types.BackendType
}

func NewLocalWorkerProcessWorker(name string, backend types.BackendType) LocalWorkerProcessWorker {
	return LocalWorkerProcessWorker{name: strings.TrimSpace(name), backend: backend}
}

func (w LocalWorkerProcessWorker) Name() string {
	if w.name == "" {
		return "worker-process-local"
	}
	return w.name
}

func (w LocalWorkerProcessWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == w.backend
}

func (w LocalWorkerProcessWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	start := time.Now()
	if err := ctx.Err(); err != nil {
		return localWorkerProcessErrorResult(spec, w.backend, start, err), err
	}
	artifactDir := spec.ArtifactDir
	if strings.TrimSpace(artifactDir) == "" {
		artifactDir = filepath.Join("memory-stores", "worker-process-artifacts", spec.TaskID)
	}
	if err := os.MkdirAll(artifactDir, 0o755); err != nil {
		return localWorkerProcessErrorResult(spec, w.backend, start, err), err
	}
	output := strings.TrimSpace(spec.Input)
	if output == "" {
		output = strings.TrimSpace(spec.Goal)
	}
	if output == "" {
		output = "worker process task completed"
	}
	if err := os.WriteFile(filepath.Join(artifactDir, "result.txt"), []byte(output), 0o644); err != nil {
		return localWorkerProcessErrorResult(spec, w.backend, start, err), err
	}
	logText := fmt.Sprintf("worker=%s\ntask=%s\nnode=%s\nbackend=%s\n", w.Name(), spec.TaskID, spec.NodeID, w.backend)
	if err := os.WriteFile(filepath.Join(artifactDir, WorkerProcessLogArtifactName), []byte(logText), 0o644); err != nil {
		return localWorkerProcessErrorResult(spec, w.backend, start, err), err
	}
	refs, err := artifact.NewLocalStoreBackend().Discover(artifactDir, spec.ArtifactNamespace)
	if err != nil {
		return localWorkerProcessErrorResult(spec, w.backend, start, err), err
	}
	return types.Result{
		TaskID:               spec.TaskID,
		Output:               output,
		Duration:             time.Since(start),
		Model:                "local-worker-process",
		Tokens:               len(output) / 4,
		SessionID:            spec.InputSessionID,
		CheckpointID:         spec.InputCheckpointID,
		WorkspaceSnapshotRef: spec.WorkspaceSnapshotRef,
		ArtifactRefs:         refs,
		Artifacts:            artifact.LegacyPaths(refs),
		Backend:              w.backend,
	}, nil
}

func localWorkerProcessErrorResult(spec types.ExecutionSpec, backend types.BackendType, start time.Time, err error) types.Result {
	return types.Result{
		TaskID:               spec.TaskID,
		Error:                err.Error(),
		Duration:             time.Since(start),
		SessionID:            spec.InputSessionID,
		CheckpointID:         spec.InputCheckpointID,
		WorkspaceSnapshotRef: spec.WorkspaceSnapshotRef,
		Backend:              backend,
	}
}
