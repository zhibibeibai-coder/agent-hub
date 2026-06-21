package worker

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestCubeSandboxStdioMCPProcessSmoke(t *testing.T) {
	if os.Getenv("AGENT_HUB_RUN_CUBESANDBOX_SMOKE") != "1" {
		t.Skip("set AGENT_HUB_RUN_CUBESANDBOX_SMOKE=1 with CUBE_API_URL and CUBE_TEMPLATE_ID to run real CubeSandbox MCP smoke")
	}
	apiURL := os.Getenv("CUBE_API_URL")
	templateID := os.Getenv("CUBE_TEMPLATE_ID")
	if apiURL == "" || templateID == "" {
		t.Skip("CUBE_API_URL and CUBE_TEMPLATE_ID are required for real CubeSandbox MCP smoke")
	}
	apiKey := os.Getenv("CUBE_API_KEY")
	if apiKey == "" {
		apiKey = "dummy"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	factory := NewSandboxFactory(SandboxFactoryConfig{
		APIURL:     apiURL,
		APIKey:     apiKey,
		TemplateID: templateID,
	})
	if err := factory.HealthCheck(ctx); err != nil {
		t.Fatalf("CubeSandbox health check failed: %v", err)
	}
	handle, err := factory.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire CubeSandbox: %v", err)
	}
	defer func() {
		handle.Destroy()
		factory.totalDestroyed.Add(1)
		factory.decActive()
	}()

	if _, err := handle.Execute(ctx, "bash", []string{"-lc", "mkdir -p /workspace"}); err != nil {
		t.Fatalf("prepare /workspace: %v", err)
	}
	process, err := handle.StartStdioMCPProcess(ctx, MCPSessionSpec{
		TaskID:       "sandbox-mcp-smoke",
		WorkspaceDir: "/workspace",
	}, MCPServerLaunchSpec{
		Name:    "python-smoke",
		Command: "python3",
		Args:    []string{"-u", "-c", pythonSmokeMCPServer},
	}, "/workspace")
	if err != nil {
		t.Fatalf("start sandbox MCP process: %v", err)
	}
	defer func() {
		stopCtx, stopCancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer stopCancel()
		if err := process.Stop(stopCtx); err != nil {
			t.Fatalf("stop sandbox MCP process: %v", err)
		}
	}()

	client := newStdioMCPClient(process.Stdin(), process.Stdout())
	if err := client.initialize(ctx); err != nil {
		t.Fatalf("initialize sandbox MCP: %v", err)
	}
	defs, err := client.listTools(ctx)
	if err != nil {
		t.Fatalf("list sandbox MCP tools: %v", err)
	}
	if len(defs) != 1 || defs[0].Name != "echo" {
		t.Fatalf("expected echo tool from sandbox MCP, got %#v", defs)
	}
	got, err := client.callTool(ctx, "echo", map[string]any{"message": "hello from CubeSandbox"})
	if err != nil {
		t.Fatalf("call sandbox MCP tool: %v", err)
	}
	if got != "echo: hello from CubeSandbox" {
		t.Fatalf("unexpected sandbox MCP tool response: %q", got)
	}
}

const pythonSmokeMCPServer = `
import json
import sys

for line in sys.stdin:
    try:
        req = json.loads(line)
    except Exception as exc:
        continue
    if "id" not in req:
        continue
    method = req.get("method")
    if method == "initialize":
        result = {
            "protocolVersion": "2024-11-05",
            "serverInfo": {"name": "cube-smoke", "version": "test"},
            "capabilities": {},
        }
        resp = {"jsonrpc": "2.0", "id": req["id"], "result": result}
    elif method == "tools/list":
        result = {
            "tools": [{
                "name": "echo",
                "description": "echo a message",
                "inputSchema": {
                    "type": "object",
                    "properties": {"message": {"type": "string"}},
                },
            }]
        }
        resp = {"jsonrpc": "2.0", "id": req["id"], "result": result}
    elif method == "tools/call":
        params = req.get("params") or {}
        args = params.get("arguments") or {}
        text = "echo: " + str(args.get("message", ""))
        resp = {
            "jsonrpc": "2.0",
            "id": req["id"],
            "result": {"content": [{"type": "text", "text": text}]},
        }
    else:
        resp = {
            "jsonrpc": "2.0",
            "id": req["id"],
            "error": {"code": -32601, "message": "unknown method"},
        }
    print(json.dumps(resp), flush=True)
`
