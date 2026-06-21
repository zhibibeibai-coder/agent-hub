package session

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestMemoryProposalLifecycle(t *testing.T) {
	store := NewStore()
	sessionID := store.NewSession("researcher", "capture reusable facts")
	_, err := store.NewCheckpoint(sessionID, &Checkpoint{
		SessionID: sessionID,
		Goal:      "capture reusable facts",
		AgentName: "researcher",
		Success:   true,
		MemoryProposals: []MemoryProposalRecord{
			{ID: "proposal-approved", SourceNode: "research", Kind: "pattern", ContentSummary: "approved fact"},
			{ID: "proposal-rejected", SourceNode: "research", Kind: "note", ContentSummary: "local scratch"},
			{ID: "proposal-old", SourceNode: "research", Kind: "note", ReviewedAt: time.Now()},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	pending := store.ListPendingMemoryProposals()
	if len(pending) != 2 {
		t.Fatalf("expected two pending proposals, got %d: %#v", len(pending), pending)
	}

	store.ApplyMemoryReviewResults([]types.MemoryReviewResult{
		{ProposalID: "proposal-approved", Approved: true, Reason: "reusable", MemoryID: "mem-1", MemoryPath: "research/proposal-approved.md"},
		{ProposalID: "proposal-rejected", Approved: false, Reason: "not reusable"},
	})

	if pending := store.ListPendingMemoryProposals(); len(pending) != 0 {
		t.Fatalf("expected all proposals reviewed, got %#v", pending)
	}
	checkpoints := store.ListCheckpoints()
	if len(checkpoints) != 1 {
		t.Fatalf("expected one checkpoint, got %d", len(checkpoints))
	}
	cp := checkpoints[0]
	if len(cp.MemoryIDs) != 1 || cp.MemoryIDs[0] != "mem-1" {
		t.Fatalf("approved memory id should be attached to checkpoint, got %#v", cp.MemoryIDs)
	}
	byID := map[string]MemoryProposalRecord{}
	for _, proposal := range cp.MemoryProposals {
		byID[proposal.ID] = proposal
	}
	if !byID["proposal-approved"].Approved || byID["proposal-approved"].MemoryPath == "" {
		t.Fatalf("approved proposal was not marked with memory refs: %#v", byID["proposal-approved"])
	}
	if byID["proposal-rejected"].Approved || byID["proposal-rejected"].RejectedReason == "" {
		t.Fatalf("rejected proposal was not marked rejected with reason: %#v", byID["proposal-rejected"])
	}
}

func TestCopyWorkspaceSkipsDefaultIgnoredPaths(t *testing.T) {
	src := t.TempDir()
	dst := filepath.Join(t.TempDir(), "snapshot")
	writeFile(t, filepath.Join(src, "keep.txt"), "keep")
	writeFile(t, filepath.Join(src, ".gocache", "compiled.bin"), "cache")
	writeFile(t, filepath.Join(src, ".gomodcache", "module.zip"), "modcache")
	writeFile(t, filepath.Join(src, "memory-stores", "session-tree.json"), "state")
	writeFile(t, filepath.Join(src, "outputs", "report.md"), "output")
	writeFile(t, filepath.Join(src, "agent-hub.exe"), "binary")

	if err := CopyWorkspace(src, dst); err != nil {
		t.Fatalf("CopyWorkspace returned error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dst, "keep.txt")); err != nil {
		t.Fatalf("expected kept file in copied workspace: %v", err)
	}
	for _, ignored := range []string{
		filepath.Join(".gocache", "compiled.bin"),
		filepath.Join(".gomodcache", "module.zip"),
		filepath.Join("memory-stores", "session-tree.json"),
		filepath.Join("outputs", "report.md"),
		"agent-hub.exe",
	} {
		if _, err := os.Stat(filepath.Join(dst, ignored)); !os.IsNotExist(err) {
			t.Fatalf("expected %s to be skipped, stat err=%v", ignored, err)
		}
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}
