package coordinator

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

// 鈹€鈹€鈹€ Self-Review Decision 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

// Decision is the Coordinator's autonomous verdict about what to do next.
type Decision string

const (
	DecideContinue     Decision = "CONTINUE"      // proceed to next stage
	DecideForkRetry    Decision = "FORK_RETRY"    // fork from best snapshot, retry current stage
	DecideRollback     Decision = "ROLLBACK"      // rollback to previous stage's smart snapshot, redo from there
	DecideCloneRestart Decision = "CLONE_RESTART" // clone smartest snapshot, radically different approach
	DecideGiveUp       Decision = "GIVE_UP"       // nothing worked 鈥?accept best available output
)

// ReviewInput is what the Coordinator inspects before deciding.
type ReviewInput struct {
	CurrentStage     string
	Goal             string
	GatePassed       bool
	GateScore        int
	GateThreshold    int
	FailedAttempts   int // consecutive failures on this stage
	TotalAttempts    int
	MaxRetries       int
	SessionStore     *session.Store // the full session tree
	StageAccumulator string         // accumulated output from previous stages
}

// ReviewOutput is the Coordinator's decision and instructions.
type ReviewOutput struct {
	Decision      Decision
	Reason        string // human-readable explanation
	ForkFromID    string // session ID to fork from (for FORK_RETRY/ROLLBACK/CLONE)
	RevisedPrompt string // new prompt if the approach should change
	RevisedGoal   string // new goal if CLONE_RESTART
}

// 鈹€鈹€鈹€ Coordinator Self-Review 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

// SelfReview inspects the session tree and gate results, then autonomously
// decides the next action. This is the "brain" actively managing session states.
func (c *DefaultCoordinator) SelfReview(ctx context.Context, input ReviewInput) ReviewOutput {
	// Rule 1: Gate passed 鈫?CONTINUE
	if input.GatePassed {
		return ReviewOutput{
			Decision: DecideContinue,
			Reason:   fmt.Sprintf("gate passed (score %d >= %d)", input.GateScore, input.GateThreshold),
		}
	}

	// Rule 2: Early failure with smart snapshot available 鈫?FORK_RETRY
	// Don't waste time if there's a known-good state to fork from
	if input.FailedAttempts <= 3 && input.SessionStore != nil {
		smart := input.SessionStore.GetSmartest(input.CurrentStage)
		if smart != nil && smart.HasSnapshot() {
			return ReviewOutput{
				Decision:   DecideForkRetry,
				ForkFromID: smart.ID,
				Reason: fmt.Sprintf("stage %s failed %d times, forking from smart snapshot %s (%d tokens)",
					input.CurrentStage, input.FailedAttempts, smart.ID, smart.State.TokensUsed),
				RevisedPrompt: fmt.Sprintf(
					"The previous attempt scored %d/100. Improve: focus on clarity, add more specific data, ensure all criteria are met. Previous output was too weak on completeness.",
					input.GateScore),
			}
		}
	}

	// Rule 3: Repeated failures (3+) 鈫?find previous stage's smart snapshot 鈫?ROLLBACK
	if input.FailedAttempts > 3 && input.SessionStore != nil {
		// Walk the tree to find a smart snapshot from any stage
		var best *session.Node
		input.SessionStore.ForEachNode(func(n *session.Node) {
			if !n.HasSnapshot() {
				return
			}
			for _, t := range n.Tags {
				if t == "smart" {
					if best == nil || n.State.TokensUsed > best.State.TokensUsed {
						best = n
					}
				}
			}
		})
		if best != nil {
			return ReviewOutput{
				Decision:   DecideRollback,
				ForkFromID: best.ID,
				Reason: fmt.Sprintf("stage %s failed %d times, rolling back to smart snapshot %s (agent: %s, %d tokens)",
					input.CurrentStage, input.FailedAttempts, best.ID, best.State.AgentName, best.State.TokensUsed),
				RevisedPrompt: fmt.Sprintf(
					"The approach used so far isn't passing quality gates. Try a completely different angle. What alternative methodologies, datasets, or perspectives could address this? Be creative and divergent.\n\nOriginal goal: %s",
					input.Goal),
			}
		}
	}

	// Rule 4: Exhausted retries + smartest snapshot available 鈫?CLONE_RESTART
	if input.FailedAttempts >= input.MaxRetries && input.SessionStore != nil {
		smart := input.SessionStore.GetSmartest("researcher")
		if smart == nil {
			smart = input.SessionStore.GetSmartest("synthesizer")
		}
		if smart != nil && smart.HasSnapshot() {
			revisedGoal := fmt.Sprintf("%s (revised approach 鈥?avoid previous pitfalls: gate score was %d/%d)",
				input.Goal, input.GateScore, input.GateThreshold)
			return ReviewOutput{
				Decision:    DecideCloneRestart,
				ForkFromID:  smart.ID,
				RevisedGoal: revisedGoal,
				Reason: fmt.Sprintf("exhausted %d retries on %s, cloning smart snapshot %s with revised goal",
					input.MaxRetries, input.CurrentStage, smart.ID),
			}
		}
	}

	// Rule 5: Nothing actionable 鈫?GIVE_UP with best-effort output
	return ReviewOutput{
		Decision: DecideGiveUp,
		Reason:   fmt.Sprintf("stage %s failed %d times, no actionable session snapshots found 鈥?accepting best available", input.CurrentStage, input.FailedAttempts),
	}
}

// 鈹€鈹€鈹€ LLM-Assisted Self-Review (optional, for complex decisions) 鈹€鈹€鈹€鈹€鈹€鈹€鈹€

// SelfReviewLLM uses an LLM to make a nuanced decision when the rule-based
// approach is ambiguous. This is called for CLOSE cases where the score is
// near the threshold or when the session tree is too complex for simple rules.
func (c *DefaultCoordinator) SelfReviewLLM(ctx context.Context, input ReviewInput) ReviewOutput {
	// Build the review prompt
	reviewPrompt := fmt.Sprintf(`You are a Coordinator agent managing a multi-agent pipeline. You must decide what to do next.

=== CURRENT STATE ===
Stage: %s
Goal: %s
Gate score: %d/100 (threshold: %d)
Consecutive failures: %d
Total attempts: %d / %d max

=== SESSION TREE ===
%s

=== ACCUMULATED OUTPUT ===
%s

=== DECISION OPTIONS ===
CONTINUE 鈥?proceed to next stage (only if gate passed)
FORK_RETRY 鈥?fork from best snapshot, retry same stage with improvements
ROLLBACK 鈥?roll back to a previous stage's smart snapshot, redo from there
CLONE_RESTART 鈥?clone the smartest snapshot, try a radically different approach
GIVE_UP 鈥?accept current best output

Based on the session tree and gate results, which decision do you recommend?
Reply with just one word: CONTINUE, FORK_RETRY, ROLLBACK, CLONE_RESTART, or GIVE_UP.`,
		input.CurrentStage, input.Goal, input.GateScore, input.GateThreshold,
		input.FailedAttempts, input.TotalAttempts, input.MaxRetries,
		input.SessionStore.TreeString(),
		truncateForReview(input.StageAccumulator, 2000))

	messages := []types.Message{
		{Role: "system", Content: "You are a decisive Coordinator. Choose ONE action. Reply with only the decision word."},
		{Role: "user", Content: reviewPrompt},
	}

	req := types.LLMRequest{
		Model: "", Messages: messages, MaxTokens: 64, Temperature: 0.1,
	}

	resp, err := c.client.Chat(ctx, llm.RoutePrimary, req)
	if err != nil {
		log.Printf("[coordinator] LLM self-review failed: %v 鈥?falling back to rules", err)
		return c.SelfReview(ctx, input)
	}

	text := strings.TrimSpace(strings.ToUpper(resp.Content))
	var decision Decision
	switch {
	case strings.Contains(text, "CONTINUE"):
		decision = DecideContinue
	case strings.Contains(text, "FORK"):
		decision = DecideForkRetry
	case strings.Contains(text, "ROLLBACK"):
		decision = DecideRollback
	case strings.Contains(text, "CLONE"):
		decision = DecideCloneRestart
	default:
		decision = DecideGiveUp
	}

	return ReviewOutput{
		Decision: decision,
		Reason:   fmt.Sprintf("LLM decided: %s (raw: %s)", decision, truncateForReview(resp.Content, 100)),
	}
}

func truncateForReview(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
