package orchestrator

import (
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func (e *DAGEngine) policyInputCheckpointID(node *types.Node, runCtx *phase1RunContext, decision types.TokenPolicyDecision) string {
	fallback := ""
	if runCtx != nil {
		fallback = runCtx.baselineCheckpointID
	}
	if e.sessions == nil || node == nil || decision.CheckpointPreference != "reuse_successful_role_checkpoint" {
		return fallback
	}

	model := strings.TrimSpace(decision.ModelOverride)
	if model == "" {
		model = strings.TrimSpace(node.Task.Agent.Model)
	}
	checkpoint := bestReusableRoleCheckpoint(e.sessions.ListCheckpoints(), node.Task.Agent.Role, model)
	if checkpoint == nil {
		return fallback
	}
	return checkpoint.ID
}

func bestReusableRoleCheckpoint(checkpoints []*session.Checkpoint, role, model string) *session.Checkpoint {
	role = strings.TrimSpace(role)
	model = strings.TrimSpace(model)
	var best *session.Checkpoint
	for _, checkpoint := range checkpoints {
		if checkpoint == nil ||
			!checkpoint.Success ||
			checkpoint.Degraded ||
			strings.TrimSpace(checkpoint.AgentName) != role ||
			strings.TrimSpace(checkpoint.ModelUsed) != model ||
			strings.TrimSpace(checkpoint.WorkspaceSnapshotRef) == "" {
			continue
		}
		if best == nil ||
			checkpoint.TokensUsed < best.TokensUsed ||
			(checkpoint.TokensUsed == best.TokensUsed && checkpoint.CreatedAt.After(best.CreatedAt)) {
			best = checkpoint
		}
	}
	return best
}
