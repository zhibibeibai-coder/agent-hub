package worker

import (
	"context"
	"encoding/json"
	"io"
	"testing"
	"time"
)

func TestStdioMCPClientIgnoresServerNotificationsBetweenResponses(t *testing.T) {
	serverInput, clientOutput := io.Pipe()
	clientInput, serverOutput := io.Pipe()
	defer serverInput.Close()
	defer clientOutput.Close()
	defer clientInput.Close()
	defer serverOutput.Close()

	go func() {
		dec := json.NewDecoder(serverInput)
		enc := json.NewEncoder(serverOutput)
		for {
			var req struct {
				ID     any    `json:"id,omitempty"`
				Method string `json:"method"`
			}
			if err := dec.Decode(&req); err != nil {
				return
			}
			switch req.Method {
			case "initialize":
				_ = enc.Encode(map[string]any{
					"jsonrpc": "2.0",
					"method":  "notifications/progress",
					"params":  map[string]any{"message": "warming up"},
				})
				_ = enc.Encode(map[string]any{
					"jsonrpc": "2.0",
					"id":      req.ID,
					"result": map[string]any{
						"protocolVersion": "2024-11-05",
						"serverInfo":      map[string]any{"name": "fake", "version": "test"},
						"capabilities":    map[string]any{},
					},
				})
			case "notifications/initialized":
			case "tools/list":
				_ = enc.Encode(map[string]any{
					"jsonrpc": "2.0",
					"method":  "notifications/tools/list_changed",
				})
				_ = enc.Encode(map[string]any{
					"jsonrpc": "2.0",
					"id":      req.ID,
					"result": map[string]any{
						"tools": []map[string]any{{
							"name": "echo",
						}},
					},
				})
				return
			}
		}
	}()

	client := newStdioMCPClient(clientOutput, clientInput)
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
		t.Fatalf("expected echoed tool definition after interleaved notifications, got %#v", defs)
	}
}
