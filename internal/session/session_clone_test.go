package session

import (
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestRecordPreservesSessionAgentAndGoalForClone(t *testing.T) {
	store := NewStore()
	sourceID := store.NewSession("researcher", "collect context")
	if err := store.Record(sourceID, []types.Message{
		{Role: "assistant", Content: "facts"},
	}, map[string]string{"research": "facts"}, SessionMetrics{Tokens: 7, Success: true}); err != nil {
		t.Fatal(err)
	}
	source := store.GetNode(sourceID)
	source.State.MemoryIDs = []string{"mem-alpha"}

	cloneID, err := store.CloneSession(sourceID, "targeted follow-up")
	if err != nil {
		t.Fatal(err)
	}
	clone := store.GetNode(cloneID)
	if clone == nil || clone.State == nil {
		t.Fatalf("expected cloned session state, got %#v", clone)
	}
	if clone.State.AgentName != "researcher" || clone.State.Goal != "targeted follow-up" {
		t.Fatalf("clone should preserve agent and use new goal, got %#v", clone.State)
	}
	if len(clone.State.MemoryIDs) != 1 || clone.State.MemoryIDs[0] != "mem-alpha" {
		t.Fatalf("clone should preserve mounted memory ids, got %#v", clone.State.MemoryIDs)
	}
	source.State.MemoryIDs[0] = "mutated"
	if clone.State.MemoryIDs[0] != "mem-alpha" {
		t.Fatalf("clone should copy memory ids, got %#v", clone.State.MemoryIDs)
	}
	if store.Current("researcher") != cloneID {
		t.Fatalf("researcher head should point at clone %s, got %s", cloneID, store.Current("researcher"))
	}
}
