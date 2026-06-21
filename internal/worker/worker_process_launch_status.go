package worker

import (
	"context"
	"fmt"
	"strings"
)

type WorkerProcessLaunchStatusSync struct {
	Store *WorkerLaunchStatusStore
}

func (s WorkerProcessLaunchStatusSync) Sync(ctx context.Context, report WorkerProcessSupervisionReport) error {
	if s.Store == nil {
		return nil
	}
	entries, err := s.Store.LoadEntries(ctx)
	if err != nil {
		return err
	}
	states := make(map[string]string, len(entries))
	for requestID, entry := range entries {
		states[requestID] = entry.State
	}
	for _, entry := range report.Snapshot.Workers {
		requestID := strings.TrimSpace(entry.LaunchRequestID)
		if requestID == "" {
			continue
		}
		if err := s.syncEntry(ctx, requestID, states[requestID], entry); err != nil {
			return err
		}
		states[requestID] = workerProcessLaunchStateForSupervision(entry.State, states[requestID])
	}
	return nil
}

func (s WorkerProcessLaunchStatusSync) syncEntry(ctx context.Context, requestID, currentState string, entry WorkerProcessDiscoveryEntry) error {
	switch entry.State {
	case "ready":
		if isTerminalOrRetiringWorkerProcessLaunchState(currentState) {
			return nil
		}
		return s.Store.MarkAdmitted(ctx, requestID, entry.Name, entry.Backend)
	case "draining":
		return s.Store.MarkRetiring(ctx, requestID, entry.Name, entry.Backend, fmt.Errorf("worker process is draining"))
	case "retired":
		return s.Store.MarkRetired(ctx, requestID, entry.Name, entry.Backend)
	case "expired":
		return s.Store.MarkRetiring(ctx, requestID, entry.Name, entry.Backend, fmt.Errorf("worker process heartbeat expired"))
	case "invalid":
		return s.Store.MarkRetireFailed(ctx, requestID, entry.Name, entry.Backend, fmt.Errorf("worker process registration invalid"))
	default:
		return s.Store.MarkRetireFailed(ctx, requestID, entry.Name, entry.Backend, fmt.Errorf("worker process state %q unsupported", entry.State))
	}
}

func workerProcessLaunchStateForSupervision(supervisionState, currentState string) string {
	if supervisionState == "ready" && isTerminalOrRetiringWorkerProcessLaunchState(currentState) {
		return currentState
	}
	switch supervisionState {
	case "ready":
		return "admitted"
	case "draining", "expired":
		return "retiring"
	case "retired":
		return "retired"
	default:
		return "retire_failed"
	}
}

func isTerminalOrRetiringWorkerProcessLaunchState(state string) bool {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "retiring", "retired", "retire_failed":
		return true
	default:
		return false
	}
}
