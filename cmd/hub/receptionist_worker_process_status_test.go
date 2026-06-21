package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

func TestReceptionistStatusFileIncludesWorkerProcessSupervision(t *testing.T) {
	dir := t.TempDir()
	registryPath := filepath.Join(dir, "registry.json")
	t.Setenv("WORKER_REGISTRY_PATH", registryPath)
	t.Setenv("WORKER_REGISTRY_TTL", "30s")
	now := time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC)
	doc := fmt.Sprintf(`{"workers":[
		{"name":"remote-ready","type":"worker-process","backend":"sandbox","last_heartbeat":%q,"contract_version":"agent-hub-worker-process-v1","health":"healthy","readiness":"ready"},
		{"name":"remote-expired","type":"worker-process","backend":"sandbox","last_heartbeat":%q,"contract_version":"agent-hub-worker-process-v1","health":"healthy","readiness":"ready"}
	]}`, now.Format(time.RFC3339), now.Add(-time.Minute).Format(time.RFC3339))
	if err := os.WriteFile(registryPath, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	store := receptionistpolicy.NewWorkOrderStore(filepath.Join(dir, "state.json"))
	store.Create("status task", "E:\\repo", receptionistpolicy.RouteDecision{TaskType: "general", Route: "hub:auto"})
	statusPath := filepath.Join(dir, "status.json")

	writeWorkOrderStatusFileWithHubAndWorkerProcessesAt(
		nil,
		store,
		nil,
		newWorkOrderWorkerProcessStatusReader(),
		statusPath,
		now,
	)

	data, err := os.ReadFile(statusPath)
	if err != nil {
		t.Fatal(err)
	}
	var status receptionistpolicy.WorkOrderStatus
	if err := json.Unmarshal(data, &status); err != nil {
		t.Fatalf("parse status json: %v\n%s", err, data)
	}
	supervision := status.WorkerProcesses
	if supervision == nil || supervision.Scope != "local_worker_process_registry" ||
		supervision.Ready || supervision.ReadyN != 1 || supervision.Expired != 1 ||
		len(supervision.Workers) != 2 {
		t.Fatalf("unexpected worker-process supervision: %#v\n%s", supervision, data)
	}
	if !strings.Contains(string(data), `"worker_process_supervision"`) {
		t.Fatalf("status JSON missing worker_process_supervision:\n%s", data)
	}
}

func TestWorkerProcessStatusReaderTracksExpiryTransition(t *testing.T) {
	dir := t.TempDir()
	registryPath := filepath.Join(dir, "registry.json")
	t.Setenv("WORKER_REGISTRY_PATH", registryPath)
	t.Setenv("WORKER_REGISTRY_TTL", "30s")
	doc := `{"workers":[{"name":"remote-a","type":"worker-process","backend":"sandbox","last_heartbeat":"2026-06-11T12:00:00Z","contract_version":"agent-hub-worker-process-v1","health":"healthy","readiness":"ready"}]}`
	if err := os.WriteFile(registryPath, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	reader := newWorkOrderWorkerProcessStatusReader()

	first := reader.Snapshot(time.Date(2026, 6, 11, 12, 0, 10, 0, time.UTC))
	second := reader.Snapshot(time.Date(2026, 6, 11, 12, 1, 0, 0, time.UTC))

	if first == nil || !first.Ready {
		t.Fatalf("expected first snapshot ready, got %#v", first)
	}
	if second == nil || second.Ready || second.Expired != 1 ||
		len(second.Events) != 1 || second.Events[0].Kind != "worker_expired" {
		t.Fatalf("expected expired transition in reused reader, got %#v", second)
	}
}

func TestWorkerProcessStatusReaderSyncsLaunchLifecycle(t *testing.T) {
	dir := t.TempDir()
	registryPath := filepath.Join(dir, "registry.json")
	launchStatusPath := filepath.Join(dir, "launch-status.json")
	t.Setenv("WORKER_REGISTRY_PATH", registryPath)
	t.Setenv("WORKER_REGISTRY_TTL", "30s")
	t.Setenv("WORKER_LAUNCH_STATUS_PATH", launchStatusPath)
	doc := `{"workers":[
		{"name":"remote-expired","type":"worker-process","backend":"sandbox","last_heartbeat":"2026-06-11T11:59:00Z","contract_version":"agent-hub-worker-process-v1","health":"healthy","readiness":"ready","launch_request_id":"req-expired"},
		{"name":"remote-retired","type":"worker-process","backend":"goroutine","last_heartbeat":"2026-06-11T12:00:00Z","contract_version":"agent-hub-worker-process-v1","health":"healthy","readiness":"retired","launch_request_id":"req-retired"}
	]}`
	if err := os.WriteFile(registryPath, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	reader := newWorkOrderWorkerProcessStatusReader()

	status := reader.Snapshot(time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC))

	if status == nil || status.Expired != 1 || status.Retired != 1 {
		t.Fatalf("expected expired and retired worker-process status, got %#v", status)
	}
	entries, err := worker.NewWorkerLaunchStatusStore(launchStatusPath).LoadEntries(context.Background())
	if err != nil {
		t.Fatalf("load launch status: %v", err)
	}
	if entries["req-expired"].State != "retiring" ||
		!strings.Contains(entries["req-expired"].LastError, "expired") {
		t.Fatalf("expected expired launch request to be retiring, got %#v", entries["req-expired"])
	}
	if entries["req-retired"].State != "retired" {
		t.Fatalf("expected retired launch request to be retired, got %#v", entries["req-retired"])
	}
}
