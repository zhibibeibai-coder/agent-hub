package worker

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/tools"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

// SandboxWorker runs tasks with per-task CubeSandbox isolation.
//
// Sandbox execution uploads a private node workspace to /workspace, runs the
// bound harness/tools there when a sandbox is available, downloads the workspace
// afterward, and marks any host fallback as degraded provenance.
type SandboxWorker struct {
	name    string
	client  *llm.Client
	runtime sandboxRuntime
	launch  LaunchContract
	harness harness.Harness
	env     harness.Env
}

type sandboxSession interface {
	Execute(ctx context.Context, cmd string, args []string) (string, error)
	UploadWorkspace(ctx context.Context, localDir, remoteDir string) error
	DownloadWorkspace(ctx context.Context, remoteDir, localDir string) error
}

type sandboxRuntime interface {
	Acquire(ctx context.Context) (sandboxSession, error)
	Release(handle sandboxSession)
	HealthCheck(ctx context.Context) error
	Stats() map[string]any
}

type cubeSandboxRuntime struct {
	factory *SandboxFactory
}

func (r cubeSandboxRuntime) Acquire(ctx context.Context) (sandboxSession, error) {
	return r.factory.Acquire(ctx)
}

func (r cubeSandboxRuntime) Release(handle sandboxSession) {
	if h, ok := handle.(*SandboxHandle); ok {
		r.factory.Release(h)
	}
}

func (r cubeSandboxRuntime) HealthCheck(ctx context.Context) error {
	return r.factory.HealthCheck(ctx)
}

func (r cubeSandboxRuntime) Stats() map[string]any {
	return r.factory.Stats()
}

// NewSandboxWorker creates a sandbox-backed worker.
func NewSandboxWorker(name string, llmClient *llm.Client, cfg SandboxConfig) *SandboxWorker {
	factory := NewSandboxFactory(SandboxFactoryConfig{
		APIURL: cfg.APIURL, APIKey: cfg.APIKey, TemplateID: cfg.TemplateID,
	})
	return &SandboxWorker{
		name:    name,
		client:  llmClient,
		runtime: cubeSandboxRuntime{factory: factory},
	}
}

func (w *SandboxWorker) Name() string { return w.name }

func (w *SandboxWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == types.BackendSandbox
}

// WithLaunch returns a per-dispatch clone so each node gets an explicit runtime contract.
func (w *SandboxWorker) WithLaunch(launch LaunchContract, h harness.Harness, env harness.Env) *SandboxWorker {
	clone := *w
	clone.launch = launch
	clone.harness = h
	clone.env = env
	return &clone
}

func (w *SandboxWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	start := time.Now()
	launch := w.launch
	if launch.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, launch.Timeout)
		defer cancel()
	}
	degraded := false
	var fallbackReasons []string

	if w.harness == nil {
		err := fmt.Errorf("sandbox worker harness unavailable")
		reasons := []string{err.Error(), "no-harness sandbox execution disabled"}
		if launch.RequireSandbox {
			err = fmt.Errorf("required sandbox harness unavailable")
			reasons[0] = err.Error()
		}
		return sandboxFailureResult(spec, launch, start, err, reasons), err
	}

	var handle sandboxSession
	sandboxReady := false
	downloadWorkspace := func(res types.Result) (types.Result, error) {
		if handle == nil || !sandboxReady {
			return res, nil
		}
		if err := handle.DownloadWorkspace(ctx, "/workspace", launch.WorkspaceDir); err != nil {
			log.Printf("[sandbox-worker] %s: workspace download unavailable: %v", w.name, err)
			res.Degraded = true
			res.FallbackReason = appendReason(res.FallbackReason, "workspace download unavailable")
			if launch.RequireSandbox {
				res.Error = appendReason(res.Error, err.Error())
				return res, fmt.Errorf("required sandbox workspace download failed: %w", err)
			}
		} else {
			res = attachDiscoveredArtifacts(res, launch)
		}
		return res, nil
	}

	if w.runtime != nil {
		acquired, acqErr := w.runtime.Acquire(ctx)
		if acqErr != nil {
			log.Printf("[sandbox-worker] %s: sandbox acquire failed: %v - continuing with host-orchestrated path", w.name, acqErr)
			degraded = true
			fallbackReasons = append(fallbackReasons, "sandbox acquire failed")
			if launch.RequireSandbox {
				fallbackReasons = append(fallbackReasons, "required sandbox unavailable")
				err := fmt.Errorf("required sandbox unavailable: %w", acqErr)
				return sandboxFailureResult(spec, launch, start, err, fallbackReasons), err
			}
		} else {
			handle = acquired
			defer w.runtime.Release(handle)
			if err := handle.UploadWorkspace(ctx, launch.WorkspaceDir, "/workspace"); err != nil {
				log.Printf("[sandbox-worker] %s: workspace upload unavailable: %v", w.name, err)
				degraded = true
				fallbackReasons = append(fallbackReasons, "workspace upload unavailable")
				if launch.RequireSandbox {
					err = fmt.Errorf("required sandbox workspace upload failed: %w", err)
					fallbackReasons = append(fallbackReasons, "required sandbox workspace upload failed")
					return sandboxFailureResult(spec, launch, start, err, fallbackReasons), err
				}
			} else {
				sandboxReady = true
			}
		}
	} else {
		degraded = true
		if launch.RequireSandbox {
			err := fmt.Errorf("required sandbox factory unavailable")
			fallbackReasons = append(fallbackReasons, err.Error())
			return sandboxFailureResult(spec, launch, start, err, fallbackReasons), err
		}
		fallbackReasons = append(fallbackReasons, "sandbox factory unavailable")
	}

	mcpSession, mcpContexts, mcpTools, mcpErr := acquireSandboxMCPRuntime(ctx, spec, launch, handle, sandboxReady)
	if mcpSession != nil {
		defer func() {
			if closeErr := mcpSession.Close(ctx); closeErr != nil {
				log.Printf("[sandbox-worker] %s: MCP release failed for task %s: %v", w.name, spec.TaskID, closeErr)
			}
		}()
	}
	if mcpErr != nil {
		log.Printf("[sandbox-worker] %s: MCP acquire failed for task %s: %v", w.name, spec.TaskID, mcpErr)
	}
	if requiredErr := requiredMCPRuntimeError(launch.MCPServers, mcpContexts, mcpErr); requiredErr != nil {
		res := requiredMCPFailureResult(spec, launch, start, requiredErr)
		downloaded, downloadErr := downloadWorkspace(res)
		if downloadErr != nil {
			return downloaded, errors.Join(requiredErr, downloadErr)
		}
		return downloaded, requiredErr
	}

	env := w.env
	env.MCPContexts = append(cloneMCPContexts(env.MCPContexts), mcpContexts...)
	if sandboxReady {
		// Real sandbox execution: all file/command work happens inside /workspace.
		env.Workspace = "/workspace"
		env.CommandRunner = sandboxCommandRunner{handle: handle}
		env.AllowedTools = sandboxAllowedTools(launch.AllowedToolNames, launch.Capabilities, handle, env.Workspace)
		env.AllowedTools = append(env.AllowedTools, cloneTools(mcpTools)...)
	} else if env.Workspace == "" {
		// Degraded fallback is explicit host execution, not fake /workspace execution.
		env.Workspace = launch.WorkspaceDir
		env.AllowedTools = append(cloneTools(env.AllowedTools), cloneTools(mcpTools)...)
	} else {
		env.AllowedTools = append(cloneTools(env.AllowedTools), cloneTools(mcpTools)...)
	}
	output, err := w.harness.Run(ctx, harness.Input{
		Task:         taskForExecution(spec),
		SystemPrompt: spec.Agent.SystemPrompt,
	}, env)
	if err != nil {
		res := attachDiscoveredArtifacts(types.Result{
			TaskID:               spec.TaskID,
			Error:                err.Error(),
			Duration:             time.Since(start),
			SessionID:            spec.InputSessionID,
			CheckpointID:         spec.InputCheckpointID,
			WorkspaceSnapshotRef: spec.WorkspaceSnapshotRef,
			Backend:              types.BackendSandbox,
			Degraded:             degraded,
			FallbackReason:       strings.Join(fallbackReasons, "; "),
		}, launch)
		downloaded, downloadErr := downloadWorkspace(res)
		if downloadErr != nil {
			return downloaded, errors.Join(err, downloadErr)
		}
		return downloaded, err
	}
	res := types.Result{
		TaskID:               spec.TaskID,
		Output:               output.Content,
		Duration:             time.Since(start),
		Model:                output.Model,
		Tokens:               output.TokensUsed,
		SessionID:            spec.InputSessionID,
		CheckpointID:         spec.InputCheckpointID,
		WorkspaceSnapshotRef: spec.WorkspaceSnapshotRef,
		Backend:              types.BackendSandbox,
		Degraded:             degraded,
		FallbackReason:       strings.Join(fallbackReasons, "; "),
	}
	return downloadWorkspace(attachDiscoveredArtifacts(res, launch))
}

func acquireSandboxMCPRuntime(ctx context.Context, spec types.ExecutionSpec, launch LaunchContract, handle sandboxSession, sandboxReady bool) (MCPRuntimeSession, []harness.MCPContext, []tools.Tool, error) {
	if len(enabledMCPServers(launch.MCPServers)) == 0 {
		return nil, nil, nil, nil
	}
	manager := launch.MCPManager
	workspace := launch.WorkspaceDir
	if sandboxReady {
		workspace = "/workspace"
		if sandboxManager, ok := manager.(*SandboxProcessMCPManager); ok {
			manager = sandboxManager.WithLauncher(sandboxSessionMCPProcessLauncher{
				handle:    handle,
				workspace: workspace,
			})
		}
	}
	return acquireMCPRuntimeForSpec(ctx, manager, spec, workspace, launch.MCPServers)
}

func sandboxFailureResult(spec types.ExecutionSpec, launch LaunchContract, start time.Time, err error, fallbackReasons []string) types.Result {
	reason := strings.Join(fallbackReasons, "; ")
	if strings.TrimSpace(reason) == "" && err != nil {
		reason = err.Error()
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
		Backend:              types.BackendSandbox,
		Degraded:             true,
		FallbackReason:       reason,
	}, launch)
}

func appendReason(existing, reason string) string {
	existing = strings.TrimSpace(existing)
	reason = strings.TrimSpace(reason)
	if existing == "" {
		return reason
	}
	if reason == "" || strings.Contains(existing, reason) {
		return existing
	}
	return existing + "; " + reason
}

// HealthCheck verifies CubeSandbox connectivity.
func (w *SandboxWorker) HealthCheck(ctx context.Context) error {
	if w.runtime == nil {
		return fmt.Errorf("sandbox runtime unavailable")
	}
	return w.runtime.HealthCheck(ctx)
}

// FactoryStats returns sandbox lifecycle metrics.
func (w *SandboxWorker) FactoryStats() map[string]any {
	if w.runtime == nil {
		return map[string]any{}
	}
	return w.runtime.Stats()
}

type sandboxCommandRunner struct {
	handle sandboxSession
}

func (r sandboxCommandRunner) Run(ctx context.Context, command string, workDir string) (harness.CommandResult, error) {
	if r.handle == nil {
		return harness.CommandResult{ExitCode: -1, Stderr: "sandbox handle unavailable"}, nil
	}
	safeWorkDir, err := sandboxCommandWorkDir(workDir)
	if err != nil {
		return harness.CommandResult{ExitCode: -1, Stderr: err.Error()}, nil
	}
	script := fmt.Sprintf("cd %s && %s", shellQuote(safeWorkDir), command)
	stdout, err := r.handle.Execute(ctx, "bash", []string{"-lc", script})
	if err != nil {
		return harness.CommandResult{
			ExitCode: sandboxExitCodeFromError(err),
			Stdout:   stdout,
			Stderr:   err.Error(),
		}, nil
	}
	return harness.CommandResult{ExitCode: 0, Stdout: stdout}, nil
}

func sandboxCommandWorkDir(workDir string) (string, error) {
	value := strings.TrimSpace(strings.ReplaceAll(workDir, "\\", "/"))
	if value == "" {
		return "/workspace", nil
	}
	if strings.Contains(value, "\x00") || strings.Contains(value, ":") {
		return "", fmt.Errorf("workDir %q escapes sandbox workspace", workDir)
	}
	if strings.HasPrefix(value, "/") {
		clean := path.Clean(value)
		if clean == "/workspace" || strings.HasPrefix(clean, "/workspace/") {
			return clean, nil
		}
		return "", fmt.Errorf("workDir %q escapes sandbox workspace", workDir)
	}
	clean := path.Clean(value)
	if clean == "." {
		return "/workspace", nil
	}
	rel, err := sandboxToolRelPath(clean)
	if err != nil {
		return "", fmt.Errorf("workDir %q escapes sandbox workspace", workDir)
	}
	return path.Join("/workspace", rel), nil
}

func sandboxExitCodeFromError(err error) int {
	if err == nil {
		return 0
	}
	text := err.Error()
	for _, marker := range []string{"exit status ", "exit "} {
		remaining := text
		for {
			idx := strings.Index(remaining, marker)
			if idx < 0 {
				break
			}
			start := idx + len(marker)
			end := start
			for end < len(remaining) && remaining[end] >= '0' && remaining[end] <= '9' {
				end++
			}
			if end > start {
				code, parseErr := strconv.Atoi(remaining[start:end])
				if parseErr == nil && code > 0 {
					return code
				}
			}
			remaining = remaining[start:]
		}
	}
	return -1
}

func shellQuote(v string) string {
	v = strings.ReplaceAll(v, "'", "'\"'\"'")
	return "'" + v + "'"
}

func sandboxAllowedTools(toolNames []string, caps harness.Capabilities, handle sandboxSession, workspace string) []tools.Tool {
	if handle == nil || workspace == "" {
		return nil
	}
	reg := tools.NewRegistry()
	reg.Register(sandboxReadFileTool{handle: handle, workspace: workspace})
	reg.Register(sandboxWriteFileTool{handle: handle, workspace: workspace})
	reg.Register(sandboxGitDiffTool{handle: handle, workspace: workspace})

	var permitted []string
	for _, name := range toolNames {
		if toolAllowedByCapabilities(name, caps) {
			permitted = append(permitted, name)
		}
	}
	return reg.Resolve(permitted)
}

type sandboxReadFileTool struct {
	handle    sandboxSession
	workspace string
}

func (t sandboxReadFileTool) Name() string { return "read_file" }

func (t sandboxReadFileTool) Schema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path":       map[string]any{"type": "string", "description": "Relative file path within the sandbox workspace"},
			"start_line": map[string]any{"type": "integer", "description": "Optional first line to read, 1-indexed"},
			"end_line":   map[string]any{"type": "integer", "description": "Optional last line to read, inclusive"},
		},
		"required": []string{"path"},
	}
}

func (t sandboxReadFileTool) Call(ctx context.Context, args map[string]any) (string, error) {
	rel, err := sandboxToolRelPath(args["path"])
	if err != nil {
		return "", fmt.Errorf("read_file: %w", err)
	}
	startLine := sandboxIntArg(args, "start_line", 1)
	endLine := sandboxIntArg(args, "end_line", 0)
	code := `import sys
p=sys.argv[1]
start=int(sys.argv[2])
end=int(sys.argv[3])
with open(p, "r", encoding="utf-8", errors="replace") as f:
    lines=f.read().splitlines()
if not lines:
    out=""
else:
    if start < 1:
        start = 1
    if end <= 0 or end > len(lines):
        end = len(lines)
    if start > end:
        out=""
    else:
        out="\n".join(lines[start-1:end])
if len(out) > 8000:
    out = out[:8000] + "\n... (truncated)"
print(out, end="")`
	return t.handle.Execute(ctx, "python3", []string{"-c", code, path.Join(t.workspace, rel), strconv.Itoa(startLine), strconv.Itoa(endLine)})
}

type sandboxWriteFileTool struct {
	handle    sandboxSession
	workspace string
}

func (t sandboxWriteFileTool) Name() string { return "write_file" }

func (t sandboxWriteFileTool) Schema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path":    map[string]any{"type": "string", "description": "Relative file path within the sandbox workspace"},
			"content": map[string]any{"type": "string", "description": "Full file content to write"},
		},
		"required": []string{"path", "content"},
	}
}

func (t sandboxWriteFileTool) Call(ctx context.Context, args map[string]any) (string, error) {
	rel, err := sandboxToolRelPath(args["path"])
	if err != nil {
		return "", fmt.Errorf("write_file: %w", err)
	}
	content, _ := args["content"].(string)
	payload := base64.StdEncoding.EncodeToString([]byte(content))
	code := `import base64, os, sys
p=sys.argv[1]
payload=sys.argv[2]
rel=sys.argv[3]
os.makedirs(os.path.dirname(p), exist_ok=True)
data=base64.b64decode(payload.encode("ascii"))
with open(p, "wb") as f:
    f.write(data)
print(f"ok: wrote {len(data)} bytes to {rel}")`
	return t.handle.Execute(ctx, "python3", []string{"-c", code, path.Join(t.workspace, rel), payload, rel})
}

type sandboxGitDiffTool struct {
	handle    sandboxSession
	workspace string
}

func (t sandboxGitDiffTool) Name() string { return "git_diff" }

func (t sandboxGitDiffTool) Schema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path":   map[string]any{"type": "string", "description": "Optional relative file or directory path"},
			"staged": map[string]any{"type": "boolean", "description": "Optional: show staged changes"},
		},
	}
}

func (t sandboxGitDiffTool) Call(ctx context.Context, args map[string]any) (string, error) {
	cmdArgs := []string{"-C", t.workspace, "diff", "--no-color"}
	if staged, _ := args["staged"].(bool); staged {
		cmdArgs = append(cmdArgs, "--staged")
	}
	if rawPath, _ := args["path"].(string); strings.TrimSpace(rawPath) != "" {
		rel, err := sandboxToolRelPath(rawPath)
		if err != nil {
			return "", fmt.Errorf("git_diff: %w", err)
		}
		cmdArgs = append(cmdArgs, "--", rel)
	}
	out, err := t.handle.Execute(ctx, "git", cmdArgs)
	if err != nil {
		if strings.Contains(err.Error(), "exit 1") {
			return "(no changes)", nil
		}
		return "", fmt.Errorf("git_diff: %w", err)
	}
	if strings.TrimSpace(out) == "" {
		return "(no changes)", nil
	}
	if len(out) > 12000 {
		out = out[:12000] + "\n... (diff truncated)"
	}
	return out, nil
}

func sandboxToolRelPath(raw any) (string, error) {
	value, _ := raw.(string)
	value = strings.TrimSpace(strings.ReplaceAll(value, "\\", "/"))
	if value == "" {
		return "", fmt.Errorf("path is required")
	}
	if strings.HasPrefix(value, "/") || filepath.IsAbs(value) || strings.Contains(value, "\x00") || strings.Contains(value, ":") {
		return "", fmt.Errorf("path %q escapes sandbox workspace", value)
	}
	clean := path.Clean(value)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("path %q escapes sandbox workspace", value)
	}
	return clean, nil
}

func sandboxIntArg(args map[string]any, key string, defaultVal int) int {
	v, ok := args[key]
	if !ok {
		return defaultVal
	}
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	}
	return defaultVal
}

var _ orchestrator.Worker = (*SandboxWorker)(nil)
