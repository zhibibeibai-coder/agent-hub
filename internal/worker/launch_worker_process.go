package worker

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type WorkerProcessLauncher struct {
	queue        *FileWorkerProcessQueue
	registryPath string
	statusPath   string
	autoDaemon   bool
	clock        func() time.Time
}

func NewWorkerProcessLauncher(queuePath, registryPath, statusPath string) *WorkerProcessLauncher {
	queue := NewFileWorkerProcessQueue(queuePath)
	if queue == nil || strings.TrimSpace(registryPath) == "" {
		return nil
	}
	return &WorkerProcessLauncher{
		queue:        queue,
		registryPath: strings.TrimSpace(registryPath),
		statusPath:   strings.TrimSpace(statusPath),
		clock:        time.Now,
	}
}

func (l *WorkerProcessLauncher) WithClock(clock func() time.Time) *WorkerProcessLauncher {
	if l == nil {
		return nil
	}
	clone := *l
	clone.queue = l.queue.WithClock(clock)
	if clock != nil {
		clone.clock = clock
	}
	return &clone
}

func (l *WorkerProcessLauncher) WithAutoDaemon(enabled bool, claimTimeout time.Duration) *WorkerProcessLauncher {
	if l == nil {
		return nil
	}
	clone := *l
	clone.autoDaemon = enabled
	if claimTimeout > 0 {
		clone.queue = clone.queue.WithClaimTimeout(claimTimeout)
	}
	return &clone
}

func (l *WorkerProcessLauncher) LaunchWorker(ctx context.Context, req WorkerLaunchRequest) error {
	if l == nil {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if req.Backend != types.BackendSandbox && req.Backend != types.BackendGoroutine {
		return fmt.Errorf("worker process launcher does not support backend %q", req.Backend)
	}
	spec := workerProcessSpecFromLaunchRequest(req)
	if err := l.queue.Enqueue(ctx, spec); err != nil {
		return err
	}
	workerName := launchWorkerName(req)
	if err := writeWorkerRegistryRegistration(l.registryPath, fileWorkerRegistration{
		Name:            workerName,
		Type:            "worker-process",
		Backend:         string(req.Backend),
		LastHeartbeat:   l.now().Format(time.RFC3339),
		ContractVersion: WorkerProcessContractV1,
		Health:          "healthy",
		Readiness:       "ready",
		LaunchRequestID: req.ID,
		Provisioner:     "worker-process",
		ProvisionedAt:   l.now().Format(time.RFC3339),
		SandboxTemplate: req.SandboxTemplate,
	}); err != nil {
		return err
	}
	if err := l.writeReadyStatus(ctx, workerName, req.Backend); err != nil {
		return err
	}
	if !l.autoDaemon {
		return nil
	}
	return l.runLocalDaemonOnce(ctx, workerName, req.Backend)
}

func (l *WorkerProcessLauncher) runLocalDaemonOnce(ctx context.Context, workerName string, backend types.BackendType) error {
	daemon := WorkerProcessDaemon{
		Worker:       NewLocalWorkerProcessWorker(workerName, backend),
		Queue:        l.queue,
		RegistryPath: "",
		StatusPath:   l.statusPath,
		Backend:      backend,
		Clock:        l.clock,
	}
	_, err := daemon.RunOnce(ctx)
	statusCtx := context.WithoutCancel(ctx)
	health := "healthy"
	if err != nil {
		health = "unhealthy"
	}
	retireErr := daemon.writeStatus(statusCtx, health, "retired", daemon.lastTaskID(statusCtx), err)
	if err != nil {
		return err
	}
	if retireErr != nil {
		return retireErr
	}
	return err
}

func workerProcessSpecFromLaunchRequest(req WorkerLaunchRequest) types.ExecutionSpec {
	return types.ExecutionSpec{
		TaskID:               req.TaskID,
		NodeID:               req.NodeID,
		Goal:                 req.Reason,
		Input:                req.Reason,
		InputCheckpointID:    req.InputCheckpointID,
		InputSessionID:       req.SessionID,
		WorkspaceSnapshotRef: req.WorkspaceSnapshotRef,
		WorkspaceDir:         req.WorkspaceDir,
		SandboxTemplate:      req.SandboxTemplate,
		RequireSandbox:       req.RequireSandbox,
		Skills:               cloneSkillBindings(req.Skills),
		MCPServers:           cloneMCPServerBindings(req.MCPServers),
		ArtifactDir:          filepath.Join("memory-stores", "worker-process-artifacts", req.ID),
		ArtifactNamespace:    req.ID,
		Backend:              req.Backend,
		Task: types.Task{
			ID:    req.TaskID,
			Goal:  req.Reason,
			Input: req.Reason,
			Agent: types.AgentSpec{
				Name:  launchWorkerName(req),
				Role:  req.AgentRole,
				Model: req.ModelOverride,
			},
		},
		Agent: types.AgentSpec{
			Name:  launchWorkerName(req),
			Role:  req.AgentRole,
			Model: req.ModelOverride,
		},
	}
}

func (l *WorkerProcessLauncher) writeReadyStatus(ctx context.Context, workerName string, backend types.BackendType) error {
	if strings.TrimSpace(l.statusPath) == "" {
		return nil
	}
	return WorkerProcessDaemon{
		Worker:     launchStatusWorker{name: workerName},
		StatusPath: l.statusPath,
		Backend:    backend,
		Clock:      l.clock,
	}.writeStatus(ctx, "healthy", "ready", "", nil)
}

func (l *WorkerProcessLauncher) now() time.Time {
	if l.clock == nil {
		return time.Now().UTC()
	}
	return l.clock().UTC()
}

type launchStatusWorker struct {
	name string
}

func (w launchStatusWorker) Name() string { return w.name }

func (w launchStatusWorker) Execute(context.Context, types.ExecutionSpec) (types.Result, error) {
	return types.Result{}, fmt.Errorf("launch status worker cannot execute tasks")
}
