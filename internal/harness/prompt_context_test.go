package harness

import (
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestRenderSystemPromptIncludesSkillContextAndMCPRefs(t *testing.T) {
	prompt := RenderSystemPrompt("base role prompt", Env{
		SkillContexts: []SkillContext{
			{
				Name:         "research-helper",
				Description:  "Focused research workflow.",
				Instructions: "Use local evidence first.",
				Available:    true,
			},
			{
				Name:      "missing-skill",
				Available: false,
				Error:     "SKILL.md not found",
			},
		},
		MCPServers: []types.MCPServerBinding{
			{
				Name:      "repo-filesystem",
				Transport: "configured",
				Command:   "secret-command",
				Env:       map[string]string{"SECRET": "do-not-render"},
				Enabled:   true,
			},
			{Name: "disabled-mcp", Enabled: false},
		},
		MCPContexts: []MCPContext{
			{Name: "repo-filesystem", Transport: "stdio", Available: true, Tools: []string{"read_file"}},
			{Name: "missing-runtime", Available: false, Error: "MCP runtime manager not configured"},
		},
	})

	for _, want := range []string{
		"base role prompt",
		"## Role Skill Context",
		"### research-helper",
		"Focused research workflow.",
		"Use local evidence first.",
		"### missing-skill (unavailable)",
		"SKILL.md not found",
		"## Declared MCP Servers",
		"repo-filesystem (configured)",
		"## MCP Runtime Context",
		"repo-filesystem: available (stdio); exposed tools: read_file",
		"missing-runtime: unavailable (MCP runtime manager not configured)",
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("expected prompt to contain %q, got:\n%s", want, prompt)
		}
	}

	for _, forbidden := range []string{"disabled-mcp", "secret-command", "SECRET", "do-not-render"} {
		if strings.Contains(prompt, forbidden) {
			t.Fatalf("prompt leaked %q:\n%s", forbidden, prompt)
		}
	}
}

func TestRenderSystemPromptSkipsEmptyMCPSectionWhenNoEnabledRefs(t *testing.T) {
	prompt := RenderSystemPrompt("base", Env{
		MCPServers: []types.MCPServerBinding{
			{Name: "disabled", Enabled: false},
		},
	})

	if strings.Contains(prompt, "Declared MCP Servers") {
		t.Fatalf("expected disabled-only MCP refs to be omitted, got:\n%s", prompt)
	}
}
