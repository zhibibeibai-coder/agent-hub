package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestLocalProcessMCPManagerDisabledMarksRefsUnavailable(t *testing.T) {
	manager := NewLocalProcessMCPManager(LocalProcessMCPManagerConfig{
		Enabled: false,
	})

	session, err := manager.Acquire(context.Background(), MCPSessionSpec{
		Servers: []types.MCPServerBinding{
			{Name: "repo-filesystem", Transport: "stdio", Command: "unused", Enabled: true},
			{Name: "disabled", Transport: "stdio", Command: "unused", Enabled: false},
		},
	})
	if err != nil {
		t.Fatalf("Acquire returned error: %v", err)
	}
	contexts := session.Contexts()
	if len(contexts) != 1 ||
		contexts[0].Name != "repo-filesystem" ||
		contexts[0].Available ||
		contexts[0].Error != "local MCP process manager disabled" {
		t.Fatalf("expected disabled manager to mark enabled refs unavailable, got %#v", contexts)
	}
}

func TestLocalProcessMCPManagerRejectsUnsupportedTransport(t *testing.T) {
	manager := NewLocalProcessMCPManager(LocalProcessMCPManagerConfig{
		Enabled:         true,
		AllowedCommands: []string{os.Args[0]},
	})

	session, err := manager.Acquire(context.Background(), MCPSessionSpec{
		Servers: []types.MCPServerBinding{
			{Name: "http-mcp", Transport: "sse", Command: os.Args[0], Enabled: true},
		},
	})
	if err != nil {
		t.Fatalf("Acquire returned error: %v", err)
	}
	contexts := session.Contexts()
	if len(contexts) != 1 ||
		contexts[0].Name != "http-mcp" ||
		contexts[0].Available ||
		contexts[0].Error != "only stdio MCP transport is supported by local process manager" {
		t.Fatalf("expected unsupported transport to be unavailable, got %#v", contexts)
	}
}

func TestLocalProcessMCPManagerRejectsNonAllowlistedCommand(t *testing.T) {
	manager := NewLocalProcessMCPManager(LocalProcessMCPManagerConfig{
		Enabled:         true,
		AllowedCommands: []string{"allowed-only"},
	})

	session, err := manager.Acquire(context.Background(), MCPSessionSpec{
		Servers: []types.MCPServerBinding{
			{Name: "blocked", Transport: "stdio", Command: os.Args[0], Enabled: true},
		},
	})
	if err != nil {
		t.Fatalf("Acquire returned error: %v", err)
	}
	contexts := session.Contexts()
	if len(contexts) != 1 ||
		contexts[0].Name != "blocked" ||
		contexts[0].Available ||
		contexts[0].Error == "" {
		t.Fatalf("expected non-allowlisted command to be unavailable, got %#v", contexts)
	}
}

func TestLocalProcessMCPManagerStartsAllowlistedProcessListsToolsAndCallsTool(t *testing.T) {
	manager := NewLocalProcessMCPManager(LocalProcessMCPManagerConfig{
		Enabled:         true,
		AllowedCommands: []string{os.Args[0]},
		StopTimeout:     time.Second,
	})

	session, err := manager.Acquire(context.Background(), MCPSessionSpec{
		WorkspaceDir: t.TempDir(),
		Servers: []types.MCPServerBinding{
			{
				Name:      "local-stdio",
				Transport: "stdio",
				Command:   os.Args[0],
				Args:      []string{"-test.run=TestLocalProcessMCPManagerHelper", "-test.v=false"},
				Env: map[string]string{
					"AGENT_HUB_MCP_HELPER": "1",
				},
				Enabled: true,
			},
		},
	})
	if err != nil {
		t.Fatalf("Acquire returned error: %v", err)
	}
	contexts := session.Contexts()
	if len(contexts) != 1 || contexts[0].Name != "local-stdio" || !contexts[0].Available {
		t.Fatalf("expected allowlisted process to be available, got %#v", contexts)
	}
	if len(contexts[0].Tools) != 1 || contexts[0].Tools[0] != "mcp__local_stdio__echo" {
		t.Fatalf("expected MCP context to expose namespaced tool, got %#v", contexts[0].Tools)
	}
	runtimeTools := session.Tools()
	if len(runtimeTools) != 1 || runtimeTools[0].Name() != "mcp__local_stdio__echo" {
		t.Fatalf("expected one runtime MCP tool, got %#v", runtimeTools)
	}
	got, err := runtimeTools[0].Call(context.Background(), map[string]any{"message": "hi"})
	if err != nil {
		t.Fatalf("MCP runtime tool call returned error: %v", err)
	}
	if got != "echo: hi" {
		t.Fatalf("expected MCP tool result, got %q", got)
	}

	closeCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := session.Close(closeCtx); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}
}

func TestSandboxProcessMCPManagerStartsThroughLauncherListsToolsAndCallsTool(t *testing.T) {
	launcher := &fakeMCPProcessLauncher{}
	manager := NewSandboxProcessMCPManager(SandboxProcessMCPManagerConfig{
		Enabled:         true,
		AllowedCommands: []string{"sandbox-mcp"},
		StopTimeout:     time.Second,
		Launcher:        launcher,
	})

	session, err := manager.Acquire(context.Background(), MCPSessionSpec{
		TaskID:            "task-1",
		NodeID:            "node-1",
		Role:              "researcher",
		WorkspaceDir:      "/workspace",
		SessionID:         "session-1",
		InputCheckpointID: "ckpt-1",
		Servers: []types.MCPServerBinding{
			{
				Name:      "sandbox-stdio",
				Transport: "stdio",
				Command:   "sandbox-mcp",
				Args:      []string{"--serve"},
				Env: map[string]string{
					"TOKEN": "redacted-by-context-renderer",
				},
				Enabled: true,
			},
		},
	})
	if err != nil {
		t.Fatalf("Acquire returned error: %v", err)
	}
	if len(launcher.specs) != 1 || launcher.specs[0].WorkspaceDir != "/workspace" || launcher.specs[0].InputCheckpointID != "ckpt-1" {
		t.Fatalf("expected sandbox launcher to receive node workspace/checkpoint spec, got %#v", launcher.specs)
	}
	if len(launcher.servers) != 1 || launcher.servers[0].Command != "sandbox-mcp" || launcher.servers[0].Args[0] != "--serve" {
		t.Fatalf("expected sandbox launcher to receive server launch spec, got %#v", launcher.servers)
	}

	contexts := session.Contexts()
	if len(contexts) != 1 || contexts[0].Name != "sandbox-stdio" || !contexts[0].Available {
		t.Fatalf("expected sandbox MCP process to be available, got %#v", contexts)
	}
	if len(contexts[0].Tools) != 1 || contexts[0].Tools[0] != "mcp__sandbox_stdio__echo" {
		t.Fatalf("expected namespaced sandbox MCP tool, got %#v", contexts[0].Tools)
	}
	runtimeTools := session.Tools()
	if len(runtimeTools) != 1 || runtimeTools[0].Name() != "mcp__sandbox_stdio__echo" {
		t.Fatalf("expected one runtime MCP tool, got %#v", runtimeTools)
	}
	got, err := runtimeTools[0].Call(context.Background(), map[string]any{"message": "from sandbox"})
	if err != nil {
		t.Fatalf("MCP runtime tool call returned error: %v", err)
	}
	if got != "echo: from sandbox" {
		t.Fatalf("expected MCP tool result, got %q", got)
	}

	closeCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := session.Close(closeCtx); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}
	if len(launcher.processes) != 1 || !launcher.processes[0].stopped.Load() {
		t.Fatalf("expected sandbox MCP process to be stopped")
	}
}

func TestSandboxProcessMCPManagerNilLauncherMarksRefsUnavailable(t *testing.T) {
	manager := NewSandboxProcessMCPManager(SandboxProcessMCPManagerConfig{
		Enabled:         true,
		AllowedCommands: []string{"sandbox-mcp"},
	})

	session, err := manager.Acquire(context.Background(), MCPSessionSpec{
		Servers: []types.MCPServerBinding{
			{Name: "sandbox-stdio", Transport: "stdio", Command: "sandbox-mcp", Enabled: true},
		},
	})
	if err != nil {
		t.Fatalf("Acquire returned error: %v", err)
	}
	contexts := session.Contexts()
	if len(contexts) != 1 ||
		contexts[0].Name != "sandbox-stdio" ||
		contexts[0].Available ||
		contexts[0].Error != "sandbox MCP process launcher unavailable" {
		t.Fatalf("expected nil sandbox launcher to mark refs unavailable, got %#v", contexts)
	}
}

func TestLocalProcessMCPManagerHelper(t *testing.T) {
	if os.Getenv("AGENT_HUB_MCP_HELPER") != "1" {
		return
	}
	runFakeMCPServer(t)
	for {
		time.Sleep(time.Second)
	}
}

func runFakeMCPServer(t *testing.T) {
	t.Helper()
	dec := json.NewDecoder(os.Stdin)
	enc := json.NewEncoder(os.Stdout)
	for {
		var req struct {
			ID     any             `json:"id,omitempty"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params,omitempty"`
		}
		if err := dec.Decode(&req); err != nil {
			return
		}
		if req.ID == nil {
			continue
		}
		switch req.Method {
		case "initialize":
			writeMCPTestResponse(t, enc, req.ID, map[string]any{
				"protocolVersion": "2024-11-05",
				"serverInfo":      map[string]any{"name": "fake-mcp", "version": "test"},
				"capabilities":    map[string]any{},
			})
		case "tools/list":
			writeMCPTestResponse(t, enc, req.ID, map[string]any{
				"tools": []map[string]any{{
					"name":        "echo",
					"description": "echo a message",
					"inputSchema": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"message": map[string]any{"type": "string"},
						},
					},
				}},
			})
		case "tools/call":
			var params struct {
				Name      string         `json:"name"`
				Arguments map[string]any `json:"arguments"`
			}
			if err := json.Unmarshal(req.Params, &params); err != nil {
				writeMCPTestError(t, enc, req.ID, -32602, err.Error())
				continue
			}
			if params.Name != "echo" {
				writeMCPTestError(t, enc, req.ID, -32601, "unknown tool")
				continue
			}
			writeMCPTestResponse(t, enc, req.ID, map[string]any{
				"content": []map[string]any{{
					"type": "text",
					"text": fmt.Sprintf("echo: %v", params.Arguments["message"]),
				}},
			})
		default:
			writeMCPTestError(t, enc, req.ID, -32601, "unknown method")
		}
	}
}

type fakeMCPProcessLauncher struct {
	specs     []MCPSessionSpec
	servers   []MCPServerLaunchSpec
	processes []*fakeMCPProcess
}

func (l *fakeMCPProcessLauncher) StartMCPProcess(ctx context.Context, spec MCPSessionSpec, server MCPServerLaunchSpec) (MCPProcess, error) {
	process := newFakeMCPProcess()
	l.specs = append(l.specs, spec)
	l.servers = append(l.servers, server)
	l.processes = append(l.processes, process)
	return process, nil
}

type fakeMCPProcess struct {
	stdinWriter  *io.PipeWriter
	stdoutReader *io.PipeReader
	serverInput  *io.PipeReader
	serverOutput *io.PipeWriter
	stopped      atomic.Bool
}

func newFakeMCPProcess() *fakeMCPProcess {
	serverInput, stdinWriter := io.Pipe()
	stdoutReader, serverOutput := io.Pipe()
	p := &fakeMCPProcess{
		stdinWriter:  stdinWriter,
		stdoutReader: stdoutReader,
		serverInput:  serverInput,
		serverOutput: serverOutput,
	}
	go serveFakeMCPProcess(serverInput, serverOutput)
	return p
}

func (p *fakeMCPProcess) Stdin() io.Writer {
	return p.stdinWriter
}

func (p *fakeMCPProcess) Stdout() io.Reader {
	return p.stdoutReader
}

func (p *fakeMCPProcess) Stop(ctx context.Context) error {
	if p.stopped.Swap(true) {
		return nil
	}
	_ = p.stdinWriter.Close()
	_ = p.stdoutReader.Close()
	_ = p.serverInput.Close()
	_ = p.serverOutput.Close()
	return nil
}

func serveFakeMCPProcess(input io.Reader, output io.Writer) {
	dec := json.NewDecoder(input)
	enc := json.NewEncoder(output)
	for {
		var req struct {
			ID     any             `json:"id,omitempty"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params,omitempty"`
		}
		if err := dec.Decode(&req); err != nil {
			return
		}
		if req.ID == nil {
			continue
		}
		switch req.Method {
		case "initialize":
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result": map[string]any{
					"protocolVersion": "2024-11-05",
					"serverInfo":      map[string]any{"name": "fake-sandbox-mcp", "version": "test"},
					"capabilities":    map[string]any{},
				},
			})
		case "tools/list":
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result": map[string]any{
					"tools": []map[string]any{{
						"name":        "echo",
						"description": "echo a message",
						"inputSchema": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"message": map[string]any{"type": "string"},
							},
						},
					}},
				},
			})
		case "tools/call":
			var params struct {
				Name      string         `json:"name"`
				Arguments map[string]any `json:"arguments"`
			}
			if err := json.Unmarshal(req.Params, &params); err != nil || params.Name != "echo" {
				_ = enc.Encode(map[string]any{
					"jsonrpc": "2.0",
					"id":      req.ID,
					"error":   map[string]any{"code": -32601, "message": "unknown tool"},
				})
				continue
			}
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result": map[string]any{
					"content": []map[string]any{{
						"type": "text",
						"text": fmt.Sprintf("echo: %v", params.Arguments["message"]),
					}},
				},
			})
		default:
			_ = enc.Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"error":   map[string]any{"code": -32601, "message": "unknown method"},
			})
		}
	}
}

func writeMCPTestResponse(t *testing.T, enc *json.Encoder, id any, result any) {
	t.Helper()
	if err := enc.Encode(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"result":  result,
	}); err != nil {
		t.Fatalf("write MCP response: %v", err)
	}
}

func writeMCPTestError(t *testing.T, enc *json.Encoder, id any, code int, message string) {
	t.Helper()
	if err := enc.Encode(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"error": map[string]any{
			"code":    code,
			"message": message,
		},
	}); err != nil {
		t.Fatalf("write MCP error: %v", err)
	}
}
