package worker

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestRegistryWorkerProcessHeartbeatSinkWritesV1ReadyRegistration(t *testing.T) {
	at := time.Date(2026, 6, 11, 19, 20, 0, 0, time.UTC)
	sink := &RegistryWorkerProcessHeartbeatSink{
		RegistryPath: filepath.Join(t.TempDir(), "registry.json"),
		Clock:        func() time.Time { return at },
	}

	err := sink.Heartbeat(context.Background(), WorkerProcessHeartbeat{
		WorkerName: "remote-worker-1",
		Backend:    types.BackendSandbox,
	})

	if err != nil {
		t.Fatalf("Heartbeat returned error: %v", err)
	}
	doc := readRegistryDoc(t, sink.RegistryPath)
	if len(doc.Workers) != 1 {
		t.Fatalf("expected one registration, got %#v", doc.Workers)
	}
	got := doc.Workers[0]
	if got.Name != "remote-worker-1" ||
		got.Type != "worker-process" ||
		got.ContractVersion != WorkerProcessContractV1 ||
		got.Health != "healthy" ||
		got.Readiness != "ready" ||
		got.LastHeartbeat != at.Format(time.RFC3339) {
		t.Fatalf("expected ready v1 heartbeat, got %#v", got)
	}
}

func TestRegistryWorkerProcessHeartbeatSinkUpsertsUnhealthyRegistration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "registry.json")
	sink := NewRegistryWorkerProcessHeartbeatSink(path)
	if sink == nil {
		t.Fatal("expected heartbeat sink")
	}
	if err := sink.Heartbeat(context.Background(), WorkerProcessHeartbeat{WorkerName: "remote-worker-1"}); err != nil {
		t.Fatal(err)
	}

	err := sink.Heartbeat(context.Background(), WorkerProcessHeartbeat{
		WorkerName: "remote-worker-1",
		Health:     "unhealthy",
		Readiness:  "ready",
	})

	if err != nil {
		t.Fatalf("unhealthy heartbeat returned error: %v", err)
	}
	doc := readRegistryDoc(t, path)
	if len(doc.Workers) != 1 ||
		doc.Workers[0].Health != "unhealthy" ||
		doc.Workers[0].Readiness != "ready" {
		t.Fatalf("expected upserted unhealthy registration, got %#v", doc.Workers)
	}
}
