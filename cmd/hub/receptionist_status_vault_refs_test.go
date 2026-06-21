package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestReceptionistStatusFileIncludesVaultRefsSummary(t *testing.T) {
	t.Setenv("WORKER_LAUNCH_STATUS_PATH", "")
	t.Setenv("MIMO_API_KEY", "mimo-secret-value")
	t.Setenv("DEEPSEEK_API_KEY", "")
	t.Setenv("CLAUDE_API_KEY", "")
	t.Setenv("GPT_API_KEY", "")
	t.Setenv("CUBE_API_KEY", "cube-secret-value")
	roster := []types.AgentSpec{{
		Role: "coder",
		MCPServers: []types.MCPServerBinding{{
			Name:      "repo-filesystem",
			Transport: "stdio",
			Command:   "secret-command",
			Args:      []string{"--token", "arg-secret-value"},
			Env: map[string]string{
				"TOKEN":         "secret-token-value",
				"SSH_AUTH_SOCK": "socket-secret-value",
			},
			Enabled: true,
		}, {
			Name:    "disabled-mcp",
			Env:     map[string]string{"DISABLED_SECRET": "hidden"},
			Enabled: false,
		}},
	}}
	hub := orchestrator.NewHub(staticRosterCoordinator{roster: roster}, orchestrator.NewDAGEngine())

	dir := t.TempDir()
	workOrders := receptionistpolicy.NewWorkOrderStore(filepath.Join(dir, "state.json"))
	statusPath := filepath.Join(dir, "status.json")
	writeWorkOrderStatusFileWithHub(hub, workOrders, nil, statusPath)

	data, err := os.ReadFile(statusPath)
	if err != nil {
		t.Fatal(err)
	}
	var status receptionistpolicy.WorkOrderStatus
	if err := json.Unmarshal(data, &status); err != nil {
		t.Fatalf("parse status json: %v\n%s", err, data)
	}
	vaultRefs := status.VaultRefs
	if vaultRefs == nil || vaultRefs.ProcessEnvRefs != 5 ||
		vaultRefs.ProcessEnvSet != 2 ||
		vaultRefs.ProcessEnvUnset != 3 ||
		vaultRefs.MCPEnvRefs != 2 ||
		vaultRefs.MCPBindingsWithEnv != 1 ||
		!vaultRefs.Redacted ||
		vaultRefs.Scope != "local_credential_boundary" {
		t.Fatalf("unexpected vault refs status: %#v\n%s", vaultRefs, data)
	}
	raw := string(data)
	for _, forbidden := range []string{
		"MIMO_API_KEY",
		"CUBE_API_KEY",
		"TOKEN",
		"SSH_AUTH_SOCK",
		"mimo-secret-value",
		"cube-secret-value",
		"secret-token-value",
		"socket-secret-value",
		"secret-command",
		"--token",
		"arg-secret-value",
		"repo-filesystem",
		"coder",
		"stdio",
		"disabled-mcp",
		"DISABLED_SECRET",
		"hidden",
		"cloud Vault store completed",
	} {
		if strings.Contains(raw, forbidden) {
			t.Fatalf("status JSON vault refs summary leaked detail %q:\n%s", forbidden, data)
		}
	}
}
