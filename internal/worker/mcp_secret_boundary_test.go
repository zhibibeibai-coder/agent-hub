package worker

import (
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestPoolBindLaunchContractKeepsRuntimeMCPSecretsForWorker(t *testing.T) {
	worker := NewSandboxWorker("sandbox-1", llm.NewClient(llm.Config{}), SandboxConfig{})
	pool := NewPool([]orchestrator.Worker{worker}, PoolConfig{
		Size:     1,
		Strategy: LBStrategy("round_robin"),
		HarnessResolver: func(role string) harness.Harness {
			return stubHarness{}
		},
	})

	spec := types.ExecutionSpec{
		TaskID:       "task-1",
		WorkspaceDir: t.TempDir(),
		Agent:        types.AgentSpec{Role: "coder"},
		Backend:      types.BackendSandbox,
		MCPServers: []types.MCPServerBinding{{
			Name:      "repo",
			Transport: "stdio",
			Command:   "secret-command",
			Args:      []string{"--token", "secret-token-value"},
			Env:       map[string]string{"TOKEN": "secret-token-value"},
			Enabled:   true,
			Required:  true,
		}},
	}

	bound, ok := pool.bindLaunchContract(worker, spec).(*SandboxWorker)
	if !ok {
		t.Fatalf("expected sandbox worker clone")
	}
	if len(bound.launch.MCPServers) != 1 || len(bound.env.MCPServers) != 1 {
		t.Fatalf("expected launch and env MCP refs, launch=%#v env=%#v", bound.launch.MCPServers, bound.env.MCPServers)
	}
	assertRuntimeMCPSecretBinding(t, bound.launch.MCPServers[0])
	assertRuntimeMCPSecretBinding(t, bound.env.MCPServers[0])

	spec.MCPServers[0].Args[1] = "mutated"
	spec.MCPServers[0].Env["TOKEN"] = "mutated"
	assertRuntimeMCPSecretBinding(t, bound.launch.MCPServers[0])
	assertRuntimeMCPSecretBinding(t, bound.env.MCPServers[0])
}

func assertRuntimeMCPSecretBinding(t *testing.T, binding types.MCPServerBinding) {
	t.Helper()
	if binding.Command != "secret-command" ||
		len(binding.Args) != 2 || binding.Args[1] != "secret-token-value" ||
		binding.Env["TOKEN"] != "secret-token-value" ||
		!binding.Enabled || !binding.Required {
		t.Fatalf("runtime MCP binding should keep executable secret refs for the worker: %#v", binding)
	}
}
