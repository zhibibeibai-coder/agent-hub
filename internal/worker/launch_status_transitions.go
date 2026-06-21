package worker

import (
	"context"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func (s *WorkerLaunchStatusStore) RecordLaunchAttempt(ctx context.Context, req WorkerLaunchRequest, workerName string) error {
	return s.updateEntry(ctx, req.ID, func(entry WorkerLaunchStatusEntry, now time.Time) WorkerLaunchStatusEntry {
		entry = mergeLaunchRequestStatus(entry, req, workerName, now)
		entry.State = "launching"
		entry.Attempts++
		entry.LastError = ""
		entry.UpdatedAt = now
		return entry
	})
}

func (s *WorkerLaunchStatusStore) RecordLaunchSuccess(ctx context.Context, req WorkerLaunchRequest, workerName string) error {
	return s.updateEntry(ctx, req.ID, func(entry WorkerLaunchStatusEntry, now time.Time) WorkerLaunchStatusEntry {
		entry = mergeLaunchRequestStatus(entry, req, workerName, now)
		entry.State = "launched"
		entry.LastError = ""
		entry.UpdatedAt = now
		entry.LaunchedAt = timePtr(now)
		return entry
	})
}

func (s *WorkerLaunchStatusStore) RecordLaunchFailure(ctx context.Context, req WorkerLaunchRequest, workerName string, cause error) error {
	return s.updateEntry(ctx, req.ID, func(entry WorkerLaunchStatusEntry, now time.Time) WorkerLaunchStatusEntry {
		entry = mergeLaunchRequestStatus(entry, req, workerName, now)
		entry.State = "failed"
		entry.LastError = ""
		if cause != nil {
			entry.LastError = cause.Error()
		}
		if entry.Attempts == 0 {
			entry.Attempts = 1
		}
		entry.UpdatedAt = now
		return entry
	})
}

func (s *WorkerLaunchStatusStore) MarkAdmitted(ctx context.Context, requestID, workerName string, backend types.BackendType) error {
	return s.updateEntry(ctx, requestID, func(entry WorkerLaunchStatusEntry, now time.Time) WorkerLaunchStatusEntry {
		entry.ID = strings.TrimSpace(requestID)
		if entry.CreatedAt.IsZero() {
			entry.CreatedAt = now
		}
		if strings.TrimSpace(workerName) != "" {
			entry.WorkerName = workerName
		}
		if backend != "" {
			entry.Backend = backend
		}
		entry.State = "admitted"
		entry.LastError = ""
		entry.UpdatedAt = now
		entry.AdmittedAt = timePtr(now)
		return entry
	})
}

func (s *WorkerLaunchStatusStore) MarkRetired(ctx context.Context, requestID, workerName string, backend types.BackendType) error {
	return s.updateEntry(ctx, requestID, func(entry WorkerLaunchStatusEntry, now time.Time) WorkerLaunchStatusEntry {
		entry.ID = strings.TrimSpace(requestID)
		if entry.CreatedAt.IsZero() {
			entry.CreatedAt = now
		}
		if strings.TrimSpace(workerName) != "" {
			entry.WorkerName = workerName
		}
		if backend != "" {
			entry.Backend = backend
		}
		entry.State = "retired"
		entry.LastError = ""
		entry.UpdatedAt = now
		entry.RetiredAt = timePtr(now)
		return entry
	})
}

func (s *WorkerLaunchStatusStore) MarkRetiring(ctx context.Context, requestID, workerName string, backend types.BackendType, cause error) error {
	return s.markRetirementState(ctx, requestID, workerName, backend, "retiring", cause)
}

func (s *WorkerLaunchStatusStore) MarkRetireFailed(ctx context.Context, requestID, workerName string, backend types.BackendType, cause error) error {
	return s.markRetirementState(ctx, requestID, workerName, backend, "retire_failed", cause)
}

func (s *WorkerLaunchStatusStore) markRetirementState(ctx context.Context, requestID, workerName string, backend types.BackendType, state string, cause error) error {
	return s.updateEntry(ctx, requestID, func(entry WorkerLaunchStatusEntry, now time.Time) WorkerLaunchStatusEntry {
		entry.ID = strings.TrimSpace(requestID)
		if entry.CreatedAt.IsZero() {
			entry.CreatedAt = now
		}
		if strings.TrimSpace(workerName) != "" {
			entry.WorkerName = workerName
		}
		if backend != "" {
			entry.Backend = backend
		}
		entry.State = state
		entry.LastError = ""
		if cause != nil {
			entry.LastError = cause.Error()
		}
		entry.UpdatedAt = now
		entry.RetiringAt = timePtr(now)
		return entry
	})
}
