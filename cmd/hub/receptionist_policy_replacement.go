package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
)

func parseAcceptPolicyReplacementCommand(line string) (int, string, string, bool) {
	return parsePolicyReplacementCommand(line, "/accept-policy-replacement")
}

func parseAcceptAndRerunPolicyReplacementCommand(line string) (int, string, string, bool) {
	return parsePolicyReplacementCommand(line, "/accept-and-rerun-policy-replacement")
}

func parsePolicyReplacementCommand(line, command string) (int, string, string, bool) {
	fields := strings.Fields(line)
	if len(fields) < 4 || strings.ToLower(fields[0]) != command {
		fmt.Printf("Usage: %s <task-id> <node-id> <replacement goal>\n", command)
		return 0, "", "", false
	}
	id, err := strconv.Atoi(fields[1])
	if err != nil {
		fmt.Printf("Invalid task id: %s\n", fields[1])
		return 0, "", "", false
	}
	nodeID := strings.TrimSpace(fields[2])
	goal := strings.TrimSpace(strings.Join(fields[3:], " "))
	if nodeID == "" || goal == "" {
		fmt.Printf("Usage: %s <task-id> <node-id> <replacement goal>\n", command)
		return 0, "", "", false
	}
	return id, nodeID, goal, true
}

func (s *receptionistShell) acceptPolicyReplacement(id int, nodeID, replacementGoal string) {
	s.acceptPolicyReplacementIntent(id, nodeID, replacementGoal)
}

func (s *receptionistShell) acceptPolicyReplacementIntent(id int, nodeID, replacementGoal string) bool {
	var applyErr error
	updated, ok := s.store.Update(id, func(task *workOrder) {
		applyErr = receptionistpolicy.AcceptPolicyReplacementSuggestion(task, nodeID, replacementGoal, time.Now())
	})
	if !ok {
		fmt.Printf("Task #%d not found.\n", id)
		return false
	}
	if applyErr != nil {
		fmt.Printf("Task #%d policy replacement failed: %s\n", id, applyErr)
		return false
	}
	fmt.Printf("Task #%d node %s policy replacement accepted (%s).\n", id, nodeID, latestReplacementStatus(updated))
	return true
}

func (s *receptionistShell) acceptAndRerunPolicyReplacement(id int, nodeID, replacementGoal string) {
	if !s.acceptPolicyReplacementIntent(id, nodeID, replacementGoal) {
		return
	}
	if s.runner == nil {
		fmt.Println("Targeted replacement rerun is unavailable: runner is not configured.")
		return
	}
	if err := s.runner.RunReplacementNode(context.Background(), id, nodeID); err != nil {
		fmt.Printf("Task #%d node %s policy replacement rerun failed: %s\n", id, nodeID, err)
		return
	}
	fmt.Printf("Task #%d node %s policy replacement accepted and rerun completed.\n", id, nodeID)
}
