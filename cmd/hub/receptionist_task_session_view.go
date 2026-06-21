package main

import (
	"fmt"
	"sort"
	"strings"
)

func (s *receptionistShell) renderTaskSessions(taskID int) string {
	if s.hub == nil || s.hub.SessionStore() == nil {
		return "Session store is not available for this receptionist.\n"
	}
	task, ok := s.store.Focus(taskID)
	if !ok {
		return fmt.Sprintf("Task #%d not found.\n", taskID)
	}

	nodeIDs := taskSessionViewNodeIDs(task)
	if len(nodeIDs) == 0 {
		return fmt.Sprintf("Task #%d has no recorded node sessions or checkpoints.\n", taskID)
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf("Task #%d session/checkpoint view\n", taskID))
	if task.SessionID != "" {
		b.WriteString("task_session: " + task.SessionID + "\n")
	}
	if task.BaselineCheckpointID != "" {
		b.WriteString("baseline_checkpoint: " + task.BaselineCheckpointID + "\n")
	}
	for _, nodeID := range nodeIDs {
		b.WriteString(s.renderTaskSessionNodeLine(task, nodeID))
	}
	return b.String()
}

func taskSessionViewNodeIDs(task *workOrder) []string {
	seen := make(map[string]bool)
	for nodeID, sessionID := range task.NodeSessions {
		if strings.TrimSpace(sessionID) != "" {
			seen[nodeID] = true
		}
	}
	for nodeID, checkpointID := range task.NodeCheckpoints {
		if strings.TrimSpace(checkpointID) != "" {
			seen[nodeID] = true
		}
	}
	for nodeID := range task.NodeRuns {
		seen[nodeID] = true
	}
	nodeIDs := make([]string, 0, len(seen))
	for nodeID := range seen {
		nodeIDs = append(nodeIDs, nodeID)
	}
	sort.Strings(nodeIDs)
	return nodeIDs
}

func (s *receptionistShell) renderTaskSessionNodeLine(task *workOrder, nodeID string) string {
	parts := []string{"node=" + nodeID}
	sessionID := strings.TrimSpace(task.NodeSessions[nodeID])
	if sessionID != "" {
		parts = append(parts, "session="+sessionID)
	}
	checkpointID := strings.TrimSpace(task.NodeCheckpoints[nodeID])
	if checkpointID != "" {
		parts = append(parts, "checkpoint="+checkpointID)
	}
	run, hasRun := task.NodeRuns[nodeID]
	if hasRun {
		parts = append(parts, "status="+run.Status)
		if run.Model != "" {
			parts = append(parts, "model="+run.Model)
		}
		if run.Tokens > 0 {
			parts = append(parts, fmt.Sprintf("tokens=%d", run.Tokens))
		}
	}
	if sessionID == "" {
		parts = append(parts, sessionMemoryMountParts(s.hub.SessionStore(), checkpointID)...)
		return strings.Join(parts, " | ") + "\n"
	}
	node := s.hub.SessionStore().GetNode(sessionID)
	if node == nil || node.State == nil {
		parts = append(parts, sessionMemoryMountParts(s.hub.SessionStore(), checkpointID)...)
		parts = append(parts, "session_state=missing")
		return strings.Join(parts, " | ") + "\n"
	}
	parts = append(parts, sessionMemoryMountPartsWithState(s.hub.SessionStore(), checkpointID, node.State)...)
	parts = append(parts, "agent="+node.State.AgentName)
	parts = append(parts, "head="+s.hub.SessionStore().Current(node.State.AgentName))
	parts = append(parts, "goal="+compactSessionGoal(node.State.Goal))
	if !hasRun {
		if node.State.ModelUsed != "" {
			parts = append(parts, "model="+node.State.ModelUsed)
		}
		if node.State.TokensUsed > 0 {
			parts = append(parts, fmt.Sprintf("tokens=%d", node.State.TokensUsed))
		}
	}
	return strings.Join(parts, " | ") + "\n"
}

func compactSessionGoal(goal string) string {
	goal = strings.ReplaceAll(goal, "|", "/")
	goal = strings.Join(strings.Fields(goal), " ")
	if len(goal) <= 80 {
		return goal
	}
	return goal[:77] + "..."
}
