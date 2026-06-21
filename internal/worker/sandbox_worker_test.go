package worker

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type countingHarness struct {
	calls     *int
	workspace *string
}

func (h countingHarness) Name() string { return "counting" }

func (h countingHarness) Run(ctx context.Context, input harness.Input, env harness.Env) (harness.Output, error) {
	*h.calls++
	if h.workspace != nil {
		*h.workspace = env.Workspace
	}
	return harness.Output{Content: "ran", Model: "counting", TokensUsed: 1}, nil
}

type failingHarness struct{}

func (h failingHarness) Name() string { return "failing" }

func (h failingHarness) Run(ctx context.Context, input harness.Input, env harness.Env) (harness.Output, error) {
	return harness.Output{}, errors.New("harness failed")
}

type lifecycleSandboxRuntime struct {
	session         *lifecycleSandboxSession
	events          []string
	acquireErr      error
	recordDeadlines bool
	deadlineLabels  []string
}

func (r *lifecycleSandboxRuntime) Acquire(ctx context.Context) (sandboxSession, error) {
	r.events = append(r.events, "acquire")
	r.recordDeadline("acquire", ctx)
	if r.acquireErr != nil {
		return nil, r.acquireErr
	}
	return r.session, nil
}

func (r *lifecycleSandboxRuntime) Release(handle sandboxSession) {
	r.events = append(r.events, "release")
}

func (r *lifecycleSandboxRuntime) HealthCheck(ctx context.Context) error { return nil }
func (r *lifecycleSandboxRuntime) Stats() map[string]any                 { return nil }
func (r *lifecycleSandboxRuntime) recordDeadline(label string, ctx context.Context) {
	if !r.recordDeadlines {
		return
	}
	if _, ok := ctx.Deadline(); ok {
		r.deadlineLabels = append(r.deadlineLabels, label)
	}
}

type lifecycleSandboxSession struct {
	runtime      *lifecycleSandboxRuntime
	uploadErr    error
	downloadErr  error
	executeErr   error
	executeArgs  [][]string
	mcpProcesses []*fakeMCPProcess
}

func (s *lifecycleSandboxSession) Execute(ctx context.Context, cmd string, args []string) (string, error) {
	s.runtime.events = append(s.runtime.events, "execute:"+cmd)
	s.runtime.recordDeadline("execute:"+cmd, ctx)
	s.executeArgs = append(s.executeArgs, append([]string(nil), args...))
	if s.executeErr != nil {
		return "partial stdout", s.executeErr
	}
	return "ok\n", nil
}

func (s *lifecycleSandboxSession) UploadWorkspace(ctx context.Context, localDir, remoteDir string) error {
	s.runtime.events = append(s.runtime.events, "upload:"+remoteDir)
	s.runtime.recordDeadline("upload:"+remoteDir, ctx)
	if s.uploadErr != nil {
		return s.uploadErr
	}
	return nil
}

func (s *lifecycleSandboxSession) DownloadWorkspace(ctx context.Context, remoteDir, localDir string) error {
	s.runtime.events = append(s.runtime.events, "download:"+remoteDir)
	s.runtime.recordDeadline("download:"+remoteDir, ctx)
	if s.downloadErr != nil {
		return s.downloadErr
	}
	artifactPath := filepath.Join(localDir, "artifacts", "result.txt")
	if err := os.MkdirAll(filepath.Dir(artifactPath), 0755); err != nil {
		return err
	}
	return os.WriteFile(artifactPath, []byte("from sandbox"), 0644)
}

func (s *lifecycleSandboxSession) StartStdioMCPProcess(ctx context.Context, spec MCPSessionSpec, server MCPServerLaunchSpec, workspace string) (MCPProcess, error) {
	s.runtime.events = append(s.runtime.events, "mcp:"+workspace+":"+server.Command)
	s.runtime.recordDeadline("mcp:"+workspace+":"+server.Command, ctx)
	process := newFakeMCPProcess()
	s.mcpProcesses = append(s.mcpProcesses, process)
	return process, nil
}

type lifecycleHarness struct {
	runtime          *lifecycleSandboxRuntime
	workspace        string
	allowedToolNames []string
	mcpContexts      []harness.MCPContext
}

func (h *lifecycleHarness) Name() string { return "lifecycle" }

func (h *lifecycleHarness) Run(ctx context.Context, input harness.Input, env harness.Env) (harness.Output, error) {
	h.runtime.events = append(h.runtime.events, "harness:"+env.Workspace)
	h.runtime.recordDeadline("harness:"+env.Workspace, ctx)
	h.workspace = env.Workspace
	h.mcpContexts = cloneMCPContexts(env.MCPContexts)
	for _, tool := range env.AllowedTools {
		h.allowedToolNames = append(h.allowedToolNames, tool.Name())
	}
	if env.CommandRunner != nil {
		if _, err := env.CommandRunner.Run(ctx, "echo ok", env.Workspace); err != nil {
			return harness.Output{}, err
		}
	}
	return harness.Output{Content: "sandbox lifecycle complete", Model: "fake", TokensUsed: 3}, nil
}

type failingLifecycleHarness struct {
	runtime   *lifecycleSandboxRuntime
	workspace string
}

func (h *failingLifecycleHarness) Name() string { return "failing-lifecycle" }

func (h *failingLifecycleHarness) Run(ctx context.Context, input harness.Input, env harness.Env) (harness.Output, error) {
	h.runtime.events = append(h.runtime.events, "harness:"+env.Workspace)
	h.workspace = env.Workspace
	return harness.Output{}, errors.New("harness failed")
}

func writeTestArtifact(t *testing.T, artifactDir string) {
	t.Helper()
	if err := os.MkdirAll(artifactDir, 0755); err != nil {
		t.Fatalf("create artifact dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(artifactDir, "preflight.txt"), []byte("preflight"), 0644); err != nil {
		t.Fatalf("write artifact: %v", err)
	}
}

func assertPreflightArtifactRef(t *testing.T, res types.Result, namespace string) {
	t.Helper()
	path := res.Artifacts["preflight.txt"]
	if path == "" {
		t.Fatalf("expected legacy preflight artifact path, got %#v", res.Artifacts)
	}
	ref, ok := res.ArtifactRefs["preflight.txt"]
	if !ok {
		t.Fatalf("expected structured preflight artifact ref, got %#v", res.ArtifactRefs)
	}
	if ref.Backend != "file" || ref.Namespace != namespace || ref.LocalPath != filepath.Clean(path) || ref.Ref != "file:"+filepath.Clean(path) {
		t.Fatalf("unexpected preflight artifact ref: %#v legacy=%q", ref, path)
	}
	if ref.SizeBytes != int64(len("preflight")) {
		t.Fatalf("unexpected preflight artifact size: %#v", ref)
	}
	expectedSHA := fmt.Sprintf("%x", sha256.Sum256([]byte("preflight")))
	if ref.SHA256 != expectedSHA {
		t.Fatalf("expected preflight sha %s, got %#v", expectedSHA, ref)
	}
}

func TestSandboxWorkerRequireSandboxFailsClosedWhenHarnessMissing(t *testing.T) {
	workspaceDir := t.TempDir()
	artifactDir := filepath.Join(workspaceDir, "artifacts")
	writeTestArtifact(t, artifactDir)
	runtime := &lifecycleSandboxRuntime{}
	runtime.session = &lifecycleSandboxSession{runtime: runtime}

	worker := NewSandboxWorker("sandbox-required", llm.NewClient(llm.Config{}), SandboxConfig{})
	worker.runtime = runtime
	worker = worker.WithLaunch(LaunchContract{
		Backend:           types.BackendSandbox,
		RequireSandbox:    true,
		WorkspaceDir:      workspaceDir,
		ArtifactDir:       artifactDir,
		ArtifactNamespace: "sandbox_node",
	}, nil, harness.Env{})

	res, err := worker.Execute(context.Background(), types.ExecutionSpec{
		TaskID:               "task-1",
		InputSessionID:       "session-1",
		InputCheckpointID:    "ckpt-1",
		WorkspaceSnapshotRef: "ws-1",
		Task:                 types.Task{ID: "task-1"},
		Agent:                types.AgentSpec{Role: "unknown"},
		Backend:              types.BackendSandbox,
	})
	if err == nil {
		t.Fatalf("expected required sandbox execution without harness to fail closed")
	}
	if len(runtime.events) != 0 {
		t.Fatalf("missing harness should fail before sandbox lifecycle starts, got %v", runtime.events)
	}
	if !res.Degraded || !strings.Contains(res.FallbackReason, "required sandbox harness unavailable") {
		t.Fatalf("expected required sandbox harness provenance, got %#v", res)
	}
	if res.SessionID != "session-1" || res.CheckpointID != "ckpt-1" || res.WorkspaceSnapshotRef != "ws-1" {
		t.Fatalf("missing harness failure should preserve session/checkpoint/workspace refs, got %#v", res)
	}
	assertPreflightArtifactRef(t, res, "sandbox_node")
}

func TestSandboxWorkerRequireSandboxFailsClosedWhenFactoryUnavailable(t *testing.T) {
	calls := 0
	workspaceDir := t.TempDir()
	artifactDir := filepath.Join(workspaceDir, "artifacts")
	writeTestArtifact(t, artifactDir)
	worker := NewSandboxWorker("sandbox-required", llm.NewClient(llm.Config{}), SandboxConfig{})
	worker.runtime = nil
	worker = worker.WithLaunch(LaunchContract{
		Backend:           types.BackendSandbox,
		RequireSandbox:    true,
		WorkspaceDir:      workspaceDir,
		ArtifactDir:       artifactDir,
		ArtifactNamespace: "sandbox_node",
	}, countingHarness{calls: &calls}, harness.Env{})

	res, err := worker.Execute(context.Background(), types.ExecutionSpec{
		TaskID:               "task-1",
		InputSessionID:       "session-1",
		InputCheckpointID:    "ckpt-1",
		WorkspaceSnapshotRef: "ws-1",
		Task:                 types.Task{ID: "task-1"},
		Agent:                types.AgentSpec{Role: "coder"},
		Backend:              types.BackendSandbox,
	})
	if err == nil {
		t.Fatalf("expected required sandbox execution to fail closed")
	}
	if calls != 0 {
		t.Fatalf("harness should not run without a required sandbox, got %d calls", calls)
	}
	if !res.Degraded || !strings.Contains(res.FallbackReason, "required sandbox factory unavailable") {
		t.Fatalf("expected degraded required-sandbox result, got %#v", res)
	}
	if res.SessionID != "session-1" || res.CheckpointID != "ckpt-1" || res.WorkspaceSnapshotRef != "ws-1" {
		t.Fatalf("required sandbox failure should preserve session/checkpoint/workspace refs, got %#v", res)
	}
	assertPreflightArtifactRef(t, res, "sandbox_node")
}

func TestSandboxWorkerRequireSandboxAcquireFailurePreservesProvenance(t *testing.T) {
	calls := 0
	workspaceDir := t.TempDir()
	artifactDir := filepath.Join(workspaceDir, "artifacts")
	writeTestArtifact(t, artifactDir)
	runtime := &lifecycleSandboxRuntime{acquireErr: errors.New("quota exhausted")}

	worker := NewSandboxWorker("sandbox-required", llm.NewClient(llm.Config{}), SandboxConfig{})
	worker.runtime = runtime
	worker = worker.WithLaunch(LaunchContract{
		Backend:           types.BackendSandbox,
		RequireSandbox:    true,
		WorkspaceDir:      workspaceDir,
		ArtifactDir:       artifactDir,
		ArtifactNamespace: "sandbox_node",
	}, countingHarness{calls: &calls}, harness.Env{})

	res, err := worker.Execute(context.Background(), types.ExecutionSpec{
		TaskID:               "task-1",
		InputSessionID:       "session-1",
		InputCheckpointID:    "ckpt-1",
		WorkspaceSnapshotRef: "ws-1",
		Task:                 types.Task{ID: "task-1"},
		Agent:                types.AgentSpec{Role: "coder"},
		Backend:              types.BackendSandbox,
	})
	if err == nil {
		t.Fatal("expected acquire failure")
	}
	if calls != 0 {
		t.Fatalf("harness should not run after required sandbox acquire failure, got %d calls", calls)
	}
	if got := strings.Join(runtime.events, " > "); got != "acquire" {
		t.Fatalf("unexpected lifecycle after acquire failure: %s", got)
	}
	if !res.Degraded || !strings.Contains(res.FallbackReason, "required sandbox unavailable") {
		t.Fatalf("expected required sandbox unavailable provenance, got %#v", res)
	}
	if res.SessionID != "session-1" || res.CheckpointID != "ckpt-1" || res.WorkspaceSnapshotRef != "ws-1" {
		t.Fatalf("acquire failure should preserve session/checkpoint/workspace refs, got %#v", res)
	}
	assertPreflightArtifactRef(t, res, "sandbox_node")
}

func TestSandboxWorkerRequireSandboxUploadFailurePreservesProvenance(t *testing.T) {
	calls := 0
	workspaceDir := t.TempDir()
	artifactDir := filepath.Join(workspaceDir, "artifacts")
	writeTestArtifact(t, artifactDir)
	runtime := &lifecycleSandboxRuntime{}
	session := &lifecycleSandboxSession{runtime: runtime, uploadErr: errors.New("upload denied")}
	runtime.session = session

	worker := NewSandboxWorker("sandbox-required", llm.NewClient(llm.Config{}), SandboxConfig{})
	worker.runtime = runtime
	worker = worker.WithLaunch(LaunchContract{
		Backend:           types.BackendSandbox,
		RequireSandbox:    true,
		WorkspaceDir:      workspaceDir,
		ArtifactDir:       artifactDir,
		ArtifactNamespace: "sandbox_node",
	}, countingHarness{calls: &calls}, harness.Env{})

	res, err := worker.Execute(context.Background(), types.ExecutionSpec{
		TaskID:               "task-1",
		InputSessionID:       "session-1",
		InputCheckpointID:    "ckpt-1",
		WorkspaceSnapshotRef: "ws-1",
		Task:                 types.Task{ID: "task-1"},
		Agent:                types.AgentSpec{Role: "coder"},
		Backend:              types.BackendSandbox,
	})
	if err == nil {
		t.Fatal("expected upload failure")
	}
	if calls != 0 {
		t.Fatalf("harness should not run after required sandbox upload failure, got %d calls", calls)
	}
	if got := strings.Join(runtime.events, " > "); got != "acquire > upload:/workspace > release" {
		t.Fatalf("unexpected lifecycle after upload failure: %s", got)
	}
	if !res.Degraded || !strings.Contains(res.FallbackReason, "required sandbox workspace upload failed") {
		t.Fatalf("expected upload failure provenance, got %#v", res)
	}
	if res.SessionID != "session-1" || res.CheckpointID != "ckpt-1" || res.WorkspaceSnapshotRef != "ws-1" {
		t.Fatalf("upload failure should preserve session/checkpoint/workspace refs, got %#v", res)
	}
	assertPreflightArtifactRef(t, res, "sandbox_node")
}

func TestSandboxWorkerOptionalMissingHarnessFailsWithoutSandboxLifecycle(t *testing.T) {
	workspaceDir := t.TempDir()
	artifactDir := filepath.Join(workspaceDir, "artifacts")
	writeTestArtifact(t, artifactDir)
	runtime := &lifecycleSandboxRuntime{}
	runtime.session = &lifecycleSandboxSession{runtime: runtime}

	worker := NewSandboxWorker("sandbox-no-harness", llm.NewClient(llm.Config{}), SandboxConfig{})
	worker.runtime = runtime
	worker = worker.WithLaunch(LaunchContract{
		Backend:           types.BackendSandbox,
		RequireSandbox:    false,
		WorkspaceDir:      workspaceDir,
		ArtifactDir:       artifactDir,
		ArtifactNamespace: "sandbox_node",
	}, nil, harness.Env{})

	res, err := worker.Execute(context.Background(), types.ExecutionSpec{
		TaskID:               "task-1",
		InputSessionID:       "session-1",
		InputCheckpointID:    "ckpt-1",
		WorkspaceSnapshotRef: "ws-1",
		Task:                 types.Task{ID: "task-1"},
		Agent:                types.AgentSpec{Role: "unknown"},
		Backend:              types.BackendSandbox,
	})
	if err == nil {
		t.Fatalf("optional no-harness sandbox execution should fail instead of using an LLM/code-block fallback")
	}
	if len(runtime.events) != 0 {
		t.Fatalf("missing harness should fail before sandbox lifecycle starts, got %v", runtime.events)
	}
	if !res.Degraded ||
		!strings.Contains(res.FallbackReason, "sandbox worker harness unavailable") ||
		!strings.Contains(res.FallbackReason, "no-harness sandbox execution disabled") {
		t.Fatalf("expected no-harness sandbox failure provenance, got %#v", res)
	}
	if res.SessionID != "session-1" || res.CheckpointID != "ckpt-1" || res.WorkspaceSnapshotRef != "ws-1" {
		t.Fatalf("missing harness failure should preserve session/checkpoint/workspace refs, got %#v", res)
	}
	assertPreflightArtifactRef(t, res, "sandbox_node")
}

func TestSandboxWorkerAcquiresMCPInsideSandboxLifecycle(t *testing.T) {
	workspaceDir := t.TempDir()
	artifactDir := filepath.Join(workspaceDir, "artifacts")
	runtime := &lifecycleSandboxRuntime{}
	session := &lifecycleSandboxSession{runtime: runtime}
	runtime.session = session
	h := &lifecycleHarness{runtime: runtime}
	worker := NewSandboxWorker("sandbox-lifecycle", llm.NewClient(llm.Config{}), SandboxConfig{})
	worker.runtime = runtime
	manager := NewSandboxProcessMCPManager(SandboxProcessMCPManagerConfig{
		Enabled:         true,
		AllowedCommands: []string{"sandbox-mcp"},
		StopTimeout:     time.Second,
	})
	pool := NewPool([]orchestrator.Worker{worker}, PoolConfig{
		Size:       1,
		Strategy:   LBStrategy("round_robin"),
		MCPManager: manager,
		HarnessResolver: func(role string) harness.Harness {
			return h
		},
	})

	res, err := pool.Dispatch(context.Background(), types.ExecutionSpec{
		TaskID:           "task-1",
		WorkspaceDir:     workspaceDir,
		ArtifactDir:      artifactDir,
		AllowedToolNames: []string{"read_file"},
		Agent:            types.AgentSpec{Role: "coder"},
		Backend:          types.BackendSandbox,
		MCPServers: []types.MCPServerBinding{
			{Name: "sandbox-stdio", Transport: "stdio", Command: "sandbox-mcp", Enabled: true},
		},
	})
	if err != nil {
		t.Fatalf("Dispatch returned error: %v", err)
	}
	if res.Degraded {
		t.Fatalf("real sandbox MCP lifecycle should not be degraded: %#v", res)
	}
	if h.workspace != "/workspace" {
		t.Fatalf("expected harness workspace /workspace, got %q", h.workspace)
	}
	if got := strings.Join(runtime.events, " > "); got != "acquire > upload:/workspace > mcp:/workspace:sandbox-mcp > harness:/workspace > execute:bash > download:/workspace > release" {
		t.Fatalf("unexpected sandbox MCP lifecycle order:\n%s", got)
	}
	if len(h.mcpContexts) != 1 || !h.mcpContexts[0].Available || h.mcpContexts[0].Tools[0] != "mcp__sandbox_stdio__echo" {
		t.Fatalf("expected available sandbox MCP context in harness env, got %#v", h.mcpContexts)
	}
	if !strings.Contains(strings.Join(h.allowedToolNames, ","), "mcp__sandbox_stdio__echo") {
		t.Fatalf("expected sandbox MCP tool to be mounted, got %v", h.allowedToolNames)
	}
	if len(session.mcpProcesses) != 1 || !session.mcpProcesses[0].stopped.Load() {
		t.Fatalf("expected sandbox MCP process to be stopped")
	}
}

func TestSandboxWorkerRequiredMCPUnavailableFailsClosedBeforeHarness(t *testing.T) {
	workspaceDir := t.TempDir()
	artifactDir := filepath.Join(workspaceDir, "artifacts")
	runtime := &lifecycleSandboxRuntime{}
	session := &lifecycleSandboxSession{runtime: runtime}
	runtime.session = session
	h := &lifecycleHarness{runtime: runtime}
	worker := NewSandboxWorker("sandbox-required-mcp", llm.NewClient(llm.Config{}), SandboxConfig{})
	worker.runtime = runtime
	manager := NewSandboxProcessMCPManager(SandboxProcessMCPManagerConfig{
		Enabled:         true,
		AllowedCommands: []string{"sandbox-mcp"},
		StopTimeout:     time.Second,
	})
	pool := NewPool([]orchestrator.Worker{worker}, PoolConfig{
		Size:       1,
		Strategy:   LBStrategy("round_robin"),
		MCPManager: manager,
		HarnessResolver: func(role string) harness.Harness {
			return h
		},
	})

	res, err := pool.Dispatch(context.Background(), types.ExecutionSpec{
		TaskID:               "task-1",
		InputSessionID:       "session-1",
		InputCheckpointID:    "ckpt-1",
		WorkspaceSnapshotRef: "ws-1",
		WorkspaceDir:         workspaceDir,
		ArtifactDir:          artifactDir,
		ArtifactNamespace:    "sandbox_node",
		AllowedToolNames:     []string{"read_file"},
		Agent:                types.AgentSpec{Role: "coder"},
		Backend:              types.BackendSandbox,
		MCPServers: []types.MCPServerBinding{
			{Name: "missing-sandbox-mcp", Transport: "stdio", Command: "not-allowlisted", Enabled: true, Required: true},
		},
	})
	if err == nil {
		t.Fatalf("required sandbox MCP unavailable should fail closed")
	}
	if h.workspace != "" {
		t.Fatalf("required MCP failure should not enter harness, workspace=%q", h.workspace)
	}
	if !res.Degraded || !strings.Contains(res.FallbackReason, "required MCP unavailable") ||
		!strings.Contains(res.FallbackReason, "missing-sandbox-mcp") {
		t.Fatalf("expected required MCP degraded provenance, got %#v", res)
	}
	if res.SessionID != "session-1" || res.CheckpointID != "ckpt-1" || res.WorkspaceSnapshotRef != "ws-1" {
		t.Fatalf("required MCP failure should preserve session/checkpoint/workspace refs, got %#v", res)
	}
	if got := strings.Join(runtime.events, " > "); got != "acquire > upload:/workspace > download:/workspace > release" {
		t.Fatalf("expected sandbox to download diagnostics without running harness, got:\n%s", got)
	}
	if res.Artifacts["result.txt"] == "" {
		t.Fatalf("expected downloaded artifact ref after required MCP failure, got %#v", res.Artifacts)
	}
}

func TestSandboxWorkerHarnessErrorDownloadsWorkspaceArtifacts(t *testing.T) {
	workspaceDir := t.TempDir()
	artifactDir := filepath.Join(workspaceDir, "artifacts")
	runtime := &lifecycleSandboxRuntime{}
	session := &lifecycleSandboxSession{runtime: runtime}
	runtime.session = session
	h := &failingLifecycleHarness{runtime: runtime}

	worker := NewSandboxWorker("sandbox-failure", llm.NewClient(llm.Config{}), SandboxConfig{})
	worker.runtime = runtime
	worker = worker.WithLaunch(LaunchContract{
		Backend:           types.BackendSandbox,
		RequireSandbox:    true,
		WorkspaceDir:      workspaceDir,
		ArtifactDir:       artifactDir,
		ArtifactNamespace: "sandbox_node",
	}, h, harness.Env{})

	res, err := worker.Execute(context.Background(), types.ExecutionSpec{
		TaskID:               "task-1",
		InputSessionID:       "session-1",
		InputCheckpointID:    "ckpt-1",
		WorkspaceSnapshotRef: "ws-1",
		Task:                 types.Task{ID: "task-1"},
		Agent:                types.AgentSpec{Role: "coder"},
		Backend:              types.BackendSandbox,
	})
	if err == nil {
		t.Fatal("expected harness error")
	}
	if h.workspace != "/workspace" {
		t.Fatalf("expected failing harness to run inside /workspace, got %q", h.workspace)
	}
	if got := strings.Join(runtime.events, " > "); got != "acquire > upload:/workspace > harness:/workspace > download:/workspace > release" {
		t.Fatalf("expected failed sandbox run to download workspace before release, got:\n%s", got)
	}
	if res.Degraded {
		t.Fatalf("real sandbox harness failure should not be marked as fallback degraded, got %#v", res)
	}
	if res.Error != "harness failed" {
		t.Fatalf("expected original harness error to be preserved, got %q", res.Error)
	}
	if res.SessionID != "session-1" || res.CheckpointID != "ckpt-1" || res.WorkspaceSnapshotRef != "ws-1" {
		t.Fatalf("harness failure should preserve session/checkpoint/workspace refs, got %#v", res)
	}
	path := res.Artifacts["result.txt"]
	if path == "" {
		t.Fatalf("expected downloaded artifact ref after failed sandbox harness, got %#v", res.Artifacts)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "from sandbox" {
		t.Fatalf("expected downloaded artifact content, data=%q err=%v", string(data), err)
	}
	resultRef := res.ArtifactRefs["result.txt"]
	if resultRef.Backend != "file" || resultRef.Namespace != "sandbox_node" || resultRef.SHA256 == "" || resultRef.SizeBytes != int64(len("from sandbox")) {
		t.Fatalf("expected structured downloaded artifact ref on failed run, got %#v", resultRef)
	}
}

func TestSandboxWorkerOptionalSandboxMarksFactoryFallbackDegraded(t *testing.T) {
	calls := 0
	workspace := ""
	workspaceDir := t.TempDir()
	worker := NewSandboxWorker("sandbox-optional", llm.NewClient(llm.Config{}), SandboxConfig{})
	worker.runtime = nil
	worker = worker.WithLaunch(LaunchContract{
		Backend:        types.BackendSandbox,
		RequireSandbox: false,
		WorkspaceDir:   workspaceDir,
	}, countingHarness{calls: &calls, workspace: &workspace}, harness.Env{})

	res, err := worker.Execute(context.Background(), types.ExecutionSpec{
		TaskID:  "task-1",
		Task:    types.Task{ID: "task-1"},
		Agent:   types.AgentSpec{Role: "researcher"},
		Backend: types.BackendSandbox,
	})
	if err != nil {
		t.Fatalf("optional sandbox fallback should complete: %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected harness to run once in optional fallback, got %d calls", calls)
	}
	if workspace != workspaceDir {
		t.Fatalf("optional fallback should use host workspace %q, got %q", workspaceDir, workspace)
	}
	if !res.Degraded || !strings.Contains(res.FallbackReason, "sandbox factory unavailable") {
		t.Fatalf("optional fallback should be explicit degraded, got %#v", res)
	}
}

func TestSandboxWorkerFallbackHarnessErrorPreservesDegradedProvenance(t *testing.T) {
	workspaceDir := t.TempDir()
	worker := NewSandboxWorker("sandbox-optional", llm.NewClient(llm.Config{}), SandboxConfig{})
	worker.runtime = nil
	worker = worker.WithLaunch(LaunchContract{
		Backend:        types.BackendSandbox,
		RequireSandbox: false,
		WorkspaceDir:   workspaceDir,
	}, failingHarness{}, harness.Env{})

	res, err := worker.Execute(context.Background(), types.ExecutionSpec{
		TaskID:               "task-1",
		InputSessionID:       "session-1",
		InputCheckpointID:    "ckpt-1",
		WorkspaceSnapshotRef: "ws-1",
		Task:                 types.Task{ID: "task-1"},
		Agent:                types.AgentSpec{Role: "coder"},
		Backend:              types.BackendSandbox,
	})
	if err == nil {
		t.Fatal("expected harness error")
	}
	if !res.Degraded || !strings.Contains(res.FallbackReason, "sandbox factory unavailable") {
		t.Fatalf("fallback error should preserve degraded provenance, got %#v", res)
	}
	if res.SessionID != "session-1" || res.CheckpointID != "ckpt-1" || res.WorkspaceSnapshotRef != "ws-1" {
		t.Fatalf("fallback error should preserve session/checkpoint/workspace refs, got %#v", res)
	}
}

func TestSandboxWorkerRunsFullSandboxLifecycleInOrder(t *testing.T) {
	workspaceDir := t.TempDir()
	artifactDir := filepath.Join(workspaceDir, "artifacts")
	runtime := &lifecycleSandboxRuntime{}
	session := &lifecycleSandboxSession{runtime: runtime}
	runtime.session = session
	h := &lifecycleHarness{runtime: runtime}

	worker := NewSandboxWorker("sandbox-lifecycle", llm.NewClient(llm.Config{}), SandboxConfig{})
	worker.runtime = runtime
	worker = worker.WithLaunch(LaunchContract{
		Backend:           types.BackendSandbox,
		RequireSandbox:    true,
		WorkspaceDir:      workspaceDir,
		ArtifactDir:       artifactDir,
		ArtifactNamespace: "sandbox_node",
		AllowedToolNames:  []string{"read_file", "write_file", "git_diff"},
		Capabilities:      CapabilitiesFor("coder"),
	}, h, harness.Env{})

	res, err := worker.Execute(context.Background(), types.ExecutionSpec{
		TaskID:  "task-1",
		Task:    types.Task{ID: "task-1"},
		Agent:   types.AgentSpec{Role: "coder"},
		Backend: types.BackendSandbox,
	})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if res.Degraded {
		t.Fatalf("real sandbox lifecycle should not be degraded: %#v", res)
	}
	if h.workspace != "/workspace" {
		t.Fatalf("expected harness workspace /workspace, got %q", h.workspace)
	}
	if strings.Join(h.allowedToolNames, ",") != "git_diff,read_file,write_file" {
		t.Fatalf("expected sandbox-aware tools to be mounted, got %v", h.allowedToolNames)
	}
	if got := strings.Join(runtime.events, " > "); got != "acquire > upload:/workspace > harness:/workspace > execute:bash > download:/workspace > release" {
		t.Fatalf("unexpected sandbox lifecycle order:\n%s", got)
	}
	if res.Artifacts["result.txt"] == "" {
		t.Fatalf("expected artifact ref after sandbox download, got %#v", res.Artifacts)
	}
	if data, err := os.ReadFile(res.Artifacts["result.txt"]); err != nil || string(data) != "from sandbox" {
		t.Fatalf("expected downloaded artifact content, data=%q err=%v", string(data), err)
	}
	resultRef := res.ArtifactRefs["result.txt"]
	if resultRef.Backend != "file" || resultRef.Namespace != "sandbox_node" || resultRef.SHA256 == "" || resultRef.SizeBytes != int64(len("from sandbox")) {
		t.Fatalf("expected structured downloaded artifact ref, got %#v", resultRef)
	}
}

func TestSandboxWorkerAppliesLaunchTimeoutToSandboxLifecycle(t *testing.T) {
	workspaceDir := t.TempDir()
	artifactDir := filepath.Join(workspaceDir, "artifacts")
	runtime := &lifecycleSandboxRuntime{recordDeadlines: true}
	session := &lifecycleSandboxSession{runtime: runtime}
	runtime.session = session
	h := &lifecycleHarness{runtime: runtime}

	worker := NewSandboxWorker("sandbox-timeout", llm.NewClient(llm.Config{}), SandboxConfig{})
	worker.runtime = runtime
	worker = worker.WithLaunch(LaunchContract{
		Backend:           types.BackendSandbox,
		RequireSandbox:    true,
		WorkspaceDir:      workspaceDir,
		ArtifactDir:       artifactDir,
		ArtifactNamespace: "sandbox_node",
		AllowedToolNames:  []string{"read_file"},
		Capabilities:      CapabilitiesFor("tester"),
		Timeout:           time.Minute,
	}, h, harness.Env{})

	if _, err := worker.Execute(context.Background(), types.ExecutionSpec{
		TaskID:  "task-1",
		Task:    types.Task{ID: "task-1"},
		Agent:   types.AgentSpec{Role: "tester"},
		Backend: types.BackendSandbox,
	}); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	wantLabels := []string{
		"acquire",
		"upload:/workspace",
		"harness:/workspace",
		"execute:bash",
		"download:/workspace",
	}
	got := strings.Join(runtime.deadlineLabels, ",")
	for _, want := range wantLabels {
		if !strings.Contains(got, want) {
			t.Fatalf("expected %s to receive launch timeout deadline, got %v", want, runtime.deadlineLabels)
		}
	}
}

func TestSandboxToolRelPathRejectsWorkspaceEscapes(t *testing.T) {
	invalid := []any{
		"../secret.txt",
		"/etc/passwd",
		`C:\Users\Win\secret.txt`,
		"a:b",
		"",
	}
	for _, value := range invalid {
		if got, err := sandboxToolRelPath(value); err == nil {
			t.Fatalf("expected %q to be rejected, got %q", value, got)
		}
	}

	got, err := sandboxToolRelPath(`nested\result.txt`)
	if err != nil {
		t.Fatalf("expected relative path to pass: %v", err)
	}
	if got != "nested/result.txt" {
		t.Fatalf("expected normalized path, got %q", got)
	}
}

func TestSandboxAllowedToolsFiltersByCapabilities(t *testing.T) {
	tools := sandboxAllowedTools(
		[]string{"read_file", "write_file", "git_diff"},
		CapabilitiesFor("reviewer"),
		&SandboxHandle{ID: "fake"},
		"/workspace",
	)

	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name())
	}
	if strings.Join(names, ",") != "git_diff,read_file" {
		t.Fatalf("expected reviewer sandbox tools to be git_diff/read_file, got %v", names)
	}
}

func TestSandboxCommandRunnerPreservesCommandExitCode(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{name: "control plane exit", err: errors.New("exit 2: FAIL ./pkg"), want: 2},
		{name: "envd exit status", err: errors.New("exit 3: exit status 3"), want: 3},
		{name: "bridge error", err: errors.New("exec in sandbox: dial tcp refused"), want: -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runtime := &lifecycleSandboxRuntime{}
			session := &lifecycleSandboxSession{runtime: runtime, executeErr: tt.err}
			result, err := sandboxCommandRunner{handle: session}.Run(context.Background(), "go test ./...", "/workspace")
			if err != nil {
				t.Fatalf("sandbox command runner should report command failures through CommandResult, got error %v", err)
			}
			if result.ExitCode != tt.want {
				t.Fatalf("expected exit code %d, got %#v", tt.want, result)
			}
			if result.Stdout != "partial stdout" || !strings.Contains(result.Stderr, tt.err.Error()) {
				t.Fatalf("expected stdout/stderr to preserve sandbox output, got %#v", result)
			}
		})
	}
}

func TestSandboxCommandWorkDirStaysInsideWorkspace(t *testing.T) {
	tests := []struct {
		name    string
		workDir string
		want    string
	}{
		{name: "empty defaults to workspace", workDir: "", want: "/workspace"},
		{name: "workspace root", workDir: "/workspace", want: "/workspace"},
		{name: "workspace child", workDir: "/workspace/subdir", want: "/workspace/subdir"},
		{name: "dot defaults to workspace", workDir: ".", want: "/workspace"},
		{name: "relative child", workDir: "artifacts/reports", want: "/workspace/artifacts/reports"},
		{name: "windows separators", workDir: `artifacts\reports`, want: "/workspace/artifacts/reports"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := sandboxCommandWorkDir(tt.workDir)
			if err != nil {
				t.Fatalf("expected workDir %q to pass: %v", tt.workDir, err)
			}
			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestSandboxCommandWorkDirRejectsWorkspaceEscapes(t *testing.T) {
	invalid := []string{
		"/tmp",
		"/workspace2",
		"/workspace/../tmp",
		"../workspace",
		`C:\Users\Win\repo`,
		"repo:alt",
	}
	for _, workDir := range invalid {
		if got, err := sandboxCommandWorkDir(workDir); err == nil {
			t.Fatalf("expected workDir %q to be rejected, got %q", workDir, got)
		}
	}
}

func TestSandboxCommandRunnerRejectsEscapingWorkDirWithoutExecute(t *testing.T) {
	runtime := &lifecycleSandboxRuntime{}
	session := &lifecycleSandboxSession{runtime: runtime}
	result, err := sandboxCommandRunner{handle: session}.Run(context.Background(), "echo should-not-run", "/tmp")
	if err != nil {
		t.Fatalf("sandbox command runner should report workDir policy failures through CommandResult, got error %v", err)
	}
	if result.ExitCode != -1 || !strings.Contains(result.Stderr, "escapes sandbox workspace") {
		t.Fatalf("expected workspace escape command result, got %#v", result)
	}
	if len(runtime.events) != 0 || len(session.executeArgs) != 0 {
		t.Fatalf("escaping workDir should not execute in sandbox, events=%v args=%v", runtime.events, session.executeArgs)
	}
}

func TestSandboxCommandRunnerUsesSanitizedWorkspaceWorkDir(t *testing.T) {
	runtime := &lifecycleSandboxRuntime{}
	session := &lifecycleSandboxSession{runtime: runtime}
	result, err := sandboxCommandRunner{handle: session}.Run(context.Background(), "pwd", "artifacts/reports")
	if err != nil {
		t.Fatalf("sandbox command runner returned error: %v", err)
	}
	if result.ExitCode != 0 {
		t.Fatalf("expected command success, got %#v", result)
	}
	if len(session.executeArgs) != 1 || len(session.executeArgs[0]) != 2 {
		t.Fatalf("expected one bash -lc execution, got %#v", session.executeArgs)
	}
	if got := session.executeArgs[0][1]; !strings.HasPrefix(got, "cd '/workspace/artifacts/reports' && pwd") {
		t.Fatalf("expected sanitized workspace cd, got %q", got)
	}
}
