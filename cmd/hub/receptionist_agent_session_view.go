package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/session"
)

const targetAgentSessionLimit = 10

func parseAgentSessionsCommand(line string) (string, bool) {
	fields := strings.Fields(line)
	if len(fields) != 2 || strings.ToLower(fields[0]) != "/agent-sessions" {
		fmt.Println("Usage: /agent-sessions <agent>")
		return "", false
	}
	agentName := strings.TrimSpace(fields[1])
	if agentName == "" {
		fmt.Println("Usage: /agent-sessions <agent>")
		return "", false
	}
	return agentName, true
}

func (s *receptionistShell) renderAgentSessions(agentName string) string {
	if s.hub == nil || s.hub.SessionStore() == nil {
		return "Session store is not available for this receptionist.\n"
	}
	entries := s.agentSessionEntries(agentName)
	if len(entries) == 0 {
		return fmt.Sprintf("No recorded session state found for agent %s.\n", agentName)
	}
	current := s.hub.SessionStore().Current(agentName)
	smartest := s.hub.SessionStore().GetSmartest(agentName)

	var b strings.Builder
	b.WriteString(fmt.Sprintf("Agent %s session states (%d)\n", agentName, len(entries)))
	b.WriteString(fmt.Sprintf("session_count: %d/%d\n", len(entries), targetAgentSessionLimit))
	if len(entries) > targetAgentSessionLimit {
		b.WriteString("session_limit: over_target\n")
		b.WriteString(renderAgentSessionBudgetLine(entries, current, smartest))
	}
	b.WriteString("current_head: " + blankAs(current, "none") + "\n")
	if smartest != nil {
		score := s.hub.SessionStore().SmartestScoreForNode(smartest)
		b.WriteString(fmt.Sprintf("semantic_score_session: %s score=%d tokens=%d\n", smartest.ID, score.Score, smartest.State.TokensUsed))
		b.WriteString("selection_scope: " + session.SmartestSelectionScope + "\n")
		b.WriteString("selection_reason: " + score.Reason + "\n")
	}
	for _, entry := range entries {
		b.WriteString(s.renderAgentSessionEntry(entry, current, smartest))
	}
	return b.String()
}

type agentSessionEntry struct {
	id   string
	node *session.Node
}

func (s *receptionistShell) agentSessionEntries(agentName string) []agentSessionEntry {
	var entries []agentSessionEntry
	s.hub.SessionStore().ForEachNode(func(node *session.Node) {
		if node == nil || node.State == nil || node.State.AgentName != agentName {
			return
		}
		entries = append(entries, agentSessionEntry{id: node.ID, node: node})
	})
	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].node.CreatedAt.Before(entries[j].node.CreatedAt)
	})
	return entries
}

func (s *receptionistShell) renderAgentSessionEntry(entry agentSessionEntry, current string, smartest *session.Node) string {
	node := entry.node
	parts := []string{"session=" + entry.id}
	if entry.id == current {
		parts = append(parts, "current_head=true")
	}
	if smartest != nil && entry.id == smartest.ID {
		parts = append(parts, "semantic_score_candidate=true")
		parts = append(parts, fmt.Sprintf("semantic_score=%d", s.hub.SessionStore().SmartestScoreForNode(node).Score))
	}
	if node.CheckpointID != "" {
		parts = append(parts, "checkpoint="+node.CheckpointID)
	}
	parts = append(parts, sessionMemoryMountPartsWithState(s.hub.SessionStore(), node.CheckpointID, node.State)...)
	parts = append(parts, fmt.Sprintf("tokens=%d", node.State.TokensUsed))
	if node.State.ModelUsed != "" {
		parts = append(parts, "model="+node.State.ModelUsed)
	}
	parts = append(parts, fmt.Sprintf("success=%v", node.State.Success))
	parts = append(parts, "goal="+compactSessionGoal(node.State.Goal))
	return strings.Join(parts, " | ") + "\n"
}
