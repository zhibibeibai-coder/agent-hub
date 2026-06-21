package worker

import (
	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func (p *Pool) bindWorkerWithLaunch(worker orchestrator.Worker, spec types.ExecutionSpec, materialized MaterializedCapabilities, launch LaunchContract) orchestrator.Worker {
	role := spec.Agent.Role
	env := harness.Env{
		Workspace:     spec.WorkspaceDir,
		Model:         spec.ModelOverride,
		Skills:        cloneSkillBindings(launch.Skills),
		SkillContexts: cloneSkillContexts(materialized.SkillContext),
		MCPServers:    cloneMCPServerBindings(launch.MCPServers),
		MCPContexts:   cloneMCPContexts(launch.MCPContexts),
		AllowedTools:  launch.AllowedTools,
		Capabilities:  materialized.Capabilities,
		CommandRunner: newWorkerCommandRunner(),
		Session: &harness.SessionCheckpoint{
			SessionID:  spec.InputSessionID,
			SnapshotID: spec.InputCheckpointID,
		},
	}
	var h harness.Harness
	if p.harnessResolver != nil {
		h = p.harnessResolver(role)
	}
	switch w := worker.(type) {
	case *GoroutineWorker:
		return w.WithLaunch(h, env, launch)
	case *SandboxWorker:
		return w.WithLaunch(launch, h, env)
	default:
		return worker
	}
}
