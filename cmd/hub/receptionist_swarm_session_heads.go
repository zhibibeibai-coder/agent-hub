package main

import (
	"fmt"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/session"
)

type swarmSessionHeadStats struct {
	candidates       int
	headOnCandidate  int
	headDrifted      int
	missingHeadState int
}

func (s *receptionistShell) renderSwarmSessionHeadsLine() string {
	if s.hub == nil || s.hub.SessionStore() == nil {
		return "session_heads=unavailable\n"
	}
	stats := summarizeSwarmSessionHeads(s.hub.SessionStore())
	return fmt.Sprintf(
		"session_heads=%d | semantic_score_candidates=%d | head_on_semantic_score=%d | head_drifted_from_semantic_score=%d | missing_head_state=%d | scope=%s\n",
		stats.candidates,
		stats.candidates,
		stats.headOnCandidate,
		stats.headDrifted,
		stats.missingHeadState,
		session.SmartestSelectionScope,
	)
}

func summarizeSwarmSessionHeads(store *session.Store) swarmSessionHeadStats {
	if store == nil {
		return swarmSessionHeadStats{}
	}
	hasCandidate := make(map[string]bool)
	store.ForEachNode(func(node *session.Node) {
		if node == nil || node.State == nil {
			return
		}
		agent := strings.TrimSpace(node.State.AgentName)
		if agent == "" {
			return
		}
		hasCandidate[agent] = true
	})

	stats := swarmSessionHeadStats{candidates: len(hasCandidate)}
	for agent := range hasCandidate {
		headID := store.Current(agent)
		head := store.GetNode(headID)
		if head == nil || head.State == nil {
			stats.missingHeadState++
			continue
		}
		candidate := store.GetSmartest(agent)
		if candidate != nil && head.ID == candidate.ID {
			stats.headOnCandidate++
		} else {
			stats.headDrifted++
		}
	}
	return stats
}
