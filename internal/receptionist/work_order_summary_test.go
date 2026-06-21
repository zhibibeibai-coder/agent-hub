package receptionist

import (
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestRenderWorkOrderSummaryUsesCurrentEvidence(t *testing.T) {
	task := &WorkOrder{
		ID:                   7,
		Status:               "running",
		TaskType:             "deep-research",
		Route:                "dag:three-way-research",
		Summary:              "research branches are in progress",
		BaselineCheckpointID: "ckpt-0",
		NodeCheckpoints:      map[string]string{"research_a": "ckpt-a"},
		Artifacts:            map[string]string{"report": "outputs/report.md"},
		NodeArtifactRefs: map[string]map[string]types.ArtifactRef{
			"research_a": {"notes": {Name: "notes", Backend: "file", Ref: "file:notes.md"}},
		},
		NodeMemoryProposals: map[string][]types.MemoryProposal{"research_a": {{Kind: "fact"}}},
		MemoryReviews:       []types.MemoryReviewResult{{ProposalID: "p1", Approved: false}},
		NodeRuns: map[string]orchestrator.NodeRunRecord{
			"research_a": {
				NodeID:             "research_a",
				Status:             "completed",
				WorkerName:         "sandbox-a",
				Backend:            types.BackendSandbox,
				RequireSandbox:     true,
				OutputCheckpointID: "ckpt-a",
				Duration:           time.Second,
				Worktree: types.WorktreeReport{
					Enabled: true,
					Status:  "merged",
					Branch:  "agent-hub/software-watch/code-a",
					Merged:  true,
				},
			},
			"research_b": {
				NodeID:     "research_b",
				Status:     "failed",
				WorkerName: "sandbox-b",
				Backend:    types.BackendSandbox,
				Error:      "source unavailable",
			},
		},
	}

	out := RenderWorkOrderSummary(task)
	for _, want := range []string{
		"Current results for task #7",
		"node_progress: completed=1 | failed=1",
		"evidence: checkpoints=1",
		"baseline_checkpoint: ckpt-0",
		"worktrees:",
		"research_a: status=merged | merged=true | branch=agent-hub/software-watch/code-a",
		"research_b: status=failed",
		"next_action: monitor progress",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("summary missing %q:\n%s", want, out)
		}
	}
}
