package session

import (
	"fmt"
	"math"
	"strings"
)

const SmartestSelectionScope = "local_semantic_scorer_v1"

type SmartestScore struct {
	SessionID    string `json:"session_id,omitempty"`
	CheckpointID string `json:"checkpoint_id,omitempty"`
	AgentName    string `json:"agent_name"`
	Model        string `json:"model,omitempty"`
	Score        int    `json:"score"`
	Reason       string `json:"reason"`
}

func (s *Store) SmartestScoreForNode(node *Node) SmartestScore {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.smartestScoreForNodeLocked(node)
}

func (s *Store) SmartestScoreForCheckpoint(cp *Checkpoint) SmartestScore {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.smartestScoreForCheckpointLocked(cp)
}

func (s *Store) smartestScoreForNodeLocked(node *Node) SmartestScore {
	if node == nil || node.State == nil {
		return SmartestScore{Score: math.MinInt, Reason: "missing state"}
	}
	score := scoreFromState(node.State, s.feedbackFor(node.State.AgentName, node.State.ModelUsed))
	reason := score.reason
	if node.CheckpointID != "" {
		if cp := s.checkpoints[node.CheckpointID]; cp != nil {
			checkpointScore := s.scoreCheckpointEvidenceLocked(cp)
			score.value += checkpointScore.value
			reason = joinScoreReasons(reason, checkpointScore.reason)
		}
	}
	return SmartestScore{
		SessionID:    node.ID,
		CheckpointID: node.CheckpointID,
		AgentName:    node.State.AgentName,
		Model:        node.State.ModelUsed,
		Score:        score.value,
		Reason:       reason,
	}
}

func (s *Store) smartestScoreForCheckpointLocked(cp *Checkpoint) SmartestScore {
	if cp == nil {
		return SmartestScore{Score: math.MinInt, Reason: "missing checkpoint"}
	}
	score := scoreFromCheckpoint(cp, s.feedbackFor(cp.AgentName, cp.ModelUsed))
	return SmartestScore{
		CheckpointID: cp.ID,
		SessionID:    cp.SessionID,
		AgentName:    cp.AgentName,
		Model:        cp.ModelUsed,
		Score:        score.value,
		Reason:       score.reason,
	}
}

func (s *Store) scoreCheckpointEvidenceLocked(cp *Checkpoint) scoreParts {
	score := scoreParts{}
	if len(cp.TaskResults) > 0 {
		score.add(minInt(len(cp.TaskResults), 5)*250, fmt.Sprintf("task_results=%d", len(cp.TaskResults)))
	}
	if len(cp.ArtifactRefs) > 0 {
		score.add(minInt(len(cp.ArtifactRefs), 5)*300, fmt.Sprintf("artifact_refs=%d", len(cp.ArtifactRefs)))
	}
	if fit := goalFitScore(cp.Goal, checkpointEvidenceText(cp)); fit > 0 {
		score.add(fit*180, fmt.Sprintf("goal_fit=%d", fit))
	}
	if len(cp.MemoryIDs) > 0 {
		score.add(minInt(len(cp.MemoryIDs), 5)*100, fmt.Sprintf("memory_refs=%d", len(cp.MemoryIDs)))
	}
	if len(cp.ParentCheckpointIDs) > 0 {
		score.add(minInt(len(cp.ParentCheckpointIDs), 6)*50, fmt.Sprintf("lineage_refs=%d", len(cp.ParentCheckpointIDs)))
	}
	if len(cp.MemoryProposals) > 0 {
		approved := 0
		for _, proposal := range cp.MemoryProposals {
			if proposal.Approved {
				approved++
			}
		}
		if approved > 0 {
			score.add(minInt(approved, 5)*120, fmt.Sprintf("approved_memory=%d", approved))
		}
	}
	if cp.Degraded {
		score.add(-1200, "degraded")
	}
	return score
}

func scoreFromState(state *State, feedback int) scoreParts {
	score := scoreParts{}
	if state.Success {
		score.add(10000, "success")
	} else {
		score.add(-10000, "failed")
	}
	if feedback != 0 {
		score.add(feedback, fmt.Sprintf("feedback=%d", feedback))
	}
	score.add(tokenScore(state.TokensUsed), fmt.Sprintf("tokens=%d", state.TokensUsed))
	if state.Duration > 0 {
		score.add(-durationPenalty(state.Duration.Milliseconds()), fmt.Sprintf("duration_ms=%d", state.Duration.Milliseconds()))
	}
	if len(state.TaskResults) > 0 {
		score.add(minInt(len(state.TaskResults), 5)*250, fmt.Sprintf("task_results=%d", len(state.TaskResults)))
	}
	if fit := goalFitScore(state.Goal, stateEvidenceText(state)); fit > 0 {
		score.add(fit*180, fmt.Sprintf("goal_fit=%d", fit))
	}
	if len(state.MemoryIDs) > 0 {
		score.add(minInt(len(state.MemoryIDs), 5)*100, fmt.Sprintf("memory_refs=%d", len(state.MemoryIDs)))
	}
	return score
}

func scoreFromCheckpoint(cp *Checkpoint, feedback int) scoreParts {
	score := scoreParts{}
	if cp.Success {
		score.add(10000, "success")
	} else {
		score.add(-10000, "failed")
	}
	if feedback != 0 {
		score.add(feedback, fmt.Sprintf("feedback=%d", feedback))
	}
	score.add(tokenScore(cp.TokensUsed), fmt.Sprintf("tokens=%d", cp.TokensUsed))
	if cp.DurationMillis > 0 {
		score.add(-durationPenalty(cp.DurationMillis), fmt.Sprintf("duration_ms=%d", cp.DurationMillis))
	}
	if len(cp.TaskResults) > 0 {
		score.add(minInt(len(cp.TaskResults), 5)*250, fmt.Sprintf("task_results=%d", len(cp.TaskResults)))
	}
	if len(cp.ArtifactRefs) > 0 {
		score.add(minInt(len(cp.ArtifactRefs), 5)*300, fmt.Sprintf("artifact_refs=%d", len(cp.ArtifactRefs)))
	}
	if fit := goalFitScore(cp.Goal, checkpointEvidenceText(cp)); fit > 0 {
		score.add(fit*180, fmt.Sprintf("goal_fit=%d", fit))
	}
	if cp.Degraded {
		score.add(-1200, "degraded")
	}
	if len(cp.MemoryIDs) > 0 {
		score.add(minInt(len(cp.MemoryIDs), 5)*100, fmt.Sprintf("memory_refs=%d", len(cp.MemoryIDs)))
	}
	if len(cp.ParentCheckpointIDs) > 0 {
		score.add(minInt(len(cp.ParentCheckpointIDs), 6)*50, fmt.Sprintf("lineage_refs=%d", len(cp.ParentCheckpointIDs)))
	}
	if len(cp.MemoryProposals) > 0 {
		approved := 0
		for _, proposal := range cp.MemoryProposals {
			if proposal.Approved {
				approved++
			}
		}
		if approved > 0 {
			score.add(minInt(approved, 5)*120, fmt.Sprintf("approved_memory=%d", approved))
		}
	}
	return score
}

func (s *Store) feedbackFor(role, model string) int {
	total := 0
	for _, feedback := range s.tokenFeedback {
		if strings.TrimSpace(feedback.Role) != role || strings.TrimSpace(feedback.Model) != model {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(feedback.Sentiment)) {
		case "positive":
			total += 2000
		case "negative":
			total -= 4000
		}
	}
	return total
}

type scoreParts struct {
	value  int
	reason string
}

func (s *scoreParts) add(value int, reason string) {
	s.value += value
	s.reason = joinScoreReasons(s.reason, reason)
}

func tokenScore(tokens int) int {
	if tokens <= 0 {
		return 0
	}
	return minInt(tokens/10, 1000)
}

func durationPenalty(ms int64) int {
	if ms <= 0 {
		return 0
	}
	return minInt(int(ms/1000), 500)
}

func joinScoreReasons(parts ...string) string {
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return strings.Join(out, "; ")
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
