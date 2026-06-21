package worker

import (
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

const workerProcessRedactedValue = "[redacted]"

func sanitizeWorkerProcessSpecForPersistence(spec types.ExecutionSpec) types.ExecutionSpec {
	out := cloneExecutionSpec(spec)
	out.Goal = redactFreeformIfSensitive(out.Goal)
	out.Input = redactFreeformIfSensitive(out.Input)
	out.Task.Goal = redactFreeformIfSensitive(out.Task.Goal)
	out.Task.Input = redactFreeformIfSensitive(out.Task.Input)
	out.Agent = sanitizeAgentForPersistence(out.Agent)
	out.Task.Agent = sanitizeAgentForPersistence(out.Task.Agent)
	out.MCPServers = sanitizeMCPBindingsForPersistence(out.MCPServers)
	return out
}

func sanitizeWorkerProcessResultForPersistence(res types.Result) types.Result {
	out := cloneResult(res)
	out.Output = redactFreeformIfSensitive(out.Output)
	out.Error = redactFreeformIfSensitive(out.Error)
	return out
}

func sanitizeAgentForPersistence(agent types.AgentSpec) types.AgentSpec {
	out := cloneAgentSpec(agent)
	out.MCPServers = sanitizeMCPBindingsForPersistence(out.MCPServers)
	return out
}

func sanitizeMCPBindingsForPersistence(bindings []types.MCPServerBinding) []types.MCPServerBinding {
	if len(bindings) == 0 {
		return nil
	}
	out := cloneMCPServerBindings(bindings)
	for i := range out {
		for key, value := range out[i].Env {
			if isVaultRef(value) {
				continue
			}
			if isSensitiveEnvKey(key) || looksLikeSecretValue(value) {
				out[i].Env[key] = workerProcessRedactedValue
			}
		}
	}
	return out
}

func redactFreeformIfSensitive(value string) string {
	if looksLikeSecretValue(value) {
		return workerProcessRedactedValue
	}
	return value
}

func isVaultRef(value string) bool {
	return strings.HasPrefix(strings.TrimSpace(value), "vault://")
}

func isSensitiveEnvKey(key string) bool {
	upper := strings.ToUpper(strings.TrimSpace(key))
	for _, marker := range []string{"TOKEN", "SECRET", "PASSWORD", "PASS", "KEY", "CREDENTIAL"} {
		if strings.Contains(upper, marker) {
			return true
		}
	}
	return false
}

func looksLikeSecretValue(value string) bool {
	text := strings.TrimSpace(value)
	if text == "" || isVaultRef(text) {
		return false
	}
	lower := strings.ToLower(text)
	if strings.Contains(lower, "raw-secret") || strings.Contains(lower, "secret-token") {
		return true
	}
	for _, prefix := range []string{"sk-", "sk-ant-", "AKIA"} {
		if strings.HasPrefix(text, prefix) && len(text) >= len(prefix)+12 {
			return true
		}
	}
	return false
}
