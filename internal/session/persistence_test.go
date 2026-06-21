package session

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestDurableStoreAutosavesAndReloadsSessionTree(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session-store.json")
	store, err := NewDurableStore(path)
	if err != nil {
		t.Fatalf("NewDurableStore returned error: %v", err)
	}

	sessionID := store.NewSession("coder", "build durable session store")
	workspaceRef := store.SetWorkspaceSnapshot(&WorkspaceSnapshot{
		SourcePath: "source-workspace",
		StoredPath: "stored-workspace",
	})
	checkpointID, err := store.NewCheckpoint(sessionID, &Checkpoint{
		SessionID:            sessionID,
		WorkspaceSnapshotRef: workspaceRef,
		Goal:                 "build durable session store",
		AgentName:            "coder",
		Success:              true,
		TokensUsed:           42,
		DurationMillis:       1234,
		MemoryProposals: []MemoryProposalRecord{
			{ID: "proposal-1", SourceNode: "node-a", Kind: "pattern", ContentSummary: "keep this"},
		},
	})
	if err != nil {
		t.Fatalf("NewCheckpoint returned error: %v", err)
	}
	if err := store.Record(sessionID,
		[]types.Message{{Role: "assistant", Content: "done"}},
		map[string]string{"node-a": "done"},
		SessionMetrics{Tokens: 42, Model: "test-model", Duration: time.Second, Success: true},
	); err != nil {
		t.Fatalf("Record returned error: %v", err)
	}
	if _, err := store.Snapshot(sessionID, "smart"); err != nil {
		t.Fatalf("Snapshot returned error: %v", err)
	}
	store.ApplyMemoryReviewResults([]types.MemoryReviewResult{
		{ProposalID: "proposal-1", Approved: true, Reason: "reusable", MemoryID: "mem-1", MemoryPath: "coder/pattern.md"},
	})
	if err := store.LastPersistenceError(); err != nil {
		t.Fatalf("autosave should not have failed: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected durable session store file: %v", err)
	}

	reloaded, err := NewDurableStore(path)
	if err != nil {
		t.Fatalf("reload durable store: %v", err)
	}
	if got := reloaded.Current("coder"); got != sessionID {
		t.Fatalf("expected coder head %q after reload, got %q", sessionID, got)
	}
	checkpoint := reloaded.GetCheckpoint(checkpointID)
	if checkpoint == nil {
		t.Fatalf("expected checkpoint %q after reload", checkpointID)
	}
	if checkpoint.WorkspaceSnapshotRef != workspaceRef {
		t.Fatalf("expected workspace ref %q after reload, got %q", workspaceRef, checkpoint.WorkspaceSnapshotRef)
	}
	if checkpoint.DurationMillis != 1234 {
		t.Fatalf("expected checkpoint duration after reload, got %d", checkpoint.DurationMillis)
	}
	if len(checkpoint.MemoryIDs) != 1 || checkpoint.MemoryIDs[0] != "mem-1" {
		t.Fatalf("expected reviewed memory id after reload, got %#v", checkpoint.MemoryIDs)
	}
	if len(checkpoint.MemoryProposals) != 1 || !checkpoint.MemoryProposals[0].Approved || checkpoint.MemoryProposals[0].MemoryPath == "" {
		t.Fatalf("expected approved memory proposal after reload, got %#v", checkpoint.MemoryProposals)
	}
	if ws := reloaded.GetWorkspaceSnapshot(workspaceRef); ws == nil || ws.StoredPath != "stored-workspace" {
		t.Fatalf("expected workspace snapshot after reload, got %#v", ws)
	}
	if nextID := reloaded.NewSession("tester", "next task"); nextID == sessionID {
		t.Fatalf("reloaded store reused an existing session id %q", nextID)
	}
}

func TestStorePersistsThroughBackendSeam(t *testing.T) {
	backend := &recordingSessionBackend{loadErr: os.ErrNotExist}
	store := NewStore()
	if err := store.EnablePersistenceBackend(backend); err != nil {
		t.Fatalf("EnablePersistenceBackend returned error: %v", err)
	}
	if backend.saveCount == 0 {
		t.Fatalf("expected enabling persistence to autosave initial state")
	}

	sessionID := store.NewSession("coordinator", "dispatch swarm work")
	workspaceRef := store.SetWorkspaceSnapshot(&WorkspaceSnapshot{
		SourcePath: "node-workspace",
		StoredPath: "session-store/workspaces/ws-001",
	})
	checkpointID, err := store.NewCheckpoint(sessionID, &Checkpoint{
		SessionID:            sessionID,
		WorkspaceSnapshotRef: workspaceRef,
		Goal:                 "dispatch swarm work",
		AgentName:            "coordinator",
		Success:              true,
		Artifacts:            map[string]string{"paper": "outputs/paper.md"},
	})
	if err != nil {
		t.Fatalf("NewCheckpoint returned error: %v", err)
	}
	if err := store.LastPersistenceError(); err != nil {
		t.Fatalf("autosave should not fail through backend seam: %v", err)
	}
	if backend.saved == nil {
		t.Fatalf("expected backend to receive persisted state")
	}
	if _, ok := backend.saved.Nodes[sessionID]; !ok {
		t.Fatalf("expected saved state to include session %q", sessionID)
	}
	if _, ok := backend.saved.Checkpoints[checkpointID]; !ok {
		t.Fatalf("expected saved state to include checkpoint %q", checkpointID)
	}
	if _, ok := backend.saved.WorkspaceSnapshots[workspaceRef]; !ok {
		t.Fatalf("expected saved state to include workspace snapshot %q", workspaceRef)
	}

	reloaded := NewStore()
	if err := reloaded.EnablePersistenceBackend(&recordingSessionBackend{saved: backend.saved}); err != nil {
		t.Fatalf("reload through backend seam returned error: %v", err)
	}
	if got := reloaded.Current("coordinator"); got != sessionID {
		t.Fatalf("expected coordinator head %q after backend reload, got %q", sessionID, got)
	}
	if cp := reloaded.GetCheckpoint(checkpointID); cp == nil || cp.Artifacts["paper"] != "outputs/paper.md" {
		t.Fatalf("expected checkpoint artifact after backend reload, got %#v", cp)
	}
	if ws := reloaded.GetWorkspaceSnapshot(workspaceRef); ws == nil || ws.StoredPath != "session-store/workspaces/ws-001" {
		t.Fatalf("expected workspace snapshot after backend reload, got %#v", ws)
	}
}

type recordingSessionBackend struct {
	saved     *PersistedState
	loadErr   error
	saveErr   error
	loadCount int
	saveCount int
}

func (b *recordingSessionBackend) Load() (*PersistedState, error) {
	b.loadCount++
	if b.loadErr != nil {
		return nil, b.loadErr
	}
	if b.saved == nil {
		return nil, os.ErrNotExist
	}
	cp, err := copyPersistedState(*b.saved)
	if err != nil {
		return nil, err
	}
	return &cp, nil
}

func (b *recordingSessionBackend) Save(sp PersistedState) error {
	b.saveCount++
	if b.saveErr != nil {
		return b.saveErr
	}
	cp, err := copyPersistedState(sp)
	if err != nil {
		return err
	}
	b.saved = &cp
	return nil
}

func (b *recordingSessionBackend) Description() string {
	return "recording"
}
