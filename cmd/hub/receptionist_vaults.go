package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type vaultEnvRef struct {
	Name string
	Kind string
}

var processVaultEnvRefs = []vaultEnvRef{
	{Name: "MIMO_API_KEY", Kind: "llm_api_key"},
	{Name: "DEEPSEEK_API_KEY", Kind: "llm_api_key"},
	{Name: "CLAUDE_API_KEY", Kind: "llm_api_key"},
	{Name: "GPT_API_KEY", Kind: "llm_api_key"},
	{Name: "CUBE_API_KEY", Kind: "cubesandbox_api_key"},
}

func (s *receptionistShell) renderVaults() string {
	var b strings.Builder
	b.WriteString("Vault credential refs\n")
	b.WriteString("Values are never printed; remote adapter evidence is not a completed cloud Vault store.\n")
	b.WriteString(renderRemoteVaultStatus())
	b.WriteString(fmt.Sprintf("process_env_refs (%d)\n", len(processVaultEnvRefs)))
	for _, ref := range processVaultEnvRefs {
		b.WriteString(renderProcessVaultRef(ref))
	}

	mcpRefs := collectMCPVaultRefs(nil)
	if s.hub != nil {
		mcpRefs = collectMCPVaultRefs(s.hub.Roster())
	}
	if len(mcpRefs) == 0 {
		b.WriteString("No MCP environment credential refs are declared in the Coordinator roster.\n")
		return b.String()
	}
	b.WriteString(fmt.Sprintf("mcp_env_refs (%d)\n", len(mcpRefs)))
	for _, ref := range mcpRefs {
		b.WriteString(ref.render())
	}
	return b.String()
}

func renderRemoteVaultStatus() string {
	urlSet := strings.TrimSpace(os.Getenv("VAULT_URL")) != ""
	tokenSet := strings.TrimSpace(os.Getenv("VAULT_TOKEN")) != ""
	return fmt.Sprintf("remote_backend=http | configured=%t | token_set=%t | token=redacted\n", urlSet, tokenSet)
}

func renderProcessVaultRef(ref vaultEnvRef) string {
	return fmt.Sprintf(
		"ref=%s | kind=%s | set=%t | value=redacted\n",
		safeVaultToken(ref.Name),
		safeVaultToken(ref.Kind),
		strings.TrimSpace(os.Getenv(ref.Name)) != "",
	)
}

type mcpVaultRef struct {
	Name      string
	Role      string
	Transport string
	EnvKeys   []string
}

func collectMCPVaultRefs(roster []types.AgentSpec) []mcpVaultRef {
	var refs []mcpVaultRef
	for _, agent := range roster {
		role := blankAs(agent.Role, agent.Name)
		for _, server := range agent.MCPServers {
			if !server.Enabled || strings.TrimSpace(server.Name) == "" || len(server.Env) == 0 {
				continue
			}
			keys := sortedVaultKeys(server.Env)
			if len(keys) == 0 {
				continue
			}
			refs = append(refs, mcpVaultRef{
				Name:      server.Name,
				Role:      role,
				Transport: server.Transport,
				EnvKeys:   keys,
			})
		}
	}
	sort.SliceStable(refs, func(i, j int) bool {
		left := refs[i].Name + refs[i].Role
		right := refs[j].Name + refs[j].Role
		return left < right
	})
	return refs
}

func (r mcpVaultRef) render() string {
	parts := []string{
		"mcp=" + safeVaultToken(r.Name),
		"declared_by=" + safeVaultToken(r.Role),
		"transport=" + blankAs(safeVaultToken(r.Transport), "configured"),
		"env_keys=" + joinedOrNone(r.EnvKeys),
		"values=redacted",
	}
	return strings.Join(parts, " | ") + "\n"
}

func sortedVaultKeys(env map[string]string) []string {
	keys := make([]string, 0, len(env))
	for key := range env {
		key = safeVaultToken(key)
		if key != "" {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	return keys
}

func safeVaultToken(value string) string {
	value = strings.Join(strings.Fields(value), "_")
	value = strings.ReplaceAll(value, "|", "/")
	return strings.TrimSpace(value)
}
