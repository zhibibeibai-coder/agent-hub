package worker

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestWorkerLaunchControllerSkipsProcessedRequestsAfterRestart(t *testing.T) {
	dir := t.TempDir()
	requestPath := filepath.Join(dir, "launch-requests.jsonl")
	statusPath := filepath.Join(dir, "launch-status.json")
	store := NewJSONLWorkerLaunchRequestStore(requestPath)
	if err := store.Append(context.Background(), WorkerLaunchRequest{ID: "req-once", Backend: types.BackendSandbox}); err != nil {
		t.Fatal(err)
	}

	first := &recordingWorkerLauncher{}
	controller := NewWorkerLaunchController(requestPath, 0, first, WithWorkerLaunchStatus(statusPath))
	if err := controller.Refresh(context.Background()); err != nil {
		t.Fatalf("first refresh: %v", err)
	}
	second := &recordingWorkerLauncher{}
	restarted := NewWorkerLaunchController(requestPath, 0, second, WithWorkerLaunchStatus(statusPath))
	if err := restarted.Refresh(context.Background()); err != nil {
		t.Fatalf("restart refresh: %v", err)
	}

	if len(first.requests) != 1 || first.requests[0].ID != "req-once" {
		t.Fatalf("expected first controller to launch once, got %#v", first.requests)
	}
	if len(second.requests) != 0 {
		t.Fatalf("restarted controller should skip persisted request, got %#v", second.requests)
	}
}

func TestWorkerLaunchControllerDoesNotPersistFailedRequests(t *testing.T) {
	dir := t.TempDir()
	requestPath := filepath.Join(dir, "launch-requests.jsonl")
	statusPath := filepath.Join(dir, "launch-status.json")
	store := NewJSONLWorkerLaunchRequestStore(requestPath)
	if err := store.Append(context.Background(), WorkerLaunchRequest{ID: "req-retry", Backend: types.BackendSandbox}); err != nil {
		t.Fatal(err)
	}

	failing := &recordingWorkerLauncher{err: fmt.Errorf("launcher unavailable")}
	controller := NewWorkerLaunchController(requestPath, 0, failing, WithWorkerLaunchStatus(statusPath))
	if err := controller.Refresh(context.Background()); err == nil {
		t.Fatal("expected first refresh to fail")
	}
	recovered := &recordingWorkerLauncher{}
	restarted := NewWorkerLaunchController(requestPath, 0, recovered, WithWorkerLaunchStatus(statusPath))
	if err := restarted.Refresh(context.Background()); err != nil {
		t.Fatalf("restart refresh should retry failed request: %v", err)
	}

	if len(failing.requests) != 1 || len(recovered.requests) != 1 || recovered.requests[0].ID != "req-retry" {
		t.Fatalf("expected failed request to retry after restart, failing=%#v recovered=%#v", failing.requests, recovered.requests)
	}
}

func TestWorkerLaunchStatusRecordsSafeLaunchContractSummary(t *testing.T) {
	status := NewWorkerLaunchStatusStore(filepath.Join(t.TempDir(), "launch-status.json"))
	req := WorkerLaunchRequest{
		ID:                "req-summary",
		Backend:           types.BackendSandbox,
		AgentRole:         "coder",
		ModelOverride:     "lean-model",
		SessionID:         "session-7",
		InputCheckpointID: "ckpt-9",
		SandboxTemplate:   "cube-template",
		Skills:            []types.SkillBinding{{Name: "tdd", Enabled: true}},
		MCPServers: []types.MCPServerBinding{{
			Name:    "repo",
			Command: "secret-command",
			Env:     map[string]string{"TOKEN": "secret-token-value"},
			Enabled: true,
		}},
	}

	if err := status.RecordLaunchAttempt(context.Background(), req, "launch-sandbox"); err != nil {
		t.Fatal(err)
	}
	entries, err := status.LoadEntries(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	entry := entries["req-summary"]
	if entry.ModelOverride != "lean-model" ||
		entry.AgentRole != "coder" ||
		entry.Harness != "coder" ||
		entry.CapabilityProfile != "read_fs,write_fs" ||
		entry.SessionID != "session-7" ||
		entry.InputCheckpointID != "ckpt-9" ||
		entry.SandboxTemplate != "cube-template" ||
		entry.SkillCount != 1 ||
		entry.MCPServerCount != 1 {
		t.Fatalf("launch status should retain safe launch contract summary, got %#v", entry)
	}
}

func TestWorkerLaunchStatusMarksUnknownRoleAsMissingHarness(t *testing.T) {
	status := NewWorkerLaunchStatusStore(filepath.Join(t.TempDir(), "launch-status.json"))
	req := WorkerLaunchRequest{
		ID:        "req-unknown-role",
		Backend:   types.BackendSandbox,
		AgentRole: "mystery",
	}

	if err := status.RecordLaunchAttempt(context.Background(), req, "launch-sandbox"); err != nil {
		t.Fatal(err)
	}
	entries, err := status.LoadEntries(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	entry := entries["req-unknown-role"]
	if entry.AgentRole != "mystery" || entry.Harness != "missing" || entry.CapabilityProfile != "none" {
		t.Fatalf("unknown launch role should fail closed in status summary, got %#v", entry)
	}
}
