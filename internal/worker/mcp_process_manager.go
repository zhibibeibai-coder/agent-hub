package worker

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/tools"
	"github.com/zhibibeibai-coder/agent-hub/internal/vault"
)

// MCPProcessLauncher is the worker-layer seam for starting stdio MCP servers.
// Host execution and future sandbox execution both plug in here; coordinator
// roles only declare MCP refs and never own process lifecycle.
type MCPProcessLauncher interface {
	StartMCPProcess(ctx context.Context, spec MCPSessionSpec, server MCPServerLaunchSpec) (MCPProcess, error)
}

type MCPProcess interface {
	Stdin() io.Writer
	Stdout() io.Reader
	Stop(ctx context.Context) error
}

type MCPServerLaunchSpec struct {
	Name      string
	Transport string
	Command   string
	Args      []string
	Env       map[string]string
}

type LocalProcessMCPManagerConfig struct {
	Enabled         bool
	AllowedCommands []string
	StopTimeout     time.Duration
	Vault           vault.Backend
}

// LocalProcessMCPManager starts allowlisted stdio MCP server processes per node
// and exposes their listed tools through the worker-layer tool boundary.
type LocalProcessMCPManager struct {
	enabled         bool
	allowedCommands map[string]bool
	stopTimeout     time.Duration
	launcher        MCPProcessLauncher
	vault           vault.Backend
}

func NewLocalProcessMCPManager(cfg LocalProcessMCPManagerConfig) *LocalProcessMCPManager {
	allowed := make(map[string]bool, len(cfg.AllowedCommands))
	for _, command := range cfg.AllowedCommands {
		command = strings.TrimSpace(command)
		if command != "" {
			allowed[command] = true
		}
	}
	stopTimeout := cfg.StopTimeout
	if stopTimeout <= 0 {
		stopTimeout = 2 * time.Second
	}
	return &LocalProcessMCPManager{
		enabled:         cfg.Enabled,
		allowedCommands: allowed,
		stopTimeout:     stopTimeout,
		launcher:        hostMCPProcessLauncher{},
		vault:           cfg.Vault,
	}
}

func (m *LocalProcessMCPManager) Acquire(ctx context.Context, spec MCPSessionSpec) (MCPRuntimeSession, error) {
	if m == nil {
		return acquireProcessMCPRuntime(ctx, spec, processMCPRuntimeConfig{
			enabled:        false,
			disabledReason: "local MCP process manager disabled",
		})
	}
	return acquireProcessMCPRuntime(ctx, spec, processMCPRuntimeConfig{
		enabled:            m.enabled,
		disabledReason:     "local MCP process manager disabled",
		managerLabel:       "local process manager",
		allowedCommands:    m.allowedCommands,
		stopTimeout:        m.stopTimeout,
		launcher:           m.launcher,
		vault:              m.vault,
		launcherNilMessage: "local MCP process launcher unavailable",
	})
}

type SandboxProcessMCPManagerConfig struct {
	Enabled         bool
	AllowedCommands []string
	StopTimeout     time.Duration
	Launcher        MCPProcessLauncher
	Vault           vault.Backend
}

// SandboxProcessMCPManager materializes stdio MCP refs through a sandbox-capable
// launcher. It is intentionally worker-layer only: the coordinator still only
// declares refs, while the hand layer decides how processes are started.
type SandboxProcessMCPManager struct {
	enabled         bool
	allowedCommands map[string]bool
	stopTimeout     time.Duration
	launcher        MCPProcessLauncher
	vault           vault.Backend
}

func NewSandboxProcessMCPManager(cfg SandboxProcessMCPManagerConfig) *SandboxProcessMCPManager {
	allowed := make(map[string]bool, len(cfg.AllowedCommands))
	for _, command := range cfg.AllowedCommands {
		command = strings.TrimSpace(command)
		if command != "" {
			allowed[command] = true
		}
	}
	stopTimeout := cfg.StopTimeout
	if stopTimeout <= 0 {
		stopTimeout = 2 * time.Second
	}
	return &SandboxProcessMCPManager{
		enabled:         cfg.Enabled,
		allowedCommands: allowed,
		stopTimeout:     stopTimeout,
		launcher:        cfg.Launcher,
		vault:           cfg.Vault,
	}
}

func (m *SandboxProcessMCPManager) Acquire(ctx context.Context, spec MCPSessionSpec) (MCPRuntimeSession, error) {
	if m == nil {
		return acquireProcessMCPRuntime(ctx, spec, processMCPRuntimeConfig{
			enabled:        false,
			disabledReason: "sandbox MCP process manager disabled",
		})
	}
	return acquireProcessMCPRuntime(ctx, spec, processMCPRuntimeConfig{
		enabled:            m.enabled,
		disabledReason:     "sandbox MCP process manager disabled",
		managerLabel:       "sandbox process manager",
		allowedCommands:    m.allowedCommands,
		stopTimeout:        m.stopTimeout,
		launcher:           m.launcher,
		vault:              m.vault,
		launcherNilMessage: "sandbox MCP process launcher unavailable",
	})
}

func (m *SandboxProcessMCPManager) WithLauncher(launcher MCPProcessLauncher) *SandboxProcessMCPManager {
	if m == nil {
		return NewSandboxProcessMCPManager(SandboxProcessMCPManagerConfig{Enabled: true, Launcher: launcher})
	}
	clone := *m
	clone.launcher = launcher
	return &clone
}

type processMCPRuntimeConfig struct {
	enabled            bool
	disabledReason     string
	managerLabel       string
	allowedCommands    map[string]bool
	stopTimeout        time.Duration
	launcher           MCPProcessLauncher
	vault              vault.Backend
	launcherNilMessage string
}

func acquireProcessMCPRuntime(ctx context.Context, spec MCPSessionSpec, cfg processMCPRuntimeConfig) (MCPRuntimeSession, error) {
	servers := enabledMCPServers(spec.Servers)
	if len(servers) == 0 {
		return staticMCPSession{}, nil
	}
	if !cfg.enabled {
		return staticMCPSession{contexts: unavailableMCPContexts(spec.Servers, cfg.disabledReason)}, nil
	}
	if cfg.launcher == nil {
		return staticMCPSession{contexts: unavailableMCPContexts(spec.Servers, cfg.launcherNilMessage)}, nil
	}

	session := &processMCPSession{stopTimeout: cfg.stopTimeout}
	for _, server := range servers {
		ctxEntry, process, runtimeTools := startProcessMCPServer(ctx, spec, cfg, MCPServerLaunchSpec{
			Name:      serverName(server.Name),
			Transport: server.Transport,
			Command:   server.Command,
			Args:      append([]string(nil), server.Args...),
			Env:       cloneStringMap(server.Env),
		})
		session.contexts = append(session.contexts, ctxEntry)
		if process != nil {
			session.processes = append(session.processes, process)
		}
		session.tools = append(session.tools, runtimeTools...)
	}
	return session, nil
}

func startProcessMCPServer(ctx context.Context, spec MCPSessionSpec, cfg processMCPRuntimeConfig, server MCPServerLaunchSpec) (harness.MCPContext, MCPProcess, []tools.Tool) {
	mcpCtx := harness.MCPContext{
		Name:      server.Name,
		Transport: server.Transport,
		Available: false,
	}
	if !strings.EqualFold(strings.TrimSpace(server.Transport), "stdio") {
		mcpCtx.Error = fmt.Sprintf("only stdio MCP transport is supported by %s", cfg.managerLabel)
		return mcpCtx, nil, nil
	}
	command := strings.TrimSpace(server.Command)
	if command == "" {
		mcpCtx.Error = "MCP command is required"
		return mcpCtx, nil, nil
	}
	if !cfg.allowedCommands[command] {
		mcpCtx.Error = fmt.Sprintf("MCP command %q is not allowlisted", command)
		return mcpCtx, nil, nil
	}

	server.Command = command
	env, err := resolveMCPVaultEnvRefs(ctx, cfg.vault, spec, server.Env)
	if err != nil {
		mcpCtx.Error = "MCP vault env resolve failed: " + err.Error()
		return mcpCtx, nil, nil
	}
	server.Env = env
	process, err := cfg.launcher.StartMCPProcess(ctx, spec, server)
	if err != nil {
		mcpCtx.Error = "MCP process start failed: " + err.Error()
		return mcpCtx, nil, nil
	}

	startupCtx, cancel := context.WithTimeout(ctx, cfg.stopTimeout)
	defer cancel()
	client := newStdioMCPClient(process.Stdin(), process.Stdout())
	if err := client.initialize(startupCtx); err != nil {
		_ = process.Stop(ctx)
		mcpCtx.Error = "MCP initialize failed: " + err.Error()
		return mcpCtx, nil, nil
	}
	defs, err := client.listTools(startupCtx)
	if err != nil {
		_ = process.Stop(ctx)
		mcpCtx.Error = "MCP tools/list failed: " + err.Error()
		return mcpCtx, nil, nil
	}
	runtimeTools, toolNames, err := buildMCPRuntimeTools(server.Name, defs, client)
	if err != nil {
		_ = process.Stop(ctx)
		mcpCtx.Error = err.Error()
		return mcpCtx, nil, nil
	}
	mcpCtx.Available = true
	mcpCtx.Tools = toolNames
	return mcpCtx, process, runtimeTools
}

type processMCPSession struct {
	contexts    []harness.MCPContext
	tools       []tools.Tool
	processes   []MCPProcess
	stopTimeout time.Duration
}

func (s *processMCPSession) Contexts() []harness.MCPContext {
	return cloneMCPContexts(s.contexts)
}

func (s *processMCPSession) Tools() []tools.Tool {
	return cloneTools(s.tools)
}

func (s *processMCPSession) Close(ctx context.Context) error {
	var firstErr error
	for _, process := range s.processes {
		if process == nil {
			continue
		}
		waitCh := make(chan error, 1)
		go func(process MCPProcess) {
			waitCh <- process.Stop(ctx)
		}(process)

		select {
		case err := <-waitCh:
			if err != nil && firstErr == nil {
				firstErr = err
			}
		case <-time.After(s.stopTimeout):
			if firstErr == nil {
				firstErr = fmt.Errorf("timed out stopping MCP process")
			}
		case <-ctx.Done():
			if firstErr == nil {
				firstErr = ctx.Err()
			}
		}
	}
	return firstErr
}

type hostMCPProcessLauncher struct{}

func (hostMCPProcessLauncher) StartMCPProcess(ctx context.Context, spec MCPSessionSpec, server MCPServerLaunchSpec) (MCPProcess, error) {
	cmd := exec.CommandContext(ctx, server.Command, append([]string(nil), server.Args...)...)
	if spec.WorkspaceDir != "" {
		cmd.Dir = spec.WorkspaceDir
	}
	cmd.Env = mergeProcessEnv(server.Env)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("stdin pipe failed: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("stdout pipe failed: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &hostMCPProcess{cmd: cmd, stdin: stdin, stdout: stdout}, nil
}

type hostMCPProcess struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout io.ReadCloser
}

func (p *hostMCPProcess) Stdin() io.Writer {
	return p.stdin
}

func (p *hostMCPProcess) Stdout() io.Reader {
	return p.stdout
}

func (p *hostMCPProcess) Stop(ctx context.Context) error {
	return stopMCPProcess(p.cmd)
}

type sandboxStdioProcessStarter interface {
	StartStdioMCPProcess(ctx context.Context, spec MCPSessionSpec, server MCPServerLaunchSpec, workspace string) (MCPProcess, error)
}

type sandboxSessionMCPProcessLauncher struct {
	handle    sandboxSession
	workspace string
}

func (l sandboxSessionMCPProcessLauncher) StartMCPProcess(ctx context.Context, spec MCPSessionSpec, server MCPServerLaunchSpec) (MCPProcess, error) {
	starter, ok := l.handle.(sandboxStdioProcessStarter)
	if !ok {
		return nil, fmt.Errorf("sandbox session does not support stdio MCP process launch")
	}
	return starter.StartStdioMCPProcess(ctx, spec, server, l.workspace)
}

func stopMCPProcess(cmd *exec.Cmd) error {
	if cmd == nil || cmd.Process == nil {
		return nil
	}
	killErr := cmd.Process.Kill()
	_ = cmd.Wait()
	if killErr != nil && !isExpectedProcessStop(killErr) {
		return killErr
	}
	return nil
}

func isExpectedProcessStop(err error) bool {
	if err == nil {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "signal: killed") ||
		strings.Contains(msg, "process already finished") ||
		strings.Contains(msg, "process has already exited") ||
		strings.Contains(msg, "no process found")
}

func mergeProcessEnv(extra map[string]string) []string {
	env := os.Environ()
	for key, value := range extra {
		if strings.TrimSpace(key) == "" {
			continue
		}
		env = append(env, key+"="+value)
	}
	return env
}

func cloneStringMap(src map[string]string) map[string]string {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]string, len(src))
	for key, value := range src {
		dst[key] = value
	}
	return dst
}

func serverName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "unknown"
	}
	return name
}
