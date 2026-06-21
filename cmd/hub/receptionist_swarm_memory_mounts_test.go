package main

import (
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestReceptionistSwarmShowsMemoryMountAgentCoverage(t *testing.T) {
	mm, err := session.NewMemoryManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	first, err := mm.CreateStore("first", "first approved memory")
	if err != nil {
		t.Fatal(err)
	}
	second, err := mm.CreateStore("second", "second approved memory")
	if err != nil {
		t.Fatal(err)
	}
	hub := orchestrator.NewHub(nil, orchestrator.NewDAGEngine())
	hub.SetMemoryManager(mm)
	attachMemoryStoreToCheckpoint(t, hub.SessionStore(), first.ID, "researcher")
	attachMemoryStoreToCheckpoint(t, hub.SessionStore(), second.ID, "researcher")

	out := (&receptionistShell{hub: hub}).renderSwarmStoresLine()
	want := "memory_stores=2 | memory_mounted_checkpoints=2 | memory_mounted_sessions=2 | memory_mounted_agents=1 | unconfigured_memory_refs=0 | vault_refs=redacted"
	if !strings.Contains(out, want) {
		t.Fatalf("swarm memory summary missing %q:\n%s", want, out)
	}
}

func TestReceptionistSwarmShowsStateOnlyMemoryMountCoverage(t *testing.T) {
	mm, err := session.NewMemoryManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store, err := mm.CreateStore("state-only", "state-only approved memory")
	if err != nil {
		t.Fatal(err)
	}
	hub := orchestrator.NewHub(nil, orchestrator.NewDAGEngine())
	hub.SetMemoryManager(mm)
	sessionID := hub.SessionStore().NewSession("researcher", "state-only memory branch")
	if err := hub.SessionStore().Record(sessionID, []types.Message{
		{Role: "assistant", Content: "state-only memory"},
	}, nil, session.SessionMetrics{Success: true}); err != nil {
		t.Fatal(err)
	}
	hub.SessionStore().GetNode(sessionID).State.MemoryIDs = []string{store.ID}

	out := (&receptionistShell{hub: hub}).renderSwarmStoresLine()
	want := "memory_stores=1 | memory_mounted_checkpoints=0 | memory_mounted_sessions=1 | memory_mounted_agents=1 | unconfigured_memory_refs=0 | vault_refs=redacted"
	if !strings.Contains(out, want) {
		t.Fatalf("swarm state-only memory summary missing %q:\n%s", want, out)
	}
}

func TestReceptionistSwarmShowsUnconfiguredMemoryRefs(t *testing.T) {
	mm, err := session.NewMemoryManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	hub := orchestrator.NewHub(nil, orchestrator.NewDAGEngine())
	hub.SetMemoryManager(mm)
	attachMemoryStoreToCheckpoint(t, hub.SessionStore(), "missing-checkpoint-store", "researcher")
	sessionID := hub.SessionStore().NewSession("coder", "state-only missing memory")
	if err := hub.SessionStore().Record(sessionID, []types.Message{
		{Role: "assistant", Content: "state-only missing memory"},
	}, nil, session.SessionMetrics{Success: true}); err != nil {
		t.Fatal(err)
	}
	hub.SessionStore().GetNode(sessionID).State.MemoryIDs = []string{"missing-state-store"}

	out := (&receptionistShell{hub: hub}).renderSwarmStoresLine()
	want := "memory_stores=0 | memory_mounted_checkpoints=1 | memory_mounted_sessions=2 | memory_mounted_agents=2 | unconfigured_memory_refs=2 | vault_refs=redacted"
	if !strings.Contains(out, want) {
		t.Fatalf("swarm unconfigured memory refs missing %q:\n%s", want, out)
	}
}
