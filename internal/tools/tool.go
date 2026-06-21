// Package tools defines the callable tool abstraction for harness execution.
// Tools are what AgentSpec.Tools resolves to at dispatch time.
package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strings"
)

// Tool is a callable capability within a harness execution environment.
type Tool interface {
	Name() string
	Schema() map[string]any
	Call(ctx context.Context, args map[string]any) (string, error)
}

// 鈹€鈹€鈹€ Registry 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

// Registry maps tool names to their implementations.
type Registry struct {
	byName map[string]Tool
}

func NewRegistry() *Registry {
	return &Registry{byName: make(map[string]Tool)}
}

func (r *Registry) Register(t Tool) {
	r.byName[t.Name()] = t
}

func (r *Registry) Resolve(names []string) []Tool {
	seen := make(map[string]bool)
	var result []Tool
	for _, name := range names {
		if seen[name] {
			continue
		}
		if t, ok := r.byName[name]; ok {
			seen[name] = true
			result = append(result, t)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name() < result[j].Name()
	})
	return result
}

func BuildToolSchema(allowed []Tool) []map[string]any {
	if len(allowed) == 0 {
		return nil
	}
	schemas := make([]map[string]any, 0, len(allowed))
	for _, t := range allowed {
		schemas = append(schemas, map[string]any{
			"type": "function",
			"function": map[string]any{
				"name":        t.Name(),
				"description": t.Name() + " tool",
				"parameters":  t.Schema(),
			},
		})
	}
	return schemas
}

// 鈹€鈹€鈹€ ToolCall 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

// ToolCall represents a single tool invocation from the LLM.
type ToolCall struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

// ParseToolCalls extracts tool-use requests from LLM output.
//
// ACCEPTED FORMAT (v1):
//
//	<tool_call>
//	{"name":"read_file","arguments":{"path":"main.go"}}
//	</tool_call>
//
// Only ONE tool call per <tool_call> block. Unknown formats are silently ignored.
// No top-level JSON arrays, no alternate tags, no inline variants.
func ParseToolCalls(content string) []ToolCall {
	var calls []ToolCall

	for {
		idx := strings.Index(content, "<tool_call>")
		if idx < 0 {
			break
		}
		idx += len("<tool_call>")
		end := strings.Index(content[idx:], "</tool_call>")
		if end < 0 {
			break
		}

		jsonStr := strings.TrimSpace(content[idx : idx+end])
		content = content[idx+end+len("</tool_call>"):]

		var tc ToolCall
		if err := json.Unmarshal([]byte(jsonStr), &tc); err != nil {
			log.Printf("[tools] ParseToolCalls: invalid JSON in <tool_call> block: %v", err)
			continue
		}
		if tc.Name == "" {
			log.Printf("[tools] ParseToolCalls: missing 'name' in tool call JSON")
			continue
		}
		calls = append(calls, tc)
	}

	return calls
}

// ExecuteToolCall dispatches a single tool call to the matching tool.
func ExecuteToolCall(ctx context.Context, allowed []Tool, call ToolCall) (string, error) {
	for _, t := range allowed {
		if t.Name() == call.Name {
			log.Printf("[tools] executing: %s(%v)", call.Name, summarizeArgs(call.Arguments))
			result, err := t.Call(ctx, call.Arguments)
			if err != nil {
				log.Printf("[tools] %s FAILED: %v", call.Name, err)
				return "", fmt.Errorf("%s: %w", call.Name, err)
			}
			log.Printf("[tools] %s OK (%d chars)", call.Name, len(result))
			return result, nil
		}
	}
	log.Printf("[tools] tool %q not in allowed set (available: %v)", call.Name, toolNames(allowed))
	return "", fmt.Errorf("tool %q not in allowed set", call.Name)
}

// 鈹€鈹€鈹€ Helpers 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

func summarizeArgs(args map[string]any) string {
	if len(args) == 0 {
		return "{}"
	}
	keys := make([]string, 0, len(args))
	for k := range args {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	b.WriteString("{")
	for i, k := range keys {
		v := fmt.Sprint(args[k])
		if len(v) > 40 {
			v = v[:40] + "..."
		}
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(fmt.Sprintf("%s=%q", k, v))
	}
	b.WriteString("}")
	return b.String()
}

func toolNames(allowed []Tool) []string {
	names := make([]string, len(allowed))
	for i, t := range allowed {
		names[i] = t.Name()
	}
	return names
}

// DefaultRegistry is the global registry populated at startup.
var DefaultRegistry = NewRegistry()
