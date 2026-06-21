package worker

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/vault"
)

func TestProcessMCPManagerResolvesVaultEnvRefsBeforeLaunch(t *testing.T) {
	launcher := &fakeMCPProcessLauncher{}
	manager := NewSandboxProcessMCPManager(SandboxProcessMCPManagerConfig{
		Enabled:         true,
		AllowedCommands: []string{"sandbox-mcp"},
		Launcher:        launcher,
		Vault:           fakeVaultBackend{values: map[string]string{"vault://task-1/github-token": "runtime-secret"}},
	})
	session, err := manager.Acquire(context.Background(), MCPSessionSpec{
		TaskID: "task-1",
		Servers: []types.MCPServerBinding{{
			Name:      "repo",
			Transport: "stdio",
			Command:   "sandbox-mcp",
			Env:       map[string]string{"TOKEN": "vault://task-1/github-token", "MODE": "readonly"},
			Enabled:   true,
		}},
	})
	if err != nil {
		t.Fatalf("Acquire returned error: %v", err)
	}
	defer session.Close(context.Background())
	if len(launcher.servers) != 1 {
		t.Fatalf("expected launcher to receive one server, got %#v", launcher.servers)
	}
	if got := launcher.servers[0].Env["TOKEN"]; got != "runtime-secret" {
		t.Fatalf("expected resolved vault env, got %q", got)
	}
	if got := launcher.servers[0].Env["MODE"]; got != "readonly" {
		t.Fatalf("expected non-vault env to pass through, got %q", got)
	}
	contexts := session.Contexts()
	if len(contexts) != 1 || !contexts[0].Available {
		t.Fatalf("expected MCP context to be available, got %#v", contexts)
	}
}

func TestProcessMCPManagerFailsClosedWhenVaultBackendMissing(t *testing.T) {
	launcher := &fakeMCPProcessLauncher{}
	manager := NewLocalProcessMCPManager(LocalProcessMCPManagerConfig{
		Enabled:         true,
		AllowedCommands: []string{"local-mcp"},
	})
	manager.launcher = launcher
	session, err := manager.Acquire(context.Background(), MCPSessionSpec{
		TaskID: "task-1",
		Servers: []types.MCPServerBinding{{
			Name:      "repo",
			Transport: "stdio",
			Command:   "local-mcp",
			Env:       map[string]string{"TOKEN": "vault://task-1/github-token"},
			Enabled:   true,
		}},
	})
	if err != nil {
		t.Fatalf("Acquire returned error: %v", err)
	}
	if len(launcher.servers) != 0 {
		t.Fatalf("missing vault backend must not launch process, got %#v", launcher.servers)
	}
	contexts := session.Contexts()
	if len(contexts) != 1 || contexts[0].Available || !strings.Contains(contexts[0].Error, "vault backend unavailable") {
		t.Fatalf("expected fail-closed vault context, got %#v", contexts)
	}
}

func TestProcessMCPManagerFailsClosedOnCrossScopeVaultRef(t *testing.T) {
	launcher := &fakeMCPProcessLauncher{}
	manager := NewSandboxProcessMCPManager(SandboxProcessMCPManagerConfig{
		Enabled:         true,
		AllowedCommands: []string{"sandbox-mcp"},
		Launcher:        launcher,
		Vault:           fakeVaultBackend{values: map[string]string{"vault://task-2/github-token": "wrong-scope-secret"}},
	})
	session, err := manager.Acquire(context.Background(), MCPSessionSpec{
		TaskID: "task-1",
		Servers: []types.MCPServerBinding{{
			Name:      "repo",
			Transport: "stdio",
			Command:   "sandbox-mcp",
			Env:       map[string]string{"TOKEN": "vault://task-2/github-token"},
			Enabled:   true,
		}},
	})
	if err != nil {
		t.Fatalf("Acquire returned error: %v", err)
	}
	if len(launcher.servers) != 0 {
		t.Fatalf("cross-scope vault ref must not launch process, got %#v", launcher.servers)
	}
	contexts := session.Contexts()
	if len(contexts) != 1 || contexts[0].Available || !strings.Contains(contexts[0].Error, "not allowed") {
		t.Fatalf("expected cross-scope vault denial, got %#v", contexts)
	}
}

type fakeVaultBackend struct {
	values map[string]string
}

func (b fakeVaultBackend) Resolve(ctx context.Context, ref vault.Ref, scope string) (vault.Secret, error) {
	if !ref.MatchesScope(scope) {
		return vault.Secret{}, fmt.Errorf("vault ref %s is not allowed for scope %q", ref.String(), scope)
	}
	value, ok := b.values[ref.String()]
	if !ok {
		return vault.Secret{}, fmt.Errorf("vault ref %s not found", ref.String())
	}
	return vault.Secret{Ref: ref, Value: value}, nil
}

func (b fakeVaultBackend) Revoke(ctx context.Context, ref vault.Ref, scope string) error {
	return nil
}

func (b fakeVaultBackend) Audit(ctx context.Context, event vault.AuditEvent) error {
	return nil
}
