package orchestrator

import (
	"github.com/zhibibeibai-coder/agent-hub/internal/tokenpolicy"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type TokenPolicyDecider interface {
	Decide(tokenpolicy.Input) types.TokenPolicyDecision
}

func NewDefaultTokenPolicy() TokenPolicyDecider {
	policy := tokenpolicy.New()
	return policy
}

func (e *DAGEngine) decideTokenPolicy(node *types.Node, configuredModel string) types.TokenPolicyDecision {
	policy := e.currentTokenPolicy()
	if policy == nil || node == nil {
		return types.TokenPolicyDecision{}
	}
	return policy.Decide(tokenpolicy.Input{
		Role:            node.Task.Agent.Role,
		ConfiguredModel: configuredModel,
		History:         e.tokenPolicyHistory(),
		Feedback:        e.tokenPolicyFeedback(),
	})
}

func (e *DAGEngine) currentTokenPolicy() TokenPolicyDecider {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.tokenPolicy
}

func (e *DAGEngine) tokenPolicyHistory() []tokenpolicy.RunMetric {
	if e.sessions == nil {
		return nil
	}
	checkpoints := e.sessions.ListCheckpoints()
	history := make([]tokenpolicy.RunMetric, 0, len(checkpoints))
	for _, cp := range checkpoints {
		if cp == nil || cp.ModelUsed == "" {
			continue
		}
		history = append(history, tokenpolicy.RunMetric{
			Role:           cp.AgentName,
			Model:          cp.ModelUsed,
			Success:        cp.Success,
			Degraded:       cp.Degraded,
			Tokens:         cp.TokensUsed,
			DurationMillis: cp.DurationMillis,
		})
	}
	return history
}

func (e *DAGEngine) tokenPolicyFeedback() []tokenpolicy.UserFeedback {
	if e.sessions == nil {
		return nil
	}
	feedback := e.sessions.ListTokenFeedback()
	out := make([]tokenpolicy.UserFeedback, 0, len(feedback))
	for _, item := range feedback {
		out = append(out, item.ToTokenPolicyFeedback())
	}
	return out
}
