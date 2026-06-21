package worker

import (
	"fmt"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/tools"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

// MaterializedCapabilities is the worker-layer fact set for one DAG node.
// Coordinator roles declare refs; workers resolve the refs into prompt context,
// callable tools, and fail-closed diagnostics before any harness is entered.
type MaterializedCapabilities struct {
	Skills       []types.SkillBinding
	SkillContext []harness.SkillContext
	MCPServers   []types.MCPServerBinding
	MCPContexts  []harness.MCPContext
	AllowedTools []tools.Tool
	Capabilities harness.Capabilities
}

func materializeCapabilities(spec types.ExecutionSpec, resolver harness.SkillResolver, mcpContexts []harness.MCPContext, mcpTools []tools.Tool) MaterializedCapabilities {
	caps := CapabilitiesFor(spec.Agent.Role)
	allowedTools := AllowedToolsFor(spec.AllowedToolNames, spec.WorkspaceDir, caps)
	allowedTools = append(allowedTools, cloneTools(mcpTools)...)
	skills := cloneSkillBindings(spec.Skills)
	return MaterializedCapabilities{
		Skills:       skills,
		SkillContext: resolveSkillContexts(resolver, skills),
		MCPServers:   cloneMCPServerBindings(spec.MCPServers),
		MCPContexts:  cloneMCPContexts(mcpContexts),
		AllowedTools: allowedTools,
		Capabilities: caps,
	}
}

func resolveSkillContexts(resolver harness.SkillResolver, bindings []types.SkillBinding) []harness.SkillContext {
	if len(bindings) == 0 {
		return nil
	}
	if resolver == nil {
		return unavailableSkillContexts(bindings, "skill resolver unavailable")
	}
	contexts := resolver.ResolveSkills(bindings)
	return ensureDeclaredSkillContexts(bindings, contexts)
}

func unavailableSkillContexts(bindings []types.SkillBinding, reason string) []harness.SkillContext {
	var contexts []harness.SkillContext
	seen := make(map[string]bool)
	for _, binding := range bindings {
		name := strings.TrimSpace(binding.Name)
		if name == "" || !binding.Enabled || seen[name] {
			continue
		}
		seen[name] = true
		contexts = append(contexts, harness.SkillContext{
			Name:      name,
			Available: false,
			Error:     reason,
		})
	}
	return contexts
}

func ensureDeclaredSkillContexts(bindings []types.SkillBinding, contexts []harness.SkillContext) []harness.SkillContext {
	if len(bindings) == 0 {
		return contexts
	}
	out := cloneSkillContexts(contexts)
	byName := make(map[string]bool, len(out))
	for _, ctx := range out {
		name := strings.TrimSpace(ctx.Name)
		if name != "" {
			byName[name] = true
		}
	}
	seenBindings := make(map[string]bool)
	for _, binding := range bindings {
		name := strings.TrimSpace(binding.Name)
		if name == "" || !binding.Enabled || seenBindings[name] {
			continue
		}
		seenBindings[name] = true
		if byName[name] {
			continue
		}
		out = append(out, harness.SkillContext{
			Name:      name,
			Available: false,
			Error:     "skill resolver returned no context",
		})
	}
	return out
}

func requiredSkillError(bindings []types.SkillBinding, contexts []harness.SkillContext) error {
	required := make(map[string]bool)
	for _, binding := range bindings {
		name := strings.TrimSpace(binding.Name)
		if name == "" || !binding.Enabled || !binding.Required {
			continue
		}
		required[name] = true
	}
	if len(required) == 0 {
		return nil
	}
	byName := make(map[string]harness.SkillContext, len(contexts))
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
			problems = append(problems, fmt.Sprintf("%s: skill context missing", name))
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
	return fmt.Errorf("required skill unavailable: %s", strings.Join(problems, "; "))
}

func requiredSkillFailureResult(spec types.ExecutionSpec, launch LaunchContract, start time.Time, err error) types.Result {
	return capabilityFailureResult(spec, launch, start, err)
}

func capabilityFailureResult(spec types.ExecutionSpec, launch LaunchContract, start time.Time, err error) types.Result {
	backend := spec.Backend
	if launch.Backend != "" {
		backend = launch.Backend
	}
	errorText := ""
	if err != nil {
		errorText = err.Error()
	}
	return attachDiscoveredArtifacts(types.Result{
		TaskID:               spec.TaskID,
		Error:                errorText,
		Duration:             time.Since(start),
		SessionID:            spec.InputSessionID,
		CheckpointID:         spec.InputCheckpointID,
		WorkspaceSnapshotRef: spec.WorkspaceSnapshotRef,
		Backend:              backend,
		Degraded:             true,
		FallbackReason:       errorText,
	}, launch)
}
