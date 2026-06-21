package worker

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/tools"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

// MCPManager owns per-node MCP runtime lifecycle at the worker layer.
// Coordinator roles only declare refs; workers decide whether/how to materialize them.
type MCPManager interface {
	Acquire(ctx context.Context, spec MCPSessionSpec) (MCPRuntimeSession, error)
}

type MCPSessionSpec struct {
	TaskID            string
	NodeID            string
	Role              string
	WorkspaceDir      string
	SessionID         string
	InputCheckpointID string
	Capabilities      harness.Capabilities
	Servers           []types.MCPServerBinding
}

type MCPRuntimeSession interface {
	Contexts() []harness.MCPContext
	Tools() []tools.Tool
	Close(ctx context.Context) error
}

// UnconfiguredMCPManager is the safe default. It never launches processes.
// Enabled refs become explicit unavailable runtime context instead of fail-open tools.
type UnconfiguredMCPManager struct{}

func NewUnconfiguredMCPManager() UnconfiguredMCPManager {
	return UnconfiguredMCPManager{}
}

func (UnconfiguredMCPManager) Acquire(ctx context.Context, spec MCPSessionSpec) (MCPRuntimeSession, error) {
	return staticMCPSession{contexts: unavailableMCPContexts(spec.Servers, "MCP runtime manager not configured")}, nil
}

type staticMCPSession struct {
	contexts []harness.MCPContext
	tools    []tools.Tool
	close    func(context.Context) error
}

func (s staticMCPSession) Contexts() []harness.MCPContext {
	return cloneMCPContexts(s.contexts)
}

func (s staticMCPSession) Tools() []tools.Tool {
	return cloneTools(s.tools)
}

func (s staticMCPSession) Close(ctx context.Context) error {
	if s.close == nil {
		return nil
	}
	return s.close(ctx)
}

func enabledMCPServers(bindings []types.MCPServerBinding) []types.MCPServerBinding {
	var out []types.MCPServerBinding
	for _, binding := range bindings {
		if strings.TrimSpace(binding.Name) == "" || !binding.Enabled {
			continue
		}
		out = append(out, binding)
	}
	return out
}

func unavailableMCPContexts(bindings []types.MCPServerBinding, reason string) []harness.MCPContext {
	enabled := enabledMCPServers(bindings)
	if len(enabled) == 0 {
		return nil
	}
	contexts := make([]harness.MCPContext, 0, len(enabled))
	for _, binding := range enabled {
		contexts = append(contexts, harness.MCPContext{
			Name:      binding.Name,
			Transport: binding.Transport,
			Available: false,
			Error:     reason,
		})
	}
	return contexts
}

func mcpAcquireErrorContexts(bindings []types.MCPServerBinding, err error) []harness.MCPContext {
	if err == nil {
		return nil
	}
	return unavailableMCPContexts(bindings, fmt.Sprintf("MCP acquire failed: %v", err))
}

func requiredMCPRuntimeError(bindings []types.MCPServerBinding, contexts []harness.MCPContext, acquireErr error) error {
	required := make(map[string]types.MCPServerBinding)
	for _, binding := range bindings {
		name := strings.TrimSpace(binding.Name)
		if name == "" || !binding.Enabled || !binding.Required {
			continue
		}
		required[name] = binding
	}
	if len(required) == 0 {
		return nil
	}

	byName := make(map[string]harness.MCPContext, len(contexts))
	for _, ctx := range contexts {
		name := strings.TrimSpace(ctx.Name)
		if name != "" {
			byName[name] = ctx
		}
	}

	var problems []string
	for name := range required {
		ctx, ok := byName[name]
		if !ok {
			if acquireErr != nil {
				problems = append(problems, fmt.Sprintf("%s: MCP acquire failed: %v", name, acquireErr))
			} else {
				problems = append(problems, fmt.Sprintf("%s: MCP runtime context missing", name))
			}
			continue
		}
		if !ctx.Available {
			reason := strings.TrimSpace(ctx.Error)
			if reason == "" {
				reason = "unavailable"
			}
			problems = append(problems, fmt.Sprintf("%s: %s", name, reason))
		}
	}
	if len(problems) == 0 {
		return nil
	}
	return fmt.Errorf("required MCP unavailable: %s", strings.Join(problems, "; "))
}

func requiredMCPFailureResult(spec types.ExecutionSpec, launch LaunchContract, start time.Time, err error) types.Result {
	backend := spec.Backend
	if launch.Backend != "" {
		backend = launch.Backend
	}
	return attachDiscoveredArtifacts(types.Result{
		TaskID:               spec.TaskID,
		Error:                err.Error(),
		Duration:             time.Since(start),
		SessionID:            spec.InputSessionID,
		CheckpointID:         spec.InputCheckpointID,
		WorkspaceSnapshotRef: spec.WorkspaceSnapshotRef,
		Backend:              backend,
		Degraded:             true,
		FallbackReason:       err.Error(),
	}, launch)
}

func acquireMCPRuntimeForSpec(ctx context.Context, manager MCPManager, spec types.ExecutionSpec, workspaceDir string, servers []types.MCPServerBinding) (MCPRuntimeSession, []harness.MCPContext, []tools.Tool, error) {
	if len(enabledMCPServers(servers)) == 0 {
		return nil, nil, nil, nil
	}
	if manager == nil {
		manager = NewUnconfiguredMCPManager()
	}
	session, err := manager.Acquire(ctx, MCPSessionSpec{
		TaskID:            spec.TaskID,
		NodeID:            spec.NodeID,
		Role:              spec.Agent.Role,
		WorkspaceDir:      workspaceDir,
		SessionID:         spec.InputSessionID,
		InputCheckpointID: spec.InputCheckpointID,
		Capabilities:      CapabilitiesFor(spec.Agent.Role),
		Servers:           cloneMCPServerBindings(servers),
	})
	if err != nil {
		return nil, mcpAcquireErrorContexts(servers, err), nil, err
	}
	if session == nil {
		return nil, unavailableMCPContexts(servers, "MCP runtime session unavailable"), nil, nil
	}
	return session, session.Contexts(), session.Tools(), nil
}
