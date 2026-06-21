package worker

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestWorkerProcessLaunchStatusSyncMapsSupervisionStates(t *testing.T) {
	now := time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC)
	store := NewWorkerLaunchStatusStore(filepath.Join(t.TempDir(), "launch-status.json")).WithClock(func() time.Time {
		return now
	})
	report := WorkerProcessSupervisionReport{
		Snapshot: WorkerProcessDiscoverySnapshot{
			Workers: []WorkerProcessDiscoveryEntry{
				{Name: "ready-a", Backend: types.BackendSandbox, State: "ready", LaunchRequestID: "req-ready"},
				{Name: "drain-b", Backend: types.BackendSandbox, State: "draining", LaunchRequestID: "req-drain"},
				{Name: "retired-c", Backend: types.BackendGoroutine, State: "retired", LaunchRequestID: "req-retired"},
				{Name: "expired-d", Backend: types.BackendSandbox, State: "expired", LaunchRequestID: "req-expired"},
				{Name: "invalid-e", Backend: types.BackendSandbox, State: "invalid", LaunchRequestID: "req-invalid"},
			},
		},
	}

	err := WorkerProcessLaunchStatusSync{Store: store}.Sync(context.Background(), report)

	if err != nil {
		t.Fatalf("Sync returned error: %v", err)
	}
	entries, err := store.LoadEntries(context.Background())
	if err != nil {
		t.Fatalf("LoadEntries returned error: %v", err)
	}
	assertWorkerProcessLaunchState(t, entries, "req-ready", "admitted", "ready-a", "")
	assertWorkerProcessLaunchState(t, entries, "req-drain", "retiring", "drain-b", "draining")
	assertWorkerProcessLaunchState(t, entries, "req-retired", "retired", "retired-c", "")
	assertWorkerProcessLaunchState(t, entries, "req-expired", "retiring", "expired-d", "expired")
	assertWorkerProcessLaunchState(t, entries, "req-invalid", "retire_failed", "invalid-e", "invalid")
}

func TestWorkerProcessLaunchStatusSyncDoesNotReopenRetiredOrFailedLaunches(t *testing.T) {
	store := NewWorkerLaunchStatusStore(filepath.Join(t.TempDir(), "launch-status.json"))
	if err := store.MarkRetired(context.Background(), "req-retired", "remote-old", types.BackendSandbox); err != nil {
		t.Fatal(err)
	}
	if err := store.MarkRetireFailed(context.Background(), "req-failed", "remote-bad", types.BackendSandbox, assertErr("registration invalid")); err != nil {
		t.Fatal(err)
	}
	report := WorkerProcessSupervisionReport{
		Snapshot: WorkerProcessDiscoverySnapshot{
			Workers: []WorkerProcessDiscoveryEntry{
				{Name: "remote-new", Backend: types.BackendSandbox, State: "ready", LaunchRequestID: "req-retired"},
				{Name: "remote-fixed", Backend: types.BackendSandbox, State: "ready", LaunchRequestID: "req-failed"},
			},
		},
	}

	err := WorkerProcessLaunchStatusSync{Store: store}.Sync(context.Background(), report)

	if err != nil {
		t.Fatalf("Sync returned error: %v", err)
	}
	entries, err := store.LoadEntries(context.Background())
	if err != nil {
		t.Fatalf("LoadEntries returned error: %v", err)
	}
	assertWorkerProcessLaunchState(t, entries, "req-retired", "retired", "remote-old", "")
	assertWorkerProcessLaunchState(t, entries, "req-failed", "retire_failed", "remote-bad", "registration invalid")
}

func TestWorkerProcessLaunchStatusSyncDoesNotReopenWithinSameSnapshot(t *testing.T) {
	store := NewWorkerLaunchStatusStore(filepath.Join(t.TempDir(), "launch-status.json"))
	report := WorkerProcessSupervisionReport{
		Snapshot: WorkerProcessDiscoverySnapshot{
			Workers: []WorkerProcessDiscoveryEntry{
				{Name: "remote-retired", Backend: types.BackendSandbox, State: "retired", LaunchRequestID: "req-repeat"},
				{Name: "remote-stale-ready", Backend: types.BackendSandbox, State: "ready", LaunchRequestID: "req-repeat"},
			},
		},
	}

	err := WorkerProcessLaunchStatusSync{Store: store}.Sync(context.Background(), report)

	if err != nil {
		t.Fatalf("Sync returned error: %v", err)
	}
	entries, err := store.LoadEntries(context.Background())
	if err != nil {
		t.Fatalf("LoadEntries returned error: %v", err)
	}
	assertWorkerProcessLaunchState(t, entries, "req-repeat", "retired", "remote-retired", "")
}

func assertWorkerProcessLaunchState(t *testing.T, entries map[string]WorkerLaunchStatusEntry, requestID, state, workerName, errorPart string) {
	t.Helper()
	entry, ok := entries[requestID]
	if !ok {
		t.Fatalf("missing launch status %s in %#v", requestID, entries)
	}
	if entry.State != state || entry.WorkerName != workerName {
		t.Fatalf("expected %s/%s, got %#v", state, workerName, entry)
	}
	if errorPart != "" && !strings.Contains(entry.LastError, errorPart) {
		t.Fatalf("expected error containing %q, got %#v", errorPart, entry)
	}
}

type assertErr string

func (e assertErr) Error() string { return string(e) }
