package receptionist

type WorkOrderDaemonQueue struct {
	Queued                  int    `json:"queued"`
	Runnable                int    `json:"runnable"`
	ApprovalBlocked         int    `json:"approval_blocked"`
	StaleRunningRecoverable int    `json:"stale_running_recoverable"`
	FreshRunningActive      int    `json:"fresh_running_active"`
	ResumeAttempts          int    `json:"resume_attempts"`
	Scope                   string `json:"scope"`
}

func cloneWorkOrderDaemonQueue(queue *WorkOrderDaemonQueue) *WorkOrderDaemonQueue {
	if queue == nil {
		return nil
	}
	cloned := *queue
	return &cloned
}
