package main

import (
	"context"
	"fmt"
)

func (s *receptionistShell) rerunReplacementBranch(id int, nodeID string) {
	if s.runner == nil {
		fmt.Println("Targeted replacement branch rerun is unavailable: runner is not configured.")
		return
	}
	if err := s.runner.RunReplacementSubgraph(context.Background(), id, nodeID); err != nil {
		fmt.Printf("Task #%d node %s replacement branch rerun failed: %s\n", id, nodeID, err)
		return
	}
	fmt.Printf("Task #%d node %s replacement branch rerun completed.\n", id, nodeID)
}
