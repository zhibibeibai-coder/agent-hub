package worker

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	hubtools "github.com/zhibibeibai-coder/agent-hub/internal/tools"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type stubHarness struct{}

func (stubHarness) Name() string { return "stub" }

func (stubHarness) Run(ctx context.Context, input harness.Input, env harness.Env) (harness.Output, error) {
	return harness.Output{Content: "ok", Model: "stub", TokensUsed: 1}, nil
}

type captureEnvHarness struct {
	env   harness.Env
	calls int
}

func (h *captureEnvHarness) Name() string { return "capture-env" }

func (h *captureEnvHarness) Run(ctx context.Context, input harness.Input, env harness.Env) (harness.Output, error) {
	h.calls++
	h.env = env
	return harness.Output{Content: "ok", Model: "capture", TokensUsed: 1}, nil
}

type stubSkillResolver struct {
	seen []types.SkillBinding
}

func (r *stubSkillResolver) ResolveSkills(bindings []types.SkillBinding) []harness.SkillContext {
	r.seen = append(r.seen, bindings...)
	var contexts []harness.SkillContext
	for _, binding := range bindings {
		if !binding.Enabled {
			continue
		}
		contexts = append(contexts, harness.SkillContext{
			Name:         binding.Name,
			Description:  "materialized " + binding.Name,
			Instructions: "follow " + binding.Name,
			Available:    true,
		})
	}
	return contexts
}

type unavailableSkillResolver struct {
	reason string
}

func (r unavailableSkillResolver) ResolveSkills(bindings []types.SkillBinding) []harness.SkillContext {
	var contexts []harness.SkillContext
	for _, binding := range bindings {
		if !binding.Enabled {
			continue
		}
		contexts = append(contexts, harness.SkillContext{
			Name:      binding.Name,
			Available: false,
			Error:     r.reason,
		})
	}
	return contexts
}

type stubMCPTool struct {
	name string
}

func (t stubMCPTool) Name() string { return t.name }

func (t stubMCPTool) Schema() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}

func (t stubMCPTool) Call(ctx context.Context, args map[string]any) (string, error) {
	return "stub mcp result", nil
}

type recordingMCPManager struct {
	acquired []MCPSessionSpec
	closed   int
	err      error
}

func (m *recordingMCPManager) Acquire(ctx context.Context, spec MCPSessionSpec) (MCPRuntimeSession, error) {
	m.acquired = append(m.acquired, spec)
	if m.err != nil {
		return nil, m.err
	}
	return staticMCPSession{
		contexts: []harness.MCPContext{{
			Name:      "research-memory",
			Transport: "stdio",
			Available: true,
			Tools:     []string{"mcp__research_memory__search_memory"},
		}},
		tools: []hubtools.Tool{stubMCPTool{name: "mcp__research_memory__search_memory"}},
		close: func(context.Context) error {
			m.closed++
			return nil
		},
	}, nil
}

func TestRegistry_PrimaryBackendHonorsGoroutinePolicy(t *testing.T) {
	registry := NewRegistry(llm.NewClient(llm.Config{}), RegistryConfig{
		WorkerCount:   1,
		PoolSize:      1,
		LBStrategy:    LBStrategy("round_robin"),
		BackendPolicy: "goroutine_only",
		SandboxAPIURL: "http://127.0.0.1:1",
		SandboxTplID:  "tpl",
	})

	if got := registry.PrimaryBackend(); got != types.BackendGoroutine {
		t.Fatalf("expected goroutine backend, got %s", got)
	}
}

func TestRegistry_SandboxFirstDoesNotRequireSandbox(t *testing.T) {
	registry := NewRegistry(llm.NewClient(llm.Config{}), RegistryConfig{
		WorkerCount:   1,
		PoolSize:      1,
		LBStrategy:    LBStrategy("round_robin"),
		BackendPolicy: "sandbox_first",
	})

	if registry.RequireSandbox() {
		t.Fatalf("sandbox_first should allow explicit degraded fallback")
	}
}

func TestPoolBindLaunchContract_RequireSandboxOnlyWhenSpecRequiresIt(t *testing.T) {
	worker := NewSandboxWorker("sandbox-1", llm.NewClient(llm.Config{}), SandboxConfig{})
	pool := NewPool([]orchestrator.Worker{worker}, PoolConfig{
		Size:     1,
		Strategy: LBStrategy("round_robin"),
	})

	optional, ok := pool.bindLaunchContract(worker, types.ExecutionSpec{
		TaskID:  "optional",
		Agent:   types.AgentSpec{Role: "reviewer"},
		Backend: types.BackendSandbox,
	}).(*SandboxWorker)
	if !ok {
		t.Fatalf("expected optional sandbox worker clone")
	}
	if optional.launch.RequireSandbox {
		t.Fatalf("sandbox launch should not require sandbox unless spec explicitly requires it")
	}

	required, ok := pool.bindLaunchContract(worker, types.ExecutionSpec{
		TaskID:         "required",
		Agent:          types.AgentSpec{Role: "reviewer"},
		Backend:        types.BackendSandbox,
		RequireSandbox: true,
	}).(*SandboxWorker)
	if !ok {
		t.Fatalf("expected required sandbox worker clone")
	}
	if !required.launch.RequireSandbox {
		t.Fatalf("expected explicit RequireSandbox to be preserved in launch contract")
	}
}

func TestPoolBindLaunchContract_SandboxReceivesHarnessContext(t *testing.T) {
	worker := NewSandboxWorker("sandbox-1", llm.NewClient(llm.Config{}), SandboxConfig{})
	pool := NewPool([]orchestrator.Worker{worker}, PoolConfig{
		Size:     1,
		Strategy: LBStrategy("round_robin"),
		HarnessResolver: func(role string) harness.Harness {
			return stubHarness{}
		},
	})

	spec := types.ExecutionSpec{
		TaskID:            "task-1",
		InputSessionID:    "sess-1",
		InputCheckpointID: "ckpt-1",
		WorkspaceDir:      t.TempDir(),
		ModelOverride:     "model-x",
		AllowedToolNames:  []string{"read_file"},
		Agent:             types.AgentSpec{Role: "reviewer"},
		Backend:           types.BackendSandbox,
	}

	bound, ok := pool.bindLaunchContract(worker, spec).(*SandboxWorker)
	if !ok {
		t.Fatalf("expected sandbox worker clone")
	}
	if bound.harness == nil {
		t.Fatalf("expected harness to be bound")
	}
	if bound.env.Workspace != spec.WorkspaceDir {
		t.Fatalf("expected workspace %q, got %q", spec.WorkspaceDir, bound.env.Workspace)
	}
	if bound.env.Session == nil || bound.env.Session.SessionID != "sess-1" || bound.env.Session.SnapshotID != "ckpt-1" {
		t.Fatalf("expected session checkpoint to be bound, got %#v", bound.env.Session)
	}
	if bound.launch.Backend != types.BackendSandbox {
		t.Fatalf("expected sandbox launch backend, got %s", bound.launch.Backend)
	}
}

func TestPoolBindLaunchContract_PassesRoleSkillsAndMCPServersToHarnessEnv(t *testing.T) {
	worker := NewSandboxWorker("sandbox-1", llm.NewClient(llm.Config{}), SandboxConfig{})
	pool := NewPool([]orchestrator.Worker{worker}, PoolConfig{
		Size:     1,
		Strategy: LBStrategy("round_robin"),
		HarnessResolver: func(role string) harness.Harness {
			return stubHarness{}
		},
	})

	spec := types.ExecutionSpec{
		TaskID:       "task-1",
		WorkspaceDir: t.TempDir(),
		Agent:        types.AgentSpec{Role: "researcher"},
		Backend:      types.BackendSandbox,
		Skills: []types.SkillBinding{
			{Name: "learn", Enabled: true, Config: map[string]any{"depth": "focused"}},
		},
		MCPServers: []types.MCPServerBinding{
			{Name: "research-memory", Transport: "stdio", Command: "memory-mcp", Args: []string{"--readonly"}, Env: map[string]string{"MODE": "readonly"}, Enabled: true},
		},
	}

	bound, ok := pool.bindLaunchContract(worker, spec).(*SandboxWorker)
	if !ok {
		t.Fatalf("expected sandbox worker clone")
	}
	if len(bound.launch.Skills) != 1 || bound.launch.Skills[0].Name != "learn" {
		t.Fatalf("expected launch skills to be bound, got %#v", bound.launch.Skills)
	}
	if len(bound.env.Skills) != 1 || bound.env.Skills[0].Config["depth"] != "focused" {
		t.Fatalf("expected env skills to be bound, got %#v", bound.env.Skills)
	}
	if len(bound.launch.MCPServers) != 1 || bound.launch.MCPServers[0].Name != "research-memory" {
		t.Fatalf("expected launch MCP refs to be bound, got %#v", bound.launch.MCPServers)
	}
	if len(bound.env.MCPServers) != 1 || bound.env.MCPServers[0].Args[0] != "--readonly" || bound.env.MCPServers[0].Env["MODE"] != "readonly" {
		t.Fatalf("expected env MCP refs to be bound, got %#v", bound.env.MCPServers)
	}

	spec.Skills[0].Config["depth"] = "mutated"
	spec.MCPServers[0].Args[0] = "--mutated"
	spec.MCPServers[0].Env["MODE"] = "mutated"
	if bound.env.Skills[0].Config["depth"] != "focused" {
		t.Fatalf("expected skill config to be copied, got %#v", bound.env.Skills[0].Config)
	}
	if bound.env.MCPServers[0].Args[0] != "--readonly" || bound.env.MCPServers[0].Env["MODE"] != "readonly" {
		t.Fatalf("expected MCP binding to be copied, got %#v", bound.env.MCPServers[0])
	}
}

func TestPoolBindLaunchContract_MaterializesEnabledSkillsIntoHarnessEnv(t *testing.T) {
	resolver := &stubSkillResolver{}
	worker := NewSandboxWorker("sandbox-1", llm.NewClient(llm.Config{}), SandboxConfig{})
	pool := NewPool([]orchestrator.Worker{worker}, PoolConfig{
		Size:          1,
		Strategy:      LBStrategy("round_robin"),
		SkillResolver: resolver,
		HarnessResolver: func(role string) harness.Harness {
			return stubHarness{}
		},
	})

	spec := types.ExecutionSpec{
		TaskID:       "task-1",
		WorkspaceDir: t.TempDir(),
		Agent:        types.AgentSpec{Role: "coder"},
		Backend:      types.BackendSandbox,
		Skills: []types.SkillBinding{
			{Name: "tdd", Enabled: true},
			{Name: "disabled", Enabled: false},
		},
	}

	bound, ok := pool.bindLaunchContract(worker, spec).(*SandboxWorker)
	if !ok {
		t.Fatalf("expected sandbox worker clone")
	}
	if len(resolver.seen) != 2 {
		t.Fatalf("expected resolver to receive both declared skills, got %#v", resolver.seen)
	}
	if len(bound.env.SkillContexts) != 1 {
		t.Fatalf("expected one materialized enabled skill context, got %#v", bound.env.SkillContexts)
	}
	if bound.env.SkillContexts[0].Name != "tdd" || bound.env.SkillContexts[0].Instructions != "follow tdd" {
		t.Fatalf("unexpected materialized skill context: %#v", bound.env.SkillContexts[0])
	}
}

func TestPoolDispatchAcquiresAndReleasesMCPRuntimePerNode(t *testing.T) {
	capture := &captureEnvHarness{}
	manager := &recordingMCPManager{}
	worker := NewGoroutineWorker("goroutine-1", llm.NewClient(llm.Config{}))
	pool := NewPool([]orchestrator.Worker{worker}, PoolConfig{
		Size:       1,
		Strategy:   LBStrategy("round_robin"),
		MCPManager: manager,
		HarnessResolver: func(role string) harness.Harness {
			return capture
		},
	})

	spec := types.ExecutionSpec{
		TaskID:            "task-1",
		NodeID:            "node-1",
		InputSessionID:    "session-1",
		InputCheckpointID: "ckpt-1",
		WorkspaceDir:      t.TempDir(),
		Agent:             types.AgentSpec{Role: "researcher"},
		Backend:           types.BackendGoroutine,
		MCPServers: []types.MCPServerBinding{
			{Name: "research-memory", Transport: "stdio", Command: "secret-command", Env: map[string]string{"SECRET": "no-leak"}, Enabled: true},
			{Name: "disabled", Enabled: false},
		},
	}

	if _, err := pool.Dispatch(context.Background(), spec); err != nil {
		t.Fatalf("Dispatch returned error: %v", err)
	}
	if len(manager.acquired) != 1 {
		t.Fatalf("expected one MCP acquire, got %#v", manager.acquired)
	}
	acquired := manager.acquired[0]
	if acquired.TaskID != "task-1" || acquired.NodeID != "node-1" || acquired.Role != "researcher" ||
		acquired.SessionID != "session-1" || acquired.InputCheckpointID != "ckpt-1" {
		t.Fatalf("MCP acquire spec lost node/session context: %#v", acquired)
	}
	if len(acquired.Servers) != 2 || acquired.Servers[0].Env["SECRET"] != "no-leak" {
		t.Fatalf("MCP manager should receive copied declared refs, got %#v", acquired.Servers)
	}
	if manager.closed != 1 {
		t.Fatalf("expected MCP runtime to be released once, got %d", manager.closed)
	}
	if len(capture.env.MCPContexts) != 1 || !capture.env.MCPContexts[0].Available || capture.env.MCPContexts[0].Tools[0] != "mcp__research_memory__search_memory" {
		t.Fatalf("expected runtime MCP context in harness env, got %#v", capture.env.MCPContexts)
	}
	if !hasAllowedTool(capture.env.AllowedTools, "mcp__research_memory__search_memory") {
		t.Fatalf("expected runtime MCP tool to be mounted, got %#v", capture.env.AllowedTools)
	}

	spec.MCPServers[0].Env["SECRET"] = "mutated"
	if manager.acquired[0].Servers[0].Env["SECRET"] != "no-leak" {
		t.Fatalf("MCP acquire spec should be deep-copied, got %#v", manager.acquired[0].Servers[0].Env)
	}
}

func hasAllowedTool(allowed []hubtools.Tool, name string) bool {
	for _, tool := range allowed {
		if tool.Name() == name {
			return true
		}
	}
	return false
}

func TestPoolDispatchMCPAcquireFailureDoesNotFailOpen(t *testing.T) {
	capture := &captureEnvHarness{}
	manager := &recordingMCPManager{err: errors.New("boom")}
	worker := NewGoroutineWorker("goroutine-1", llm.NewClient(llm.Config{}))
	pool := NewPool([]orchestrator.Worker{worker}, PoolConfig{
		Size:       1,
		Strategy:   LBStrategy("round_robin"),
		MCPManager: manager,
		HarnessResolver: func(role string) harness.Harness {
			return capture
		},
	})

	_, err := pool.Dispatch(context.Background(), types.ExecutionSpec{
		TaskID:       "task-1",
		WorkspaceDir: t.TempDir(),
		Agent:        types.AgentSpec{Role: "researcher"},
		Backend:      types.BackendGoroutine,
		MCPServers: []types.MCPServerBinding{
			{Name: "research-memory", Transport: "stdio", Command: "secret-command", Enabled: true},
		},
	})
	if err != nil {
		t.Fatalf("MCP acquire failure should not fail the task by default, got %v", err)
	}
	if len(capture.env.MCPContexts) != 1 || capture.env.MCPContexts[0].Available ||
		capture.env.MCPContexts[0].Error == "" {
		t.Fatalf("expected unavailable MCP context after acquire failure, got %#v", capture.env.MCPContexts)
	}
	if manager.closed != 0 {
		t.Fatalf("failed MCP acquire should not release a missing session, got %d", manager.closed)
	}
}

func TestPoolDispatchRequiredMCPAcquireFailureFailsClosed(t *testing.T) {
	capture := &captureEnvHarness{}
	manager := &recordingMCPManager{err: errors.New("boom")}
	worker := NewGoroutineWorker("goroutine-1", llm.NewClient(llm.Config{}))
	pool := NewPool([]orchestrator.Worker{worker}, PoolConfig{
		Size:       1,
		Strategy:   LBStrategy("round_robin"),
		MCPManager: manager,
		HarnessResolver: func(role string) harness.Harness {
			return capture
		},
	})

	res, err := pool.Dispatch(context.Background(), types.ExecutionSpec{
		TaskID:               "task-1",
		InputSessionID:       "session-1",
		InputCheckpointID:    "ckpt-1",
		WorkspaceSnapshotRef: "ws-1",
		WorkspaceDir:         t.TempDir(),
		Agent:                types.AgentSpec{Role: "researcher"},
		Backend:              types.BackendGoroutine,
		MCPServers: []types.MCPServerBinding{
			{Name: "research-memory", Transport: "stdio", Command: "secret-command", Enabled: true, Required: true},
		},
	})
	if err == nil {
		t.Fatalf("required MCP acquire failure should fail closed")
	}
	if capture.calls != 0 {
		t.Fatalf("required MCP failure should not enter harness, got %d calls", capture.calls)
	}
	if !strings.Contains(err.Error(), "required MCP unavailable") ||
		!strings.Contains(err.Error(), "research-memory") ||
		!strings.Contains(err.Error(), "boom") {
		t.Fatalf("expected required MCP diagnostic error, got %v", err)
	}
	if !res.Degraded || !strings.Contains(res.FallbackReason, "required MCP unavailable") {
		t.Fatalf("expected degraded required-MCP result, got %#v", res)
	}
	if res.SessionID != "session-1" || res.CheckpointID != "ckpt-1" || res.WorkspaceSnapshotRef != "ws-1" {
		t.Fatalf("required MCP failure should preserve session/checkpoint/workspace refs, got %#v", res)
	}
	if manager.closed != 0 {
		t.Fatalf("failed MCP acquire should not release a missing session, got %d", manager.closed)
	}
}

func TestPoolDispatchUnconfiguredMCPManagerMarksRefsUnavailable(t *testing.T) {
	capture := &captureEnvHarness{}
	worker := NewGoroutineWorker("goroutine-1", llm.NewClient(llm.Config{}))
	pool := NewPool([]orchestrator.Worker{worker}, PoolConfig{
		Size:     1,
		Strategy: LBStrategy("round_robin"),
		HarnessResolver: func(role string) harness.Harness {
			return capture
		},
	})

	_, err := pool.Dispatch(context.Background(), types.ExecutionSpec{
		TaskID:       "task-1",
		WorkspaceDir: t.TempDir(),
		Agent:        types.AgentSpec{Role: "researcher"},
		Backend:      types.BackendGoroutine,
		MCPServers: []types.MCPServerBinding{
			{Name: "repo-filesystem", Transport: "configured", Command: "secret-command", Enabled: true},
			{Name: "disabled", Enabled: false},
		},
	})
	if err != nil {
		t.Fatalf("Dispatch returned error: %v", err)
	}
	if len(capture.env.MCPContexts) != 1 ||
		capture.env.MCPContexts[0].Name != "repo-filesystem" ||
		capture.env.MCPContexts[0].Available ||
		capture.env.MCPContexts[0].Error != "MCP runtime manager not configured" {
		t.Fatalf("expected explicit unavailable context for unconfigured MCP manager, got %#v", capture.env.MCPContexts)
	}
}

func TestPoolDispatchRequiredSkillUnavailableFailsClosedBeforeHarness(t *testing.T) {
	capture := &captureEnvHarness{}
	workspaceDir := t.TempDir()
	artifactDir := filepath.Join(workspaceDir, "artifacts")
	writeTestArtifact(t, artifactDir)
	worker := NewGoroutineWorker("goroutine-1", llm.NewClient(llm.Config{}))
	pool := NewPool([]orchestrator.Worker{worker}, PoolConfig{
		Size:          1,
		Strategy:      LBStrategy("round_robin"),
		SkillResolver: unavailableSkillResolver{reason: "SKILL.md not found"},
		HarnessResolver: func(role string) harness.Harness {
			return capture
		},
	})

	res, err := pool.Dispatch(context.Background(), types.ExecutionSpec{
		TaskID:               "task-1",
		InputSessionID:       "session-1",
		InputCheckpointID:    "ckpt-1",
		WorkspaceSnapshotRef: "ws-1",
		WorkspaceDir:         workspaceDir,
		ArtifactDir:          artifactDir,
		ArtifactNamespace:    "skill_node",
		Agent:                types.AgentSpec{Role: "researcher"},
		Backend:              types.BackendGoroutine,
		Skills: []types.SkillBinding{
			{Name: "learn", Enabled: true, Required: true},
		},
	})
	if err == nil {
		t.Fatalf("required skill materialization failure should fail closed")
	}
	if capture.calls != 0 {
		t.Fatalf("required skill failure should not enter harness, got %d calls", capture.calls)
	}
	if !strings.Contains(err.Error(), "required skill unavailable") ||
		!strings.Contains(err.Error(), "learn") ||
		!strings.Contains(err.Error(), "SKILL.md not found") {
		t.Fatalf("expected required skill diagnostic error, got %v", err)
	}
	if !res.Degraded || !strings.Contains(res.FallbackReason, "required skill unavailable") {
		t.Fatalf("expected degraded required-skill result, got %#v", res)
	}
	if res.SessionID != "session-1" || res.CheckpointID != "ckpt-1" || res.WorkspaceSnapshotRef != "ws-1" {
		t.Fatalf("required skill failure should preserve session/checkpoint/workspace refs, got %#v", res)
	}
	assertPreflightArtifactRef(t, res, "skill_node")
}

func TestPoolDispatchOptionalSkillUnavailableReachesHarnessAsContext(t *testing.T) {
	capture := &captureEnvHarness{}
	worker := NewGoroutineWorker("goroutine-1", llm.NewClient(llm.Config{}))
	pool := NewPool([]orchestrator.Worker{worker}, PoolConfig{
		Size:          1,
		Strategy:      LBStrategy("round_robin"),
		SkillResolver: unavailableSkillResolver{reason: "SKILL.md not found"},
		HarnessResolver: func(role string) harness.Harness {
			return capture
		},
	})

	_, err := pool.Dispatch(context.Background(), types.ExecutionSpec{
		TaskID:       "task-1",
		WorkspaceDir: t.TempDir(),
		Agent:        types.AgentSpec{Role: "researcher"},
		Backend:      types.BackendGoroutine,
		Skills: []types.SkillBinding{
			{Name: "learn", Enabled: true},
		},
	})
	if err != nil {
		t.Fatalf("optional unavailable skill should not fail task: %v", err)
	}
	if capture.calls != 1 {
		t.Fatalf("optional skill should enter harness once, got %d calls", capture.calls)
	}
	if len(capture.env.SkillContexts) != 1 ||
		capture.env.SkillContexts[0].Name != "learn" ||
		capture.env.SkillContexts[0].Available ||
		capture.env.SkillContexts[0].Error != "SKILL.md not found" {
		t.Fatalf("expected unavailable optional skill context in harness env, got %#v", capture.env.SkillContexts)
	}
}
