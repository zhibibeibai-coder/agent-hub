package worker

import (
	"context"
	"fmt"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/vault"
)

func resolveMCPVaultEnvRefs(ctx context.Context, backend vault.Backend, spec MCPSessionSpec, env map[string]string) (map[string]string, error) {
	if len(env) == 0 {
		return nil, nil
	}
	out := make(map[string]string, len(env))
	scope := vaultScopeForMCPSpec(spec)
	for key, value := range env {
		refText := strings.TrimSpace(value)
		if !strings.HasPrefix(refText, "vault://") {
			out[key] = value
			continue
		}
		if backend == nil {
			return nil, fmt.Errorf("vault backend unavailable for env %s", key)
		}
		ref, err := vault.ParseRef(refText)
		if err != nil {
			return nil, fmt.Errorf("env %s: %w", key, err)
		}
		secret, err := backend.Resolve(ctx, ref, scope)
		if err != nil {
			return nil, fmt.Errorf("env %s: %w", key, err)
		}
		out[key] = secret.Value
	}
	return out, nil
}

func vaultScopeForMCPSpec(spec MCPSessionSpec) string {
	for _, value := range []string{spec.TaskID, spec.SessionID, spec.Role} {
		value = strings.TrimSpace(value)
		if value != "" {
			return value
		}
	}
	return "default"
}
