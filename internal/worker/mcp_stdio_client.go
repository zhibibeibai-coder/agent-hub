package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/zhibibeibai-coder/agent-hub/internal/tools"
)

type stdioMCPClient struct {
	enc    *json.Encoder
	dec    *json.Decoder
	nextID atomic.Int64
	mu     sync.Mutex
}

func newStdioMCPClient(stdin io.Writer, stdout io.Reader) *stdioMCPClient {
	return &stdioMCPClient{
		enc: json.NewEncoder(stdin),
		dec: json.NewDecoder(stdout),
	}
}

func (c *stdioMCPClient) initialize(ctx context.Context) error {
	var result map[string]any
	if err := c.call(ctx, "initialize", map[string]any{
		"protocolVersion": "2024-11-05",
		"clientInfo": map[string]any{
			"name":    "agent-hub-worker",
			"version": "phase2-local",
		},
		"capabilities": map[string]any{},
	}, &result); err != nil {
		return err
	}
	return c.notify(ctx, "notifications/initialized", nil)
}

type mcpToolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	InputSchema map[string]any `json:"inputSchema,omitempty"`
}

func (c *stdioMCPClient) listTools(ctx context.Context) ([]mcpToolDefinition, error) {
	var result struct {
		Tools []mcpToolDefinition `json:"tools"`
	}
	if err := c.call(ctx, "tools/list", nil, &result); err != nil {
		return nil, err
	}
	return result.Tools, nil
}

func (c *stdioMCPClient) callTool(ctx context.Context, name string, args map[string]any) (string, error) {
	var result json.RawMessage
	if err := c.call(ctx, "tools/call", map[string]any{
		"name":      name,
		"arguments": args,
	}, &result); err != nil {
		return "", err
	}
	return formatMCPToolResult(result)
}

type mcpJSONRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *mcpRPCError    `json:"error,omitempty"`
}

type mcpRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (c *stdioMCPClient) call(ctx context.Context, method string, params any, out any) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	id := c.nextID.Add(1)
	req := map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  method,
	}
	if params != nil {
		req["params"] = params
	}
	if err := c.enc.Encode(req); err != nil {
		return fmt.Errorf("send MCP %s: %w", method, err)
	}

	resp, err := c.readResponse(ctx, id)
	if err != nil {
		return fmt.Errorf("read MCP %s response: %w", method, err)
	}
	if resp.Error != nil {
		return fmt.Errorf("MCP %s error %d: %s", method, resp.Error.Code, resp.Error.Message)
	}
	if out == nil {
		return nil
	}
	if raw, ok := out.(*json.RawMessage); ok {
		*raw = append((*raw)[:0], resp.Result...)
		return nil
	}
	if len(resp.Result) == 0 {
		return nil
	}
	if err := json.Unmarshal(resp.Result, out); err != nil {
		return fmt.Errorf("decode MCP %s result: %w", method, err)
	}
	return nil
}

func (c *stdioMCPClient) readResponse(ctx context.Context, expectedID int64) (mcpJSONRPCResponse, error) {
	for {
		var resp mcpJSONRPCResponse
		if err := decodeJSONWithContext(ctx, c.dec, &resp); err != nil {
			return mcpJSONRPCResponse{}, err
		}
		if resp.ID == nil {
			continue
		}
		if !mcpResponseIDMatches(resp.ID, expectedID) {
			return mcpJSONRPCResponse{}, fmt.Errorf("unexpected MCP response id %v (expected %d)", resp.ID, expectedID)
		}
		return resp, nil
	}
}

func mcpResponseIDMatches(raw any, expected int64) bool {
	switch id := raw.(type) {
	case float64:
		return int64(id) == expected
	case int:
		return int64(id) == expected
	case int64:
		return id == expected
	case json.Number:
		n, err := id.Int64()
		return err == nil && n == expected
	default:
		return fmt.Sprint(raw) == fmt.Sprint(expected)
	}
}

func (c *stdioMCPClient) notify(ctx context.Context, method string, params any) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	req := map[string]any{
		"jsonrpc": "2.0",
		"method":  method,
	}
	if params != nil {
		req["params"] = params
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := c.enc.Encode(req); err != nil {
		return fmt.Errorf("send MCP %s notification: %w", method, err)
	}
	return nil
}

func decodeJSONWithContext(ctx context.Context, dec *json.Decoder, out any) error {
	type decodeResult struct {
		err error
	}
	ch := make(chan decodeResult, 1)
	go func() {
		ch <- decodeResult{err: dec.Decode(out)}
	}()

	select {
	case result := <-ch:
		return result.err
	case <-ctx.Done():
		return ctx.Err()
	}
}

type mcpRuntimeTool struct {
	exposedName string
	remoteName  string
	schema      map[string]any
	client      *stdioMCPClient
}

func (t *mcpRuntimeTool) Name() string { return t.exposedName }

func (t *mcpRuntimeTool) Schema() map[string]any {
	if len(t.schema) == 0 {
		return map[string]any{"type": "object", "properties": map[string]any{}}
	}
	return cloneMap(t.schema)
}

func (t *mcpRuntimeTool) Call(ctx context.Context, args map[string]any) (string, error) {
	return t.client.callTool(ctx, t.remoteName, args)
}

func buildMCPRuntimeTools(serverName string, defs []mcpToolDefinition, client *stdioMCPClient) ([]tools.Tool, []string, error) {
	seen := make(map[string]bool, len(defs))
	runtimeTools := make([]tools.Tool, 0, len(defs))
	names := make([]string, 0, len(defs))
	for _, def := range defs {
		remoteName := strings.TrimSpace(def.Name)
		if remoteName == "" {
			return nil, nil, fmt.Errorf("MCP server %q returned a tool without a name", serverName)
		}
		exposedName := mcpExposedToolName(serverName, remoteName)
		if seen[exposedName] {
			return nil, nil, fmt.Errorf("MCP server %q returned conflicting tool name %q", serverName, exposedName)
		}
		seen[exposedName] = true
		runtimeTools = append(runtimeTools, &mcpRuntimeTool{
			exposedName: exposedName,
			remoteName:  remoteName,
			schema:      cloneMap(def.InputSchema),
			client:      client,
		})
		names = append(names, exposedName)
	}
	return runtimeTools, names, nil
}

func mcpExposedToolName(serverName, toolName string) string {
	return "mcp__" + sanitizeMCPToolSegment(serverName) + "__" + sanitizeMCPToolSegment(toolName)
}

func sanitizeMCPToolSegment(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var b strings.Builder
	lastUnderscore := false
	for _, r := range value {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if ok {
			b.WriteRune(r)
			lastUnderscore = false
			continue
		}
		if !lastUnderscore {
			b.WriteByte('_')
			lastUnderscore = true
		}
	}
	out := strings.Trim(b.String(), "_")
	if out == "" {
		return "unnamed"
	}
	return out
}

func formatMCPToolResult(raw json.RawMessage) (string, error) {
	var result struct {
		Content []struct {
			Type string `json:"type,omitempty"`
			Text string `json:"text,omitempty"`
		} `json:"content,omitempty"`
		IsError bool `json:"isError,omitempty"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return string(raw), nil
	}
	var parts []string
	for _, part := range result.Content {
		if strings.TrimSpace(part.Text) != "" {
			parts = append(parts, part.Text)
		}
	}
	text := strings.Join(parts, "\n")
	if text == "" {
		text = string(raw)
	}
	if result.IsError {
		return "", errors.New(text)
	}
	return text, nil
}

func cloneMap(src map[string]any) map[string]any {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]any, len(src))
	for key, value := range src {
		dst[key] = value
	}
	return dst
}
