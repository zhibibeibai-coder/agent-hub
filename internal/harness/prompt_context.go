package harness

import (
	"fmt"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

// RenderSystemPrompt adds execution-time capability context to a role prompt.
// The coordinator declares skills/MCP refs; worker launch materializes skills.
func RenderSystemPrompt(base string, env Env) string {
	var b strings.Builder
	b.WriteString(base)
	appendSkillContext(&b, env.SkillContexts)
	appendMCPContext(&b, env.MCPServers)
	appendMCPRuntimeContext(&b, env.MCPContexts)
	return b.String()
}

func appendSkillContext(b *strings.Builder, skills []SkillContext) {
	if len(skills) == 0 {
		return
	}
	b.WriteString("\n\n## Role Skill Context\n")
	b.WriteString("Use these role-bound skill instructions as read-only guidance for this node. They do not grant extra tools or memory-write permission.\n")
	for _, skill := range skills {
		if strings.TrimSpace(skill.Name) == "" {
			continue
		}
		if !skill.Available {
			b.WriteString(fmt.Sprintf("\n### %s (unavailable)\n", skill.Name))
			if skill.Error != "" {
				b.WriteString(fmt.Sprintf("- reason: %s\n", skill.Error))
			}
			continue
		}
		b.WriteString(fmt.Sprintf("\n### %s\n", skill.Name))
		if skill.Description != "" {
			b.WriteString(fmt.Sprintf("- description: %s\n", skill.Description))
		}
		if skill.Instructions != "" {
			b.WriteString(skill.Instructions)
			if !strings.HasSuffix(skill.Instructions, "\n") {
				b.WriteString("\n")
			}
		}
	}
}

func appendMCPContext(b *strings.Builder, servers []types.MCPServerBinding) {
	if len(servers) == 0 {
		return
	}
	var enabled []types.MCPServerBinding
	for _, server := range servers {
		if strings.TrimSpace(server.Name) != "" && server.Enabled {
			enabled = append(enabled, server)
		}
	}
	if len(enabled) == 0 {
		return
	}
	b.WriteString("\n\n## Declared MCP Servers\n")
	b.WriteString("These MCP server refs are declared for this role. Treat them as unavailable unless the worker runtime exposes corresponding tools in this node.\n")
	for _, server := range enabled {
		name := strings.TrimSpace(server.Name)
		b.WriteString(fmt.Sprintf("- %s", name))
		if server.Transport != "" {
			b.WriteString(fmt.Sprintf(" (%s)", server.Transport))
		}
		b.WriteString("\n")
	}
}

func appendMCPRuntimeContext(b *strings.Builder, contexts []MCPContext) {
	if len(contexts) == 0 {
		return
	}
	b.WriteString("\n\n## MCP Runtime Context\n")
	b.WriteString("Runtime MCP state is redacted. It reports availability only and never exposes commands, args, or env.\n")
	for _, ctx := range contexts {
		name := strings.TrimSpace(ctx.Name)
		if name == "" {
			continue
		}
		if !ctx.Available {
			b.WriteString(fmt.Sprintf("- %s: unavailable", name))
			if ctx.Error != "" {
				b.WriteString(fmt.Sprintf(" (%s)", ctx.Error))
			}
			b.WriteString("\n")
			continue
		}
		b.WriteString(fmt.Sprintf("- %s: available", name))
		if ctx.Transport != "" {
			b.WriteString(fmt.Sprintf(" (%s)", ctx.Transport))
		}
		if len(ctx.Tools) > 0 {
			b.WriteString(fmt.Sprintf("; exposed tools: %s", strings.Join(ctx.Tools, ", ")))
		}
		b.WriteString("\n")
	}
}
