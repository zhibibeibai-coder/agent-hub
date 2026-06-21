package orchestrator

import (
	"context"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestHubRosterReturnsDeepCopyFromCoordinator(t *testing.T) {
	fake := &sharedRosterCoordinator{roster: []types.AgentSpec{{
		Name:  "Coder",
		Role:  "coder",
		Tools: []string{"read_file"},
		Skills: []types.SkillBinding{{
			Name:    "tdd",
			Enabled: true,
			Config:  map[string]any{"mode": "strict"},
		}},
		MCPServers: []types.MCPServerBinding{{
			Name: "repo-filesystem",
			Args: []string{"--root", "."},
			Env:  map[string]string{"ROOT": "."},
		}},
	}}}
	hub := NewHub(fake, NewDAGEngine())

	roster := hub.Roster()
	roster[0].Tools[0] = "mutated_tool"
	roster[0].Skills[0].Config["mode"] = "mutated"
	roster[0].MCPServers[0].Args[0] = "mutated_arg"
	roster[0].MCPServers[0].Env["ROOT"] = "mutated_env"

	fresh := hub.Roster()
	if fresh[0].Tools[0] != "read_file" ||
		fresh[0].Skills[0].Config["mode"] != "strict" ||
		fresh[0].MCPServers[0].Args[0] != "--root" ||
		fresh[0].MCPServers[0].Env["ROOT"] != "." {
		t.Fatalf("Hub.Roster should deep-copy coordinator roster, got %#v", fresh[0])
	}
}

func TestHubRosterValidationUsesSharedBindingRules(t *testing.T) {
	hub := NewHub(&sharedRosterCoordinator{roster: []types.AgentSpec{{
		Name:         "Coder",
		Role:         "coder",
		SystemPrompt: "write code",
		Skills:       []types.SkillBinding{{Enabled: true}},
		MCPServers:   []types.MCPServerBinding{{Name: "repo-filesystem", Enabled: true}},
	}}}, NewDAGEngine())
	if err := hub.RosterValidationError(); err == nil {
		t.Fatal("expected empty skill binding to violate roster contract")
	}

	hub = NewHub(&sharedRosterCoordinator{roster: []types.AgentSpec{{
		Name:         "Coder",
		Role:         "coder",
		SystemPrompt: "write code",
		Skills:       []types.SkillBinding{{Name: "tdd", Enabled: true}},
		MCPServers:   []types.MCPServerBinding{{Enabled: true}},
	}}}, NewDAGEngine())
	if err := hub.RosterValidationError(); err == nil {
		t.Fatal("expected empty MCP binding to violate roster contract")
	}
}

type sharedRosterCoordinator struct {
	roster []types.AgentSpec
}

func (c *sharedRosterCoordinator) Roster() []types.AgentSpec {
	return c.roster
}

func (c *sharedRosterCoordinator) Decompose(context.Context, string) (*types.DAG, error) {
	return nil, nil
}
