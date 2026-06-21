package orchestrator

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type memoryProposalWorker struct {
	specs []types.ExecutionSpec
}

func (w *memoryProposalWorker) Name() string { return "memory-proposal-worker" }

func (w *memoryProposalWorker) SupportsBackend(backend types.BackendType) bool {
	return backend == "" || backend == types.BackendGoroutine
}

func (w *memoryProposalWorker) Execute(ctx context.Context, spec types.ExecutionSpec) (types.Result, error) {
	w.specs = append(w.specs, spec)
	return types.Result{
		TaskID:    spec.TaskID,
		Output:    "worker completed",
		Model:     "fake-worker",
		Tokens:    12,
		Backend:   spec.Backend,
		Artifacts: map[string]string{"result.txt": filepath.Join(spec.ArtifactDir, "result.txt")},
		MemoryProposals: []types.MemoryProposal{{
			Kind:           "pattern",
			ContentSummary: "workers only propose durable memory",
			WhyReusable:    "guards the memory approval boundary",
		}},
	}, nil
}

type approvingMemoryReviewer struct{}

func (approvingMemoryReviewer) ReviewMemoryProposals(ctx context.Context, mm *session.MemoryManager, storeName string, proposals []session.MemoryProposalRecord) ([]types.MemoryReviewResult, error) {
	results := make([]types.MemoryReviewResult, 0, len(proposals))
	for _, proposal := range proposals {
		results = append(results, types.MemoryReviewResult{
			ProposalID: proposal.ID,
			Approved:   true,
			Reason:     "approved by coordinator test reviewer",
			MemoryID:   "mem-approved",
			MemoryPath: "approved/" + proposal.ID + ".md",
		})
	}
	return results, nil
}

type staticCoordinator struct {
	dag *types.DAG
}

func (c staticCoordinator) Decompose(ctx context.Context, goal string) (*types.DAG, error) {
	return c.dag, nil
}

func (c staticCoordinator) Roster() []types.AgentSpec { return nil }

func TestHubReviewsPendingMemoryProposalsAndUpdatesCheckpoint(t *testing.T) {
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "source.txt"), []byte("small workspace"), 0644); err != nil {
		t.Fatal(err)
	}
	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(oldWD)

	dag := &types.DAG{
		Name: "memory approval dag",
		Nodes: []*types.Node{{
			ID: "research",
			Task: types.Task{
				ID:    "research",
				Goal:  "produce a proposal",
				Input: "use the baseline checkpoint",
				Agent: types.AgentSpec{
					Name: "Researcher",
					Role: "researcher",
				},
			},
		}},
	}
	engine := NewDAGEngine()
	engine.SetDefaultBackend(types.BackendGoroutine)
	worker := &memoryProposalWorker{}
	engine.RegisterWorker(worker)
	hub := NewHub(staticCoordinator{dag: dag}, engine)
	hub.SetMemoryReviewer(approvingMemoryReviewer{})

	result, err := hub.RunDAG(context.Background(), dag)
	if err != nil {
		t.Fatalf("RunDAG returned error: %v", err)
	}
	if len(result.MemoryReviews) != 1 || !result.MemoryReviews[0].Approved {
		t.Fatalf("expected approved memory review, got %#v", result.MemoryReviews)
	}
	checkpointID := result.NodeCheckpoints["research"]
	if checkpointID == "" {
		t.Fatalf("expected node checkpoint in result: %#v", result.NodeCheckpoints)
	}
	checkpoint := hub.SessionStore().GetCheckpoint(checkpointID)
	if checkpoint == nil {
		t.Fatalf("checkpoint %s not found", checkpointID)
	}
	if len(checkpoint.MemoryProposals) != 1 {
		t.Fatalf("expected one memory proposal on checkpoint, got %#v", checkpoint.MemoryProposals)
	}
	proposal := checkpoint.MemoryProposals[0]
	if proposal.ID == "" || proposal.SourceCheckpoint != checkpointID {
		t.Fatalf("proposal should be bound to checkpoint id, got %#v", proposal)
	}
	if !proposal.Approved || proposal.MemoryID != "mem-approved" || proposal.MemoryPath == "" {
		t.Fatalf("review result was not applied to checkpoint proposal: %#v", proposal)
	}
	if len(checkpoint.MemoryIDs) != 1 || checkpoint.MemoryIDs[0] != "mem-approved" {
		t.Fatalf("approved memory id should be attached to checkpoint, got %#v", checkpoint.MemoryIDs)
	}
	if len(worker.specs) != 1 {
		t.Fatalf("expected one worker invocation, got %d", len(worker.specs))
	}
	spec := worker.specs[0]
	if spec.InputCheckpointID == "" || spec.MemoryProposalPolicy != "proposal_only" {
		t.Fatalf("worker should receive explicit checkpoint and proposal-only policy, got checkpoint=%q policy=%q", spec.InputCheckpointID, spec.MemoryProposalPolicy)
	}
}

func TestMergeInputCheckpointsHydratesApprovedMemoryContent(t *testing.T) {
	ss := session.NewStore()
	mm, err := session.NewMemoryManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	memStore, err := mm.GetOrCreateStore("coordinator-approved", "test approved memories")
	if err != nil {
		t.Fatal(err)
	}
	mem, err := memStore.Upsert("research/method.md", "# Reusable Pattern\n\nUse deterministic local experiments.")
	if err != nil {
		t.Fatal(err)
	}

	sessionID := ss.NewSession("researcher", "approved memory checkpoint")
	checkpointID, err := ss.NewCheckpoint(sessionID, &session.Checkpoint{
		SessionID:            sessionID,
		WorkspaceSnapshotRef: "ws-approved",
		Goal:                 "approved memory checkpoint",
		AgentName:            "researcher",
		Success:              true,
		MemoryIDs:            []string{memStore.ID},
		MemoryProposals: []session.MemoryProposalRecord{{
			ID:               "proposal-1",
			Approved:         true,
			MemoryID:         memStore.ID,
			MemoryPath:       mem.Path,
			SourceCheckpoint: "ckpt-upstream",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	engine := NewDAGEngine()
	engine.SetSessionStore(ss)
	engine.SetMemoryManager(mm)
	node := &types.Node{
		ID: "writer",
		Task: types.Task{
			ID:    "writer",
			Input: "write using approved knowledge",
		},
	}

	merged, input, memoryIDs, workspaceRef, err := engine.mergeInputCheckpoints(node, []string{checkpointID}, &phase1RunContext{
		baselineCheckpointID: "baseline",
	})
	if err != nil {
		t.Fatalf("mergeInputCheckpoints returned error: %v", err)
	}
	if workspaceRef != "ws-approved" {
		t.Fatalf("expected workspace snapshot from upstream checkpoint, got %q", workspaceRef)
	}
	if len(memoryIDs) != 1 || memoryIDs[0] != memStore.ID {
		t.Fatalf("expected approved memory id to be inherited, got %#v", memoryIDs)
	}
	if !strings.Contains(input, "[approved-memory]") || !strings.Contains(input, "Use deterministic local experiments.") {
		t.Fatalf("expected approved memory content in merged input, got:\n%s", input)
	}

	found := false
	for key, value := range merged {
		if !strings.Contains(key, ".memory.") {
			continue
		}
		memCtx, ok := value.(map[string]string)
		if ok && memCtx["memory_id"] == memStore.ID && strings.Contains(memCtx["content"], "deterministic local experiments") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected approved memory content in strict namespace context, got %#v", merged)
	}
}
