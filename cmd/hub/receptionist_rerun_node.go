package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

func parseRerunNodeCommand(line string) (int, string, bool) {
	rest := strings.TrimSpace(strings.TrimPrefix(line, "/rerun-node"))
	parts := strings.Fields(rest)
	if len(parts) != 2 {
		fmt.Println("Usage: /rerun-node <task-id> <node-id>")
		return 0, "", false
	}
	id, err := strconv.Atoi(parts[0])
	if err != nil {
		fmt.Printf("Invalid task id: %s\n", parts[0])
		return 0, "", false
	}
	return id, parts[1], true
}

func (s *receptionistShell) rerunReplacementNode(id int, nodeID string) {
	if s.runner == nil {
		fmt.Println("Targeted replacement rerun is unavailable: runner is not configured.")
		return
	}
	if err := s.runner.RunReplacementNode(context.Background(), id, nodeID); err != nil {
		fmt.Printf("Task #%d node %s targeted rerun failed: %s\n", id, nodeID, err)
		return
	}
	fmt.Printf("Task #%d node %s targeted replacement rerun completed.\n", id, nodeID)
}
