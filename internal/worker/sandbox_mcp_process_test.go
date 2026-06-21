package worker

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestCommandSandboxMCPProcessBridgesStdioThroughSandboxCommands(t *testing.T) {
	executor := newScriptedSandboxExecutor([]string{
		`{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2024-11-05","serverInfo":{"name":"fake","version":"test"},"capabilities":{}}}`,
		`{"jsonrpc":"2.0","id":2,"result":{"tools":[{"name":"echo","description":"echo","inputSchema":{"type":"object","properties":{"message":{"type":"string"}}}}]}}`,
		`{"jsonrpc":"2.0","id":3,"result":{"content":[{"type":"text","text":"echo: hi"}]}}`,
	})

	process, err := newCommandSandboxMCPProcess(context.Background(), executor, MCPSessionSpec{
		TaskID:       "task-1",
		WorkspaceDir: "/workspace",
	}, MCPServerLaunchSpec{
		Name:    "sandbox-stdio",
		Command: "sandbox-mcp",
		Args:    []string{"--serve"},
		Env:     map[string]string{"MODE": "test"},
	}, "/workspace")
	if err != nil {
		t.Fatalf("newCommandSandboxMCPProcess returned error: %v", err)
	}
	client := newStdioMCPClient(process.Stdin(), process.Stdout())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := client.initialize(ctx); err != nil {
		t.Fatalf("initialize returned error: %v", err)
	}
	defs, err := client.listTools(ctx)
	if err != nil {
		t.Fatalf("listTools returned error: %v", err)
	}
	if len(defs) != 1 || defs[0].Name != "echo" {
		t.Fatalf("expected echo tool definition, got %#v", defs)
	}
	got, err := client.callTool(ctx, "echo", map[string]any{"message": "hi"})
	if err != nil {
		t.Fatalf("callTool returned error: %v", err)
	}
	if got != "echo: hi" {
		t.Fatalf("expected echo response, got %q", got)
	}
	waitForRecordedWrite(t, executor, "tools/call")
	if err := process.Stop(ctx); err != nil {
		t.Fatalf("Stop returned error: %v", err)
	}

	commands := strings.Join(executor.commands(), "\n")
	if !strings.Contains(commands, "mkfifo") || !strings.Contains(commands, "sandbox-mcp") {
		t.Fatalf("expected start command to create FIFOs and launch server, got:\n%s", commands)
	}
	writes := strings.Join(executor.writes(), "\n")
	for _, method := range []string{"initialize", "notifications/initialized", "tools/list", "tools/call"} {
		if !strings.Contains(writes, method) {
			t.Fatalf("expected sandbox stdin writes to include %s, got:\n%s", method, writes)
		}
	}
	if !strings.Contains(commands, "kill") || !strings.Contains(commands, "rm -rf") {
		t.Fatalf("expected stop command to kill and clean up process, got:\n%s", commands)
	}
}

func waitForRecordedWrite(t *testing.T, executor *scriptedSandboxExecutor, needle string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(strings.Join(executor.writes(), "\n"), needle) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for sandbox stdin write containing %q; writes:\n%s", needle, strings.Join(executor.writes(), "\n"))
}

func TestSandboxMCPStartScriptRejectsUnsafeEnvKey(t *testing.T) {
	_, err := sandboxMCPStartScript("/tmp/run", "/workspace", MCPServerLaunchSpec{
		Command: "sandbox-mcp",
		Env:     map[string]string{"BAD-KEY": "x"},
	})
	if err == nil || !strings.Contains(err.Error(), "invalid MCP env key") {
		t.Fatalf("expected invalid env key error, got %v", err)
	}
}

type scriptedSandboxExecutor struct {
	mu        sync.Mutex
	responses chan string
	seen      []string
	stdin     []string
}

func newScriptedSandboxExecutor(responses []string) *scriptedSandboxExecutor {
	ch := make(chan string, len(responses))
	for _, response := range responses {
		ch <- response
	}
	return &scriptedSandboxExecutor{responses: ch}
}

func (e *scriptedSandboxExecutor) Execute(ctx context.Context, cmd string, args []string) (string, error) {
	e.mu.Lock()
	e.seen = append(e.seen, cmd+" "+strings.Join(args, " "))
	e.mu.Unlock()
	script := ""
	if len(args) > 1 {
		script = args[1]
	}
	if strings.Contains(script, `printf "%s\n" "$1" > "$2"`) {
		e.mu.Lock()
		if len(args) > 3 {
			e.stdin = append(e.stdin, args[3])
		}
		e.mu.Unlock()
		return "", nil
	}
	if strings.Contains(script, "IFS= read -r line") {
		select {
		case response := <-e.responses:
			return response, nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	return "", nil
}

func (e *scriptedSandboxExecutor) commands() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]string(nil), e.seen...)
}

func (e *scriptedSandboxExecutor) writes() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]string(nil), e.stdin...)
}
