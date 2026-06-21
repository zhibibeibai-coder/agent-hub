package main

import (
	"context"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/coordinator"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestReceptionistAgentsShowsCoordinatorRoster(t *testing.T) {
	shell := &receptionistShell{
		hub: orchestrator.NewHub(
			coordinator.New(llm.NewClient(llm.Config{})),
			orchestrator.NewDAGEngine(),
		),
	}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/agents") {
			t.Fatal("expected /agents to be handled")
		}
	})

	for _, want := range []string{
		"Coordinator agent roster (10)",
		"roster_contract=ok",
		"role=coder",
		"name=Coder",
		"tools=execute_command,read_file,write_file",
		"skills=karpathy-guidelines,tdd",
		"mcp=repo-filesystem",
		"role=reviewer",
		"model=claude-sonnet-4-20250514",
		"role=researcher",
		"mcp=knowledge-base",
		"role=product",
		"harness=research",
		"capabilities=read_fs",
		"skills=think",
		"role=documenter",
		"harness=writing",
		"capabilities=read_fs,write_fs",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("agent roster output missing %q:\n%s", want, out)
		}
	}
}

func TestReceptionistAgentsShowsMissingHarnessForUnknownRole(t *testing.T) {
	roster := []types.AgentSpec{{
		Name:         "Mystery",
		Role:         "mystery",
		SystemPrompt: "attempt unregistered work",
	}}
	shell := &receptionistShell{
		hub: orchestrator.NewHub(
			staticRosterCoordinator{roster: roster},
			orchestrator.NewDAGEngine(),
		),
	}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/agents") {
			t.Fatal("expected /agents to be handled")
		}
	})
	for _, want := range []string{
		"role=mystery",
		"harness=missing",
		"capabilities=none",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("agent roster output missing %q:\n%s", want, out)
		}
	}
}

func TestReceptionistAgentsFlagsRosterContractViolation(t *testing.T) {
	shell := &receptionistShell{
		hub: orchestrator.NewHub(
			staticRosterCoordinator{roster: makeAgentRoster(21)},
			orchestrator.NewDAGEngine(),
		),
	}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/agents") {
			t.Fatal("expected /agents to be handled")
		}
	})
	for _, want := range []string{
		"Coordinator agent roster (21)",
		"roster_contract=invalid",
		"max is 20",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("agent roster output missing %q:\n%s", want, out)
		}
	}
}

func TestReceptionistAgentsFlagsInvalidSkillAndMCPBindings(t *testing.T) {
	roster := makeAgentRoster(1)
	roster[0].Skills = []types.SkillBinding{{Enabled: true}}
	roster[0].MCPServers = []types.MCPServerBinding{{Enabled: true}}
	shell := &receptionistShell{
		hub: orchestrator.NewHub(
			staticRosterCoordinator{roster: roster},
			orchestrator.NewDAGEngine(),
		),
	}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/agents") {
			t.Fatal("expected /agents to be handled")
		}
	})
	for _, want := range []string{
		"roster_contract=invalid",
		"skill binding 0 has empty name",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("agent roster output missing %q:\n%s", want, out)
		}
	}
}

func TestReceptionistAgentsFlagsInvalidMCPBindingWhenSkillsAreValid(t *testing.T) {
	roster := makeAgentRoster(1)
	roster[0].Skills = []types.SkillBinding{{Name: "tdd", Enabled: true}}
	roster[0].MCPServers = []types.MCPServerBinding{{Enabled: true}}
	shell := &receptionistShell{
		hub: orchestrator.NewHub(
			staticRosterCoordinator{roster: roster},
			orchestrator.NewDAGEngine(),
		),
	}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/agents") {
			t.Fatal("expected /agents to be handled")
		}
	})
	for _, want := range []string{
		"roster_contract=invalid",
		"MCP binding 0 has empty name",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("agent roster output missing %q:\n%s", want, out)
		}
	}
}

func TestReceptionistAgentsExplainsMissingRoster(t *testing.T) {
	shell := &receptionistShell{hub: orchestrator.NewHub(nil, orchestrator.NewDAGEngine())}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/agents") {
			t.Fatal("expected /agents to be handled")
		}
	})
	if !strings.Contains(out, "Coordinator roster is empty or not configured") {
		t.Fatalf("missing coordinator should be clear:\n%s", out)
	}
}

func TestReceptionistHelpShowsAgentsCommand(t *testing.T) {
	shell := &receptionistShell{}
	if !strings.Contains(shell.renderHelp(), "/agents") {
		t.Fatalf("help should advertise /agents:\n%s", shell.renderHelp())
	}
}

type staticRosterCoordinator struct {
	roster []types.AgentSpec
}

func (c staticRosterCoordinator) Roster() []types.AgentSpec {
	return append([]types.AgentSpec(nil), c.roster...)
}

func (c staticRosterCoordinator) Decompose(context.Context, string) (*types.DAG, error) {
	return nil, nil
}

func makeAgentRoster(count int) []types.AgentSpec {
	roster := make([]types.AgentSpec, count)
	for i := range roster {
		role := "agent-" + string(rune('a'+i))
		roster[i] = types.AgentSpec{Name: role, Role: role, SystemPrompt: "complete assigned work"}
	}
	return roster
}
