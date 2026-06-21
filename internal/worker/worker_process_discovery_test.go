package worker

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFileWorkerProcessDiscoveryClassifiesLifecycleStates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "registry.json")
	doc := `{"workers":[
		{"name":"ready-b","type":"worker-process","backend":"sandbox","last_heartbeat":"2026-06-11T12:00:00Z","contract_version":"agent-hub-worker-process-v1","health":"healthy","readiness":"ready","launch_request_id":"req-ready"},
		{"name":"drain-a","type":"worker-process","backend":"goroutine","last_heartbeat":"2026-06-11T12:00:00Z","contract_version":"agent-hub-worker-process-v1","health":"healthy","readiness":"draining"},
		{"name":"retired-c","type":"worker-process","backend":"sandbox","last_heartbeat":"2026-06-11T12:00:00Z","contract_version":"agent-hub-worker-process-v1","health":"healthy","readiness":"retired"},
		{"name":"expired-d","type":"worker-process","backend":"sandbox","last_heartbeat":"2026-06-11T11:59:00Z","contract_version":"agent-hub-worker-process-v1","health":"healthy","readiness":"ready"},
		{"name":"bad-e","type":"worker-process","backend":"sandbox","last_heartbeat":"2026-06-11T12:00:00Z","contract_version":"agent-hub-worker-process-v1","health":"unhealthy","readiness":"ready"},
		{"name":"future-f","type":"worker-process","backend":"sandbox","last_heartbeat":"2026-06-11T12:00:00Z","contract_version":"future-worker-process","health":"healthy","readiness":"ready"},
		{"name":"pool-worker","type":"sandbox","last_heartbeat":"2026-06-11T12:00:00Z","contract_version":"agent-hub-worker-process-v1","health":"healthy","readiness":"ready"}
	]}`
	if err := os.WriteFile(path, []byte(doc), 0644); err != nil {
		t.Fatal(err)
	}
	discovery := NewFileWorkerProcessDiscovery(path, 30*time.Second)
	discovery.Clock = func() time.Time { return time.Date(2026, 6, 11, 12, 0, 20, 0, time.UTC) }

	snapshot, err := discovery.Snapshot(context.Background())

	if err != nil {
		t.Fatalf("Snapshot returned error: %v", err)
	}
	if len(snapshot.Workers) != 6 ||
		snapshot.Ready != 1 ||
		snapshot.Draining != 1 ||
		snapshot.Retired != 1 ||
		snapshot.Expired != 1 ||
		snapshot.Invalid != 2 {
		t.Fatalf("unexpected discovery counts: %#v", snapshot)
	}
	if snapshot.Workers[0].Name != "bad-e" ||
		snapshot.Workers[1].Name != "drain-a" ||
		snapshot.Workers[2].Name != "expired-d" ||
		snapshot.Workers[5].Name != "retired-c" {
		t.Fatalf("expected sorted worker-process entries only, got %#v", snapshot.Workers)
	}
	if snapshot.Workers[3].Name != "future-f" || snapshot.Workers[3].State != "invalid" {
		t.Fatalf("unsupported contract version must be invalid, got %#v", snapshot.Workers[3])
	}
}

func TestFileWorkerProcessDiscoveryReturnsParseError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "registry.json")
	if err := os.WriteFile(path, []byte(`{"workers":[`), 0644); err != nil {
		t.Fatal(err)
	}
	discovery := NewFileWorkerProcessDiscovery(path, time.Minute)

	_, err := discovery.Snapshot(context.Background())

	if err == nil {
		t.Fatal("expected parse error")
	}
}
