package main

import (
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestReceptionistMemoryStoresShowsDurableStores(t *testing.T) {
	mm, err := session.NewMemoryManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store, err := mm.CreateStore("coordinator-approved", "approved reusable facts")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Upsert("research/fact.md", "Use deterministic local experiments.", "research"); err != nil {
		t.Fatal(err)
	}
	hub := orchestrator.NewHub(nil, orchestrator.NewDAGEngine())
	hub.SetMemoryManager(mm)
	attachMemoryStoreToCheckpoint(t, hub.SessionStore(), store.ID, "researcher")
	shell := &receptionistShell{hub: hub}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/memory-stores") {
			t.Fatal("expected /memory-stores to be handled")
		}
	})
	for _, want := range []string{
		"Durable memory stores (1)",
		"id=" + store.ID,
		"name=coordinator-approved",
		"memory_count=1",
		"mounted_checkpoints=1",
		"mounted_sessions=1",
		"agents=researcher",
		"description=approved reusable facts",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("memory store view missing %q:\n%s", want, out)
		}
	}
}

func TestReceptionistMemoryStoresShowsStateOnlyMounts(t *testing.T) {
	mm, err := session.NewMemoryManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store, err := mm.CreateStore("state-only", "memory carried by cloned session state")
	if err != nil {
		t.Fatal(err)
	}
	hub := orchestrator.NewHub(nil, orchestrator.NewDAGEngine())
	hub.SetMemoryManager(mm)
	sessionID := hub.SessionStore().NewSession("researcher", "reuse state memory")
	if err := hub.SessionStore().Record(sessionID, []types.Message{
		{Role: "assistant", Content: "state memory ref"},
	}, nil, session.SessionMetrics{Success: true}); err != nil {
		t.Fatal(err)
	}
	hub.SessionStore().GetNode(sessionID).State.MemoryIDs = []string{store.ID}
	shell := &receptionistShell{hub: hub}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/memory-stores") {
			t.Fatal("expected /memory-stores to be handled")
		}
	})
	for _, want := range []string{
		"id=" + store.ID,
		"mounted_checkpoints=0",
		"mounted_sessions=1",
		"agents=researcher",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("memory store state-only mount missing %q:\n%s", want, out)
		}
	}
}

func TestReceptionistMemoryStoresShowsUnconfiguredRefs(t *testing.T) {
	mm, err := session.NewMemoryManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	hub := orchestrator.NewHub(nil, orchestrator.NewDAGEngine())
	hub.SetMemoryManager(mm)
	attachMemoryStoreToCheckpoint(t, hub.SessionStore(), "missing|checkpoint\nstore", "researcher")
	sessionID := hub.SessionStore().NewSession("coder", "state-only missing memory")
	if err := hub.SessionStore().Record(sessionID, []types.Message{
		{Role: "assistant", Content: "state-only missing memory"},
	}, nil, session.SessionMetrics{Success: true}); err != nil {
		t.Fatal(err)
	}
	hub.SessionStore().GetNode(sessionID).State.MemoryIDs = []string{"missing|state store"}
	shell := &receptionistShell{hub: hub}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/memory-stores") {
			t.Fatal("expected /memory-stores to be handled")
		}
	})
	for _, want := range []string{
		"No durable memory stores are configured yet.",
		"unconfigured_memory_refs=2",
		"memory_ids=missing/checkpoint store,missing/state store",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("memory store unconfigured refs missing %q:\n%s", want, out)
		}
	}
}

func TestReceptionistMemoryStoresExplainsUnavailableManager(t *testing.T) {
	shell := &receptionistShell{hub: orchestrator.NewHub(nil, orchestrator.NewDAGEngine())}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/memory-stores") {
			t.Fatal("expected /memory-stores to be handled")
		}
	})
	if !strings.Contains(out, "Memory manager is not available") {
		t.Fatalf("missing memory manager should be clear:\n%s", out)
	}
}

func TestReceptionistMemoryStoresExplainsEmptyStores(t *testing.T) {
	mm, err := session.NewMemoryManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	hub := orchestrator.NewHub(nil, orchestrator.NewDAGEngine())
	hub.SetMemoryManager(mm)
	shell := &receptionistShell{hub: hub}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/memory-stores") {
			t.Fatal("expected /memory-stores to be handled")
		}
	})
	if !strings.Contains(out, "No durable memory stores are configured yet") {
		t.Fatalf("empty memory stores should be clear:\n%s", out)
	}
}

func TestReceptionistHelpShowsMemoryStoresCommand(t *testing.T) {
	shell := &receptionistShell{store: receptionistpolicy.NewWorkOrderStore("")}
	help := shell.renderHelp()
	if !strings.Contains(help, "/memory-stores") {
		t.Fatalf("help should advertise /memory-stores:\n%s", help)
	}
	if !strings.Contains(help, "local session/checkpoint refs") {
		t.Fatalf("help should describe local memory mount visibility:\n%s", help)
	}
}

func attachMemoryStoreToCheckpoint(t *testing.T, store *session.Store, memoryID, agentName string) {
	t.Helper()
	sessionID := store.NewSession(agentName, "reuse approved durable memory")
	checkpointID, err := store.NewCheckpoint(sessionID, &session.Checkpoint{
		SessionID:   sessionID,
		AgentName:   agentName,
		Goal:        "reuse approved durable memory",
		MemoryIDs:   []string{memoryID},
		TokensUsed:  42,
		ModelUsed:   "memory-model",
		Success:     true,
		CreatedAt:   time.Now(),
		TaskResults: map[string]string{"memory": "mounted"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if checkpointID == "" {
		t.Fatal("expected checkpoint id")
	}
}
