package worker

import (
	"path/filepath"
	"testing"
	"time"
)

func TestWorkerRegistryHeartbeatUpsertsWithoutDroppingOtherWorkers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "registry.json")
	first := time.Date(2026, 6, 9, 14, 0, 0, 0, time.UTC)
	second := first.Add(time.Minute)

	if err := writeWorkerRegistryHeartbeat(path, "worker-b", "goroutine", first); err != nil {
		t.Fatalf("first heartbeat: %v", err)
	}
	if err := writeWorkerRegistryHeartbeat(path, "worker-a", "sandbox", second); err != nil {
		t.Fatalf("second heartbeat: %v", err)
	}
	if err := writeWorkerRegistryHeartbeat(path, "worker-b", "sandbox", second); err != nil {
		t.Fatalf("update heartbeat: %v", err)
	}

	doc := readRegistryDoc(t, path)
	if len(doc.Workers) != 2 {
		t.Fatalf("expected two retained workers, got %#v", doc.Workers)
	}
	if doc.Workers[0].Name != "worker-a" || doc.Workers[0].Type != "sandbox" {
		t.Fatalf("expected sorted worker-a sandbox entry, got %#v", doc.Workers[0])
	}
	if doc.Workers[1].Name != "worker-b" || doc.Workers[1].Type != "sandbox" ||
		doc.Workers[1].LastHeartbeat != second.Format(time.RFC3339) {
		t.Fatalf("expected updated worker-b heartbeat, got %#v", doc.Workers[1])
	}
}
