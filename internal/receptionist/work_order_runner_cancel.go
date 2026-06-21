package receptionist

import (
	"context"
	"errors"
	"strings"
	"time"
)

func (r *WorkOrderRunner) Cancel(taskID int, reason string) bool {
	if r == nil {
		return false
	}
	r.cancelMu.Lock()
	cancel := r.cancels[taskID]
	r.cancelMu.Unlock()
	if cancel == nil {
		return false
	}
	if strings.TrimSpace(reason) == "" {
		reason = "Canceled by user."
	}
	r.store.Update(taskID, func(task *WorkOrder) {
		if task.Status == "running" {
			task.Summary = reason
			task.WaitingOn = ""
			task.LastHeartbeat = time.Now()
		}
	})
	cancel()
	return true
}

func (r *WorkOrderRunner) registerCancel(taskID int, cancel context.CancelFunc) {
	r.cancelMu.Lock()
	defer r.cancelMu.Unlock()
	r.cancels[taskID] = cancel
}

func (r *WorkOrderRunner) unregisterCancel(taskID int) {
	r.cancelMu.Lock()
	defer r.cancelMu.Unlock()
	delete(r.cancels, taskID)
}

func (r *WorkOrderRunner) markInterrupted(taskID int, err error) *WorkOrder {
	task, _ := r.store.Update(taskID, func(task *WorkOrder) {
		task.FinishedAt = time.Now()
		task.LastHeartbeat = time.Now()
		task.Status = "interrupted"
		task.Err = errString(err)
		task.Summary = "Execution canceled by user. The work order can be inspected or rerun."
	})
	return task
}

func isWorkOrderCancellation(ctx context.Context, err error) bool {
	return errors.Is(err, context.Canceled) || ctx.Err() != nil
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
