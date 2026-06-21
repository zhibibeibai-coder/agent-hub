package main

import (
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestReceptionistVaultsShowsOnlyRedactedCredentialRefs(t *testing.T) {
	t.Setenv("MIMO_API_KEY", "mimo-secret-value")
	t.Setenv("DEEPSEEK_API_KEY", "")
	t.Setenv("CLAUDE_API_KEY", "")
	t.Setenv("GPT_API_KEY", "")
	t.Setenv("CUBE_API_KEY", "cube-secret-value")
	t.Setenv("VAULT_URL", "https://vault.example")
	t.Setenv("VAULT_TOKEN", "vault-secret-token")

	hub := orchestrator.NewHub(rosterCoordinator{roster: []types.AgentSpec{
		{
			Role: "coder",
			MCPServers: []types.MCPServerBinding{
				{
					Name:      "repo-filesystem",
					Transport: "stdio",
					Command:   "secret-command",
					Args:      []string{"--token", "arg-secret-value"},
					Env: map[string]string{
						"TOKEN":         "secret-token-value",
						"SSH_AUTH_SOCK": "socket-secret-value",
					},
					Enabled: true,
				},
				{Name: "disabled-mcp", Env: map[string]string{"DISABLED_SECRET": "hidden"}, Enabled: false},
			},
		},
	}}, orchestrator.NewDAGEngine())
	shell := &receptionistShell{hub: hub}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/vaults") {
			t.Fatal("expected /vaults to be handled")
		}
	})
	for _, want := range []string{
		"Vault credential refs",
		"remote_backend=http | configured=true | token_set=true | token=redacted",
		"process_env_refs (5)",
		"ref=MIMO_API_KEY | kind=llm_api_key | set=true | value=redacted",
		"ref=GPT_API_KEY | kind=llm_api_key | set=false | value=redacted",
		"ref=CUBE_API_KEY | kind=cubesandbox_api_key | set=true | value=redacted",
		"mcp_env_refs (1)",
		"mcp=repo-filesystem",
		"declared_by=coder",
		"transport=stdio",
		"env_keys=SSH_AUTH_SOCK,TOKEN",
		"values=redacted",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("vault output missing %q:\n%s", want, out)
		}
	}
	for _, forbidden := range []string{
		"mimo-secret-value",
		"cube-secret-value",
		"secret-token-value",
		"socket-secret-value",
		"secret-command",
		"arg-secret-value",
		"https://vault.example",
		"vault-secret-token",
		"disabled-mcp",
		"DISABLED_SECRET",
		"hidden",
	} {
		if strings.Contains(out, forbidden) {
			t.Fatalf("vault output leaked %q:\n%s", forbidden, out)
		}
	}
}

func TestReceptionistVaultsExplainsNoMCPRefs(t *testing.T) {
	shell := &receptionistShell{hub: orchestrator.NewHub(nil, orchestrator.NewDAGEngine())}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/vaults") {
			t.Fatal("expected /vaults to be handled")
		}
	})
	if !strings.Contains(out, "No MCP environment credential refs are declared") {
		t.Fatalf("missing MCP refs should be clear:\n%s", out)
	}
}

func TestReceptionistHelpShowsVaultsCommand(t *testing.T) {
	shell := &receptionistShell{}
	if !strings.Contains(shell.renderHelp(), "/vaults") {
		t.Fatalf("help should advertise /vaults:\n%s", shell.renderHelp())
	}
}
