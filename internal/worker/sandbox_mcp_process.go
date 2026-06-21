package worker

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
)

var sandboxMCPProcessSeq atomic.Int64

type sandboxCommandExecutor interface {
	Execute(ctx context.Context, cmd string, args []string) (string, error)
}

func (h *SandboxHandle) StartStdioMCPProcess(ctx context.Context, spec MCPSessionSpec, server MCPServerLaunchSpec, workspace string) (MCPProcess, error) {
	return newCommandSandboxMCPProcess(ctx, h, spec, server, workspace)
}

func newCommandSandboxMCPProcess(ctx context.Context, executor sandboxCommandExecutor, spec MCPSessionSpec, server MCPServerLaunchSpec, workspace string) (MCPProcess, error) {
	if executor == nil {
		return nil, fmt.Errorf("sandbox command executor unavailable")
	}
	workspace = strings.TrimSpace(workspace)
	if workspace == "" {
		workspace = "/workspace"
	}
	processID := fmt.Sprintf("%s-%d", sanitizeMCPToolSegment(spec.TaskID+"-"+server.Name), sandboxMCPProcessSeq.Add(1))
	runDir := path.Join("/tmp", "agent-hub-mcp-"+processID)
	startScript, err := sandboxMCPStartScript(runDir, workspace, server)
	if err != nil {
		return nil, err
	}
	if _, err := executor.Execute(ctx, "bash", []string{"-lc", startScript}); err != nil {
		return nil, fmt.Errorf("start sandbox MCP process: %w", err)
	}

	processCtx, cancel := context.WithCancel(ctx)
	stdinReader, stdinWriter := io.Pipe()
	stdoutReader, stdoutWriter := io.Pipe()
	p := &commandSandboxMCPProcess{
		ctx:          processCtx,
		cancel:       cancel,
		executor:     executor,
		runDir:       runDir,
		stdinReader:  stdinReader,
		stdinWriter:  stdinWriter,
		stdoutReader: stdoutReader,
		stdoutWriter: stdoutWriter,
	}
	go p.forwardStdin()
	go p.forwardStdout()
	return p, nil
}

func sandboxMCPStartScript(runDir, workspace string, server MCPServerLaunchSpec) (string, error) {
	command := strings.TrimSpace(server.Command)
	if command == "" {
		return "", fmt.Errorf("MCP command is required")
	}
	var parts []string
	for _, key := range sortedStringKeys(server.Env) {
		if !validShellEnvKey(key) {
			return "", fmt.Errorf("invalid MCP env key %q", key)
		}
		parts = append(parts, shellQuoteForBash(key+"="+server.Env[key]))
	}
	parts = append(parts, shellQuoteForBash(command))
	for _, arg := range server.Args {
		parts = append(parts, shellQuoteForBash(arg))
	}
	inner := fmt.Sprintf(
		"exec 3<>%s; exec 4<>%s; cd %s && exec env %s <&3 >&4 2> %s",
		shellQuoteForBash(path.Join(runDir, "in")),
		shellQuoteForBash(path.Join(runDir, "out")),
		shellQuoteForBash(workspace),
		strings.Join(parts, " "),
		shellQuoteForBash(path.Join(runDir, "stderr")),
	)
	return fmt.Sprintf(
		"set -e; run=%s; rm -rf \"$run\"; mkdir -p \"$run\"; mkfifo \"$run/in\" \"$run/out\"; nohup setsid sh -c %s >/dev/null 2>&1 < /dev/null & echo $! > \"$run/pid\"",
		shellQuoteForBash(runDir),
		shellQuoteForBash(inner),
	), nil
}

type commandSandboxMCPProcess struct {
	ctx          context.Context
	cancel       context.CancelFunc
	executor     sandboxCommandExecutor
	runDir       string
	stdinReader  *io.PipeReader
	stdinWriter  *io.PipeWriter
	stdoutReader *io.PipeReader
	stdoutWriter *io.PipeWriter
	stopOnce     sync.Once
	stopErr      error
}

func (p *commandSandboxMCPProcess) Stdin() io.Writer {
	return p.stdinWriter
}

func (p *commandSandboxMCPProcess) Stdout() io.Reader {
	return p.stdoutReader
}

func (p *commandSandboxMCPProcess) Stop(ctx context.Context) error {
	p.stopOnce.Do(func() {
		p.cancel()
		_ = p.stdinReader.Close()
		_ = p.stdinWriter.Close()
		_ = p.stdoutReader.Close()
		_ = p.stdoutWriter.Close()
		_, p.stopErr = p.executor.Execute(ctx, "bash", []string{"-lc", `if [ -f "$1/pid" ]; then kill "$(cat "$1/pid")" 2>/dev/null || true; fi; rm -rf "$1"`, "agent-hub-mcp-stop", p.runDir})
	})
	return p.stopErr
}

func (p *commandSandboxMCPProcess) forwardStdin() {
	scanner := bufio.NewScanner(p.stdinReader)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		if err := p.writeLine(p.ctx, scanner.Text()); err != nil {
			_ = p.stdoutWriter.CloseWithError(err)
			return
		}
	}
	if err := scanner.Err(); err != nil && p.ctx.Err() == nil {
		_ = p.stdoutWriter.CloseWithError(err)
	}
}

func (p *commandSandboxMCPProcess) forwardStdout() {
	for {
		line, err := p.readLine(p.ctx)
		if err != nil {
			if p.ctx.Err() == nil {
				_ = p.stdoutWriter.CloseWithError(err)
			}
			return
		}
		if _, err := fmt.Fprintln(p.stdoutWriter, line); err != nil {
			return
		}
	}
}

func (p *commandSandboxMCPProcess) writeLine(ctx context.Context, line string) error {
	_, err := p.executor.Execute(ctx, "bash", []string{"-lc", `printf "%s\n" "$1" > "$2"`, "agent-hub-mcp-write", line, path.Join(p.runDir, "in")})
	if err != nil {
		return fmt.Errorf("write sandbox MCP stdin: %w", err)
	}
	return nil
}

func (p *commandSandboxMCPProcess) readLine(ctx context.Context) (string, error) {
	out, err := p.executor.Execute(ctx, "bash", []string{"-lc", `IFS= read -r line < "$1"; printf "%s" "$line"`, "agent-hub-mcp-read", path.Join(p.runDir, "out")})
	if err != nil {
		return "", fmt.Errorf("read sandbox MCP stdout: %w", err)
	}
	return strings.TrimRight(out, "\r\n"), nil
}

func sortedStringKeys(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func validShellEnvKey(key string) bool {
	if key == "" {
		return false
	}
	for i, r := range key {
		ok := r == '_' || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (i > 0 && r >= '0' && r <= '9')
		if !ok {
			return false
		}
	}
	return true
}
