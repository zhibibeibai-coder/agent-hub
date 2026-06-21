package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/session"
)

func isSessionBuiltIn(lower string) bool {
	return strings.HasPrefix(lower, "/task-sessions ") ||
		strings.HasPrefix(lower, "/agent-sessions ") ||
		strings.HasPrefix(lower, "/fork-session ") ||
		strings.HasPrefix(lower, "/rollback-session ") ||
		strings.HasPrefix(lower, "/clone-smartest-session ") ||
		strings.HasPrefix(lower, "/fork-task-sessions ") ||
		strings.HasPrefix(lower, "/rollback-task-sessions ") ||
		strings.HasPrefix(lower, "/clone-task-smartest-sessions ")
}

func (s *receptionistShell) handleSessionBuiltIn(line, lower string) {
	switch {
	case strings.HasPrefix(lower, "/task-sessions "):
		id, ok := parseTaskOnlyCommand(line, "/task-sessions")
		if ok {
			fmt.Print(s.renderTaskSessions(id))
		}
	case strings.HasPrefix(lower, "/agent-sessions "):
		agentName, ok := parseAgentSessionsCommand(line)
		if ok {
			fmt.Print(s.renderAgentSessions(agentName))
		}
	case strings.HasPrefix(lower, "/fork-session "):
		id, nodeID, goal, ok := parseForkSessionCommand(line)
		if ok {
			s.forkTaskNodeSession(id, nodeID, goal)
		}
	case strings.HasPrefix(lower, "/rollback-session "):
		id, nodeID, ok := parseRollbackSessionCommand(line)
		if ok {
			s.rollbackTaskNodeSession(id, nodeID)
		}
	case strings.HasPrefix(lower, "/clone-smartest-session "):
		agentName, goal, ok := parseCloneSmartestSessionCommand(line)
		if ok {
			s.cloneSmartestSession(agentName, goal)
		}
	case strings.HasPrefix(lower, "/fork-task-sessions "):
		id, goal, ok := parseTaskSessionGoalCommand(line, "/fork-task-sessions")
		if ok {
			s.forkAllTaskSessions(id, goal)
		}
	case strings.HasPrefix(lower, "/rollback-task-sessions "):
		id, ok := parseTaskOnlyCommand(line, "/rollback-task-sessions")
		if ok {
			s.rollbackAllTaskSessions(id)
		}
	case strings.HasPrefix(lower, "/clone-task-smartest-sessions "):
		id, goal, ok := parseTaskSessionGoalCommand(line, "/clone-task-smartest-sessions")
		if ok {
			s.cloneTaskSmartestSessions(id, goal)
		}
	}
}

func parseTaskSessionGoalCommand(line, command string) (int, string, bool) {
	fields := strings.Fields(line)
	if len(fields) < 3 || strings.ToLower(fields[0]) != command {
		fmt.Printf("Usage: %s <task-id> <new goal>\n", command)
		return 0, "", false
	}
	id, ok := parseTaskID(fields[1], "")
	if !ok {
		return 0, "", false
	}
	goal := strings.TrimSpace(strings.Join(fields[2:], " "))
	if goal == "" {
		fmt.Printf("Usage: %s <task-id> <new goal>\n", command)
		return 0, "", false
	}
	return id, goal, true
}

func parseTaskOnlyCommand(line, command string) (int, bool) {
	fields := strings.Fields(line)
	if len(fields) != 2 || strings.ToLower(fields[0]) != command {
		fmt.Printf("Usage: %s <task-id>\n", command)
		return 0, false
	}
	return parseTaskID(fields[1], "")
}

func (s *receptionistShell) forkAllTaskSessions(taskID int, goal string) {
	entries, ok := s.taskSessionEntries(taskID)
	if !ok {
		return
	}
	cloned := 0
	fmt.Printf("Task #%d session tree fork requested.\n", taskID)
	for _, entry := range entries {
		cloneID, err := s.hub.SessionStore().CloneSession(entry.sessionID, goal)
		if err != nil {
			fmt.Printf("node %s: clone failed from %s: %v\n", entry.nodeID, entry.sessionID, err)
			continue
		}
		cloned++
		fmt.Printf("node %s: %s -> %s\n", entry.nodeID, entry.sessionID, cloneID)
	}
	fmt.Printf("cloned_sessions: %d\n", cloned)
	fmt.Printf("goal: %s\n", goal)
}

func (s *receptionistShell) rollbackAllTaskSessions(taskID int) {
	entries, ok := s.taskSessionEntries(taskID)
	if !ok {
		return
	}
	bestByAgent := bestTaskSessionByAgent(entries)
	agentNames := make([]string, 0, len(bestByAgent))
	for agentName := range bestByAgent {
		agentNames = append(agentNames, agentName)
	}
	sort.Strings(agentNames)
	restored := 0
	for _, agentName := range agentNames {
		entry := bestByAgent[agentName]
		if err := s.hub.SessionStore().Rollback(agentName, entry.sessionID); err != nil {
			fmt.Printf("node %s: rollback failed for %s to %s: %v\n", entry.nodeID, agentName, entry.sessionID, err)
			continue
		}
		restored++
		fmt.Printf("agent %s: restored to node %s session %s\n", agentName, entry.nodeID, entry.sessionID)
	}
	fmt.Printf("Task #%d session tree rollback complete.\n", taskID)
	fmt.Printf("restored_agents: %d\n", restored)
}

func (s *receptionistShell) cloneTaskSmartestSessions(taskID int, goal string) {
	entries, ok := s.taskSessionEntries(taskID)
	if !ok {
		return
	}
	agents := distinctTaskAgents(entries)
	cloned := 0
	fmt.Printf("Task #%d semantic-score participating sessions cloned.\n", taskID)
	fmt.Println("selection_scope: " + session.SmartestSelectionScope)
	for _, agentName := range agents {
		source := s.hub.SessionStore().GetSmartest(agentName)
		if source == nil {
			fmt.Printf("agent %s: no semantic-score session found\n", agentName)
			continue
		}
		score := s.hub.SessionStore().SmartestScoreForNode(source)
		cloneID, err := s.hub.SessionStore().CloneSession(source.ID, goal)
		if err != nil {
			fmt.Printf("agent %s: clone failed from %s: %v\n", agentName, source.ID, err)
			continue
		}
		cloned++
		fmt.Printf("agent %s: %s -> %s semantic_score=%d tokens=%d\n", agentName, source.ID, cloneID, score.Score, source.State.TokensUsed)
	}
	fmt.Printf("cloned_agents: %d\n", cloned)
	fmt.Printf("goal: %s\n", goal)
}

type taskSessionEntry struct {
	nodeID    string
	sessionID string
	node      *session.Node
}

func (s *receptionistShell) taskSessionEntries(taskID int) ([]taskSessionEntry, bool) {
	if s.hub == nil || s.hub.SessionStore() == nil {
		fmt.Println("Session store is not available for this receptionist.")
		return nil, false
	}
	task, ok := s.store.Focus(taskID)
	if !ok {
		fmt.Printf("Task #%d not found.\n", taskID)
		return nil, false
	}
	nodeIDs := make([]string, 0, len(task.NodeSessions))
	for nodeID, sessionID := range task.NodeSessions {
		if strings.TrimSpace(sessionID) != "" {
			nodeIDs = append(nodeIDs, nodeID)
		}
	}
	sort.Strings(nodeIDs)
	entries := make([]taskSessionEntry, 0, len(nodeIDs))
	for _, nodeID := range nodeIDs {
		sessionID := strings.TrimSpace(task.NodeSessions[nodeID])
		node := s.hub.SessionStore().GetNode(sessionID)
		if node == nil {
			fmt.Printf("Task #%d node %s refers to missing session %s.\n", taskID, nodeID, sessionID)
			continue
		}
		if node.State == nil {
			fmt.Printf("Task #%d node %s session %s has no recorded state.\n", taskID, nodeID, sessionID)
			continue
		}
		entries = append(entries, taskSessionEntry{nodeID: nodeID, sessionID: sessionID, node: node})
	}
	if len(entries) == 0 {
		fmt.Printf("Task #%d has no recorded node sessions.\n", taskID)
		return nil, false
	}
	return entries, true
}

func distinctTaskAgents(entries []taskSessionEntry) []string {
	seen := make(map[string]bool)
	agents := make([]string, 0, len(entries))
	for _, entry := range entries {
		agentName := strings.TrimSpace(entry.node.State.AgentName)
		if agentName == "" || seen[agentName] {
			continue
		}
		seen[agentName] = true
		agents = append(agents, agentName)
	}
	sort.Strings(agents)
	return agents
}

func bestTaskSessionByAgent(entries []taskSessionEntry) map[string]taskSessionEntry {
	best := make(map[string]taskSessionEntry)
	for _, entry := range entries {
		agentName := strings.TrimSpace(entry.node.State.AgentName)
		if agentName == "" {
			fmt.Printf("node %s: session %s has no agent identity\n", entry.nodeID, entry.sessionID)
			continue
		}
		current, ok := best[agentName]
		if !ok || entry.node.State.TokensUsed > current.node.State.TokensUsed {
			best[agentName] = entry
		}
	}
	return best
}
