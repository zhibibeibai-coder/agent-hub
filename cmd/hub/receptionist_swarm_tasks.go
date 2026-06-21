package main

import (
	"fmt"
	"time"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
)

func (s *receptionistShell) renderSwarmTasksLine() string {
	if s.store == nil {
		return "tasks=unavailable\n"
	}
	status := receptionistpolicy.BuildWorkOrderStatus(s.store.Snapshot(), time.Now())
	return fmt.Sprintf(
		"tasks=%d | queued=%d | running=%d | waiting=%d | failed=%d | completed=%d | interrupted=%d\n",
		status.Total,
		status.Queued,
		status.Running,
		status.Waiting,
		status.Failed,
		status.Completed,
		status.Interrupted,
	)
}
