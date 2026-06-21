package session

import (
	"reflect"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestCloneSessionCarriesCheckpointMemoryIDs(t *testing.T) {
	store := NewStore()
	sourceID := seedMemoryRefSession(t, store)
	checkpointID := attachMemoryRefCheckpoint(t, store, sourceID)

	cloneID, err := store.CloneSession(sourceID, "targeted follow-up")
	if err != nil {
		t.Fatal(err)
	}
	clone := store.GetNode(cloneID)
	want := []string{"mem-state", "mem-shared", "mem-checkpoint"}
	if !reflect.DeepEqual(clone.State.MemoryIDs, want) {
		t.Fatalf("clone should carry state and checkpoint memory refs, got %#v", clone.State.MemoryIDs)
	}

	checkpoint := store.GetCheckpoint(checkpointID)
	checkpoint.MemoryIDs[1] = "mutated"
	if !reflect.DeepEqual(clone.State.MemoryIDs, want) {
		t.Fatalf("clone should copy checkpoint memory refs, got %#v", clone.State.MemoryIDs)
	}
}

func TestForkSessionCarriesCheckpointMemoryIDs(t *testing.T) {
	store := NewStore()
	sourceID := seedMemoryRefSession(t, store)
	attachMemoryRefCheckpoint(t, store, sourceID)

	childID, err := store.Fork(sourceID, "researcher", "branch with mounted memory")
	if err != nil {
		t.Fatal(err)
	}
	child := store.GetNode(childID)
	want := []string{"mem-state", "mem-shared", "mem-checkpoint"}
	if !reflect.DeepEqual(child.State.MemoryIDs, want) {
		t.Fatalf("fork should carry state and checkpoint memory refs, got %#v", child.State.MemoryIDs)
	}
}

func seedMemoryRefSession(t *testing.T, store *Store) string {
	t.Helper()
	sessionID := store.NewSession("researcher", "collect context")
	if err := store.Record(sessionID, []types.Message{
		{Role: "assistant", Content: "facts"},
	}, map[string]string{"research": "facts"}, SessionMetrics{Tokens: 7, Success: true}); err != nil {
		t.Fatal(err)
	}
	store.GetNode(sessionID).State.MemoryIDs = []string{"mem-state", "mem-shared"}
	return sessionID
}

func attachMemoryRefCheckpoint(t *testing.T, store *Store, sessionID string) string {
	t.Helper()
	checkpointID, err := store.NewCheckpoint(sessionID, &Checkpoint{
		SessionID: sessionID,
		AgentName: "researcher",
		Goal:      "collect context",
		MemoryIDs: []string{"mem-shared", "mem-checkpoint"},
		Success:   true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return checkpointID
}
