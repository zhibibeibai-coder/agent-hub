package receptionist

import (
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestRenderWorkOrderMailboxGroupsTaskStates(t *testing.T) {
	snapshot := WorkOrderSnapshot{
		Tasks: []*WorkOrder{
			{
				ID:              1,
				Goal:            "write paper",
				Status:          "completed",
				Summary:         "done",
				Artifacts:       map[string]string{"paper": "paper.md"},
				NodeArtifacts:   map[string]map[string]string{"write": {"paper": "paper.md"}},
				SessionID:       "session-1",
				NodeCheckpoints: map[string]string{"write": "ckpt-1"},
				MemoryReviews:   []types.MemoryReviewResult{{ProposalID: "memprop-1", Approved: true}},
				Timeline:        []WorkOrderTimelineEvent{{At: time.Now(), Kind: "status_changed", Status: "completed"}},
			},
			{ID: 2, Goal: "run experiment", Status: "failed", Err: "sandbox unavailable"},
			{ID: 3, Goal: "deploy report", Status: "waiting", WaitingOn: "deployment has external side effects"},
			{ID: 4, Goal: "continue research", Status: "running", Summary: "searching"},
			{ID: 5, Goal: "queued follow-up", Status: "queued"},
		},
	}

	out := RenderWorkOrderMailbox(snapshot)
	for _, want := range []string{
		"completed: 1 | failed: 1 | waiting: 1 | running: 1 | queued: 1",
		"Completed",
		"Failed / Needs Inspection",
		"Waiting For Approval",
		"artifacts: 1 recorded",
		"node_artifacts: 1 node(s)",
		"memory_reviews: 1 total, 1 approved",
		"latest_event: status_changed status=completed",
		"waiting_on: deployment has external side effects",
		"error: sandbox unavailable",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("mailbox output missing %q:\n%s", want, out)
		}
	}
}
