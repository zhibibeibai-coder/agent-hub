package main

import (
	"fmt"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/session"
)

func parseForkSessionCommand(line string) (int, string, string, bool) {
	fields := strings.Fields(line)
	if len(fields) < 4 || strings.ToLower(fields[0]) != "/fork-session" {
		fmt.Println("Usage: /fork-session <task-id> <node> <new goal>")
		return 0, "", "", false
	}
	id, ok := parseTaskID(fields[1], "")
	if !ok {
		return 0, "", "", false
	}
	nodeID := strings.TrimSpace(fields[2])
	goal := strings.TrimSpace(strings.Join(fields[3:], " "))
	if nodeID == "" || goal == "" {
		fmt.Println("Usage: /fork-session <task-id> <node> <new goal>")
		return 0, "", "", false
	}
	return id, nodeID, goal, true
}

func (s *receptionistShell) forkTaskNodeSession(taskID int, nodeID, goal string) {
	sourceSessionID, _, ok := s.taskNodeSession(taskID, nodeID)
	if !ok {
		return
	}
	cloneID, err := s.hub.SessionStore().CloneSession(sourceSessionID, goal)
	if err != nil {
		fmt.Printf("Could not clone node session %s: %v\n", sourceSessionID, err)
		return
	}
	fmt.Printf("Task #%d node %s session cloned.\n", taskID, nodeID)
	fmt.Printf("source_session: %s\n", sourceSessionID)
	fmt.Printf("new_session: %s\n", cloneID)
	fmt.Printf("goal: %s\n", goal)
}

func parseRollbackSessionCommand(line string) (int, string, bool) {
	fields := strings.Fields(line)
	if len(fields) != 3 || strings.ToLower(fields[0]) != "/rollback-session" {
		fmt.Println("Usage: /rollback-session <task-id> <node>")
		return 0, "", false
	}
	id, ok := parseTaskID(fields[1], "")
	if !ok {
		return 0, "", false
	}
	nodeID := strings.TrimSpace(fields[2])
	if nodeID == "" {
		fmt.Println("Usage: /rollback-session <task-id> <node>")
		return 0, "", false
	}
	return id, nodeID, true
}

func (s *receptionistShell) rollbackTaskNodeSession(taskID int, nodeID string) {
	targetSessionID, node, ok := s.taskNodeSession(taskID, nodeID)
	if !ok {
		return
	}
	agentName := strings.TrimSpace(node.State.AgentName)
	if agentName == "" {
		fmt.Printf("Task #%d node %s session %s has no agent identity to roll back.\n", taskID, nodeID, targetSessionID)
		return
	}
	if err := s.hub.SessionStore().Rollback(agentName, targetSessionID); err != nil {
		fmt.Printf("Could not roll back %s to session %s: %v\n", agentName, targetSessionID, err)
		return
	}
	fmt.Printf("Task #%d node %s session restored.\n", taskID, nodeID)
	fmt.Printf("agent: %s\n", agentName)
	fmt.Printf("target_session: %s\n", targetSessionID)
}

func parseCloneSmartestSessionCommand(line string) (string, string, bool) {
	fields := strings.Fields(line)
	if len(fields) < 3 || strings.ToLower(fields[0]) != "/clone-smartest-session" {
		fmt.Println("Usage: /clone-smartest-session <agent> <new goal>")
		return "", "", false
	}
	agentName := strings.TrimSpace(fields[1])
	goal := strings.TrimSpace(strings.Join(fields[2:], " "))
	if agentName == "" || goal == "" {
		fmt.Println("Usage: /clone-smartest-session <agent> <new goal>")
		return "", "", false
	}
	return agentName, goal, true
}

func (s *receptionistShell) cloneSmartestSession(agentName, goal string) {
	if s.hub == nil || s.hub.SessionStore() == nil {
		fmt.Println("Session store is not available for this receptionist.")
		return
	}
	source := s.hub.SessionStore().GetSmartest(agentName)
	if source == nil {
		fmt.Printf("No recorded session state found for agent %s.\n", agentName)
		return
	}
	cloneID, err := s.hub.SessionStore().CloneSession(source.ID, goal)
	if err != nil {
		fmt.Printf("Could not clone semantic-score session %s: %v\n", source.ID, err)
		return
	}
	score := s.hub.SessionStore().SmartestScoreForNode(source)
	fmt.Printf("Semantic-score %s session cloned.\n", agentName)
	fmt.Printf("source_session: %s\n", source.ID)
	fmt.Printf("new_session: %s\n", cloneID)
	fmt.Printf("semantic_score: %d\n", score.Score)
	fmt.Printf("selection_reason: %s\n", score.Reason)
	fmt.Printf("tokens: %d\n", source.State.TokensUsed)
	fmt.Println("selection_scope: " + session.SmartestSelectionScope)
	fmt.Printf("goal: %s\n", goal)
}

func (s *receptionistShell) taskNodeSession(taskID int, nodeID string) (string, *session.Node, bool) {
	if s.hub == nil || s.hub.SessionStore() == nil {
		fmt.Println("Session store is not available for this receptionist.")
		return "", nil, false
	}
	task, ok := s.store.Focus(taskID)
	if !ok {
		fmt.Printf("Task #%d not found.\n", taskID)
		return "", nil, false
	}
	sessionID := strings.TrimSpace(task.NodeSessions[nodeID])
	if sessionID == "" {
		fmt.Printf("Task #%d has no recorded session for node %s.\n", taskID, nodeID)
		return "", nil, false
	}
	node := s.hub.SessionStore().GetNode(sessionID)
	if node == nil {
		fmt.Printf("Task #%d node %s refers to missing session %s.\n", taskID, nodeID, sessionID)
		return "", nil, false
	}
	if node.State == nil {
		fmt.Printf("Task #%d node %s session %s has no recorded state.\n", taskID, nodeID, sessionID)
		return "", nil, false
	}
	return sessionID, node, true
}
