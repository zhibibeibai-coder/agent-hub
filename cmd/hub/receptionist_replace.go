package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
)

func parseReplaceCommand(line string) (int, string, string, bool) {
	rest := strings.TrimSpace(strings.TrimPrefix(line, "/replace"))
	parts := strings.Fields(rest)
	if len(parts) < 3 {
		fmt.Println("Usage: /replace <task-id> <node-id> <replacement goal>")
		return 0, "", "", false
	}
	id, err := strconv.Atoi(parts[0])
	if err != nil {
		fmt.Printf("Invalid task id: %s\n", parts[0])
		return 0, "", "", false
	}
	replacement := strings.TrimSpace(strings.Join(parts[2:], " "))
	return id, parts[1], replacement, true
}

func (s *receptionistShell) replaceNode(id int, nodeID, replacementGoal string) {
	task, ok := s.store.Get(id)
	if !ok {
		fmt.Printf("Task #%d not found.\n", id)
		return
	}
	if task.Status == "completed" || task.Status == "rejected" {
		fmt.Printf("Task #%d is not replaceable from status %s.\n", id, task.Status)
		return
	}
	var applyErr error
	updated, _ := s.store.Update(id, func(task *workOrder) {
		applyErr = receptionistpolicy.ApplyNodeReplacement(task, nodeID, replacementGoal, "requested from task hall", time.Now())
	})
	if applyErr != nil {
		fmt.Printf("Task #%d replacement failed: %s\n", id, applyErr)
		return
	}
	fmt.Printf("Task #%d node %s replacement recorded (%s).\n", id, nodeID, latestReplacementStatus(updated))
}

func latestReplacementStatus(task *workOrder) string {
	if task == nil || len(task.NodeReplacements) == 0 {
		return "unknown"
	}
	return task.NodeReplacements[len(task.NodeReplacements)-1].Status
}
