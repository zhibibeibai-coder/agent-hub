package main

import (
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestReceptionistSwarmShowsAgentCapabilitySummary(t *testing.T) {
	roster := []types.AgentSpec{{
		Role:         "coder",
		Name:         "Coder",
		SystemPrompt: "write code",
		Model:        "code-model",
		Tools:        []string{"read_file", "write_file", "read_file"},
		Skills: []types.SkillBinding{
			{Name: "tdd", Enabled: true, Required: true},
			{Name: "check", Enabled: false},
		},
		MCPServers: []types.MCPServerBinding{{
			Name:    "repo",
			Command: "secret-command",
			Env:     map[string]string{"TOKEN": "secret-token-value"},
			Enabled: true,
		}},
	}, {
		Role:         "reviewer",
		Name:         "Reviewer",
		SystemPrompt: "review code",
		Tools:        []string{"read_file"},
		Skills:       []types.SkillBinding{{Name: "check", Enabled: true}},
		MCPServers:   []types.MCPServerBinding{{Name: "repo", Enabled: true, Required: true}},
	}}
	shell := &receptionistShell{
		hub: orchestrator.NewHub(staticRosterCoordinator{roster: roster}, orchestrator.NewDAGEngine()),
	}

	out := shell.renderSwarm()
	want := "agent_capabilities=prompted:2 | fixed_model:1 | tool_bindings=4 | unique_tools=2 | skill_bindings=2 | required_skills=1 | unique_skills=2 | mcp_bindings=2 | required_mcp=1 | unique_mcp=1 | formal_harnesses=2 | missing_harnesses=0 | capability_profiles=2"
	if !strings.Contains(out, want) {
		t.Fatalf("swarm output missing agent capability summary %q:\n%s", want, out)
	}
	for _, forbidden := range []string{"secret-command", "secret-token-value", "TOKEN"} {
		if strings.Contains(out, forbidden) {
			t.Fatalf("swarm capability summary leaked MCP secret-bearing detail %q:\n%s", forbidden, out)
		}
	}
}

func TestReceptionistSwarmAgentCapabilitiesCountsMissingHarnesses(t *testing.T) {
	roster := []types.AgentSpec{{
		Role:         "mystery",
		Name:         "Mystery",
		SystemPrompt: "unregistered role",
	}, {
		Role:         "documenter",
		Name:         "Documenter",
		SystemPrompt: "write docs",
		Tools:        []string{"read_file", "write_file"},
	}}
	shell := &receptionistShell{
		hub: orchestrator.NewHub(staticRosterCoordinator{roster: roster}, orchestrator.NewDAGEngine()),
	}

	out := shell.renderSwarm()
	want := "formal_harnesses=1 | missing_harnesses=1 | capability_profiles=1"
	if !strings.Contains(out, want) {
		t.Fatalf("swarm output missing harness contract summary %q:\n%s", want, out)
	}
}
