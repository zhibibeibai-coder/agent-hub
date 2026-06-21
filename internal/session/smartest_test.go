package session

import (
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestGetSmartestPrefersSuccessfulSemanticCandidateOverHighTokenFailure(t *testing.T) {
	store := NewStore()
	failed := recordSmartestSession(t, store, "coder", "large failed branch", SessionMetrics{
		Tokens:   9000,
		Model:    "big-model",
		Duration: time.Second,
		Success:  false,
	})
	success := recordSmartestSession(t, store, "coder", "useful branch", SessionMetrics{
		Tokens:   800,
		Model:    "stable-model",
		Duration: 2 * time.Second,
		Success:  true,
	})

	got := store.GetSmartest("coder")

	if got == nil || got.ID != success {
		t.Fatalf("expected successful session %s over failed high-token %s, got %#v", success, failed, got)
	}
	score := store.SmartestScoreForNode(got)
	if score.Score <= 0 || score.Reason == "" {
		t.Fatalf("expected explainable positive score, got %#v", score)
	}
}

func TestGetSmartestUsesFeedbackAndMemoryEvidence(t *testing.T) {
	store := NewStore()
	rejected := recordSmartestSession(t, store, "reviewer", "verbose but disliked", SessionMetrics{
		Tokens:  4000,
		Model:   "noisy-model",
		Success: true,
	})
	preferred := recordSmartestSession(t, store, "reviewer", "short but approved", SessionMetrics{
		Tokens:  400,
		Model:   "trusted-model",
		Success: true,
	})
	store.GetNode(preferred).State.MemoryIDs = []string{"mem-review"}
	store.RecordTokenFeedback(TokenFeedback{Role: "reviewer", Model: "noisy-model", Sentiment: "negative"})
	store.RecordTokenFeedback(TokenFeedback{Role: "reviewer", Model: "trusted-model", Sentiment: "positive"})

	got := store.GetSmartest("reviewer")

	if got == nil || got.ID != preferred {
		t.Fatalf("expected feedback/memory candidate %s over token-heavy %s, got %#v", preferred, rejected, got)
	}
	score := store.SmartestScoreForNode(got)
	if score.Score <= store.SmartestScoreForNode(store.GetNode(rejected)).Score {
		t.Fatalf("expected preferred score to win, preferred=%#v rejected=%#v", score, store.SmartestScoreForNode(store.GetNode(rejected)))
	}
}

func TestGetSmartestCheckpointRejectsFailedHighTokenCheckpoint(t *testing.T) {
	store := NewStore()
	failedSession := store.NewSession("researcher", "failed")
	failedID, err := store.NewCheckpoint(failedSession, &Checkpoint{
		SessionID:      failedSession,
		AgentName:      "researcher",
		Goal:           "failed",
		ModelUsed:      "big-model",
		TokensUsed:     10000,
		DurationMillis: 100,
		Success:        false,
	})
	if err != nil {
		t.Fatal(err)
	}
	successSession := store.NewSession("researcher", "good")
	successID, err := store.NewCheckpoint(successSession, &Checkpoint{
		SessionID:      successSession,
		AgentName:      "researcher",
		Goal:           "good",
		ModelUsed:      "stable-model",
		TokensUsed:     500,
		DurationMillis: 100,
		Success:        true,
		MemoryIDs:      []string{"mem-a"},
	})
	if err != nil {
		t.Fatal(err)
	}

	got := store.GetSmartestCheckpoint("researcher")

	if got == nil || got.ID != successID || got.ID == failedID {
		t.Fatalf("expected successful checkpoint %s over failed %s, got %#v", successID, failedID, got)
	}
}

func TestGetSmartestUsesGoalFitAndResultEvidenceOverTokenBulk(t *testing.T) {
	store := NewStore()
	noisy := recordSmartestSessionWithResults(t, store, "researcher", "compare vector database latency", nil, SessionMetrics{
		Tokens:  9000,
		Model:   "bulk-model",
		Success: true,
	})
	focused := recordSmartestSessionWithResults(t, store, "researcher", "compare vector database latency", map[string]string{
		"summary":  "vector database latency comparison with p95 numbers",
		"evidence": "latency benchmark table and caveats",
	}, SessionMetrics{
		Tokens:  600,
		Model:   "focused-model",
		Success: true,
	})

	got := store.GetSmartest("researcher")

	if got == nil || got.ID != focused || got.ID == noisy {
		t.Fatalf("expected focused evidence-rich session %s over noisy token-heavy %s, got %#v", focused, noisy, got)
	}
	score := store.SmartestScoreForNode(got)
	if !strings.Contains(score.Reason, "goal_fit=") || !strings.Contains(score.Reason, "task_results=2") {
		t.Fatalf("expected goal-fit and task-result score reasons, got %#v", score)
	}
}

func TestGetSmartestCheckpointUsesArtifactAndApprovedMemoryEvidence(t *testing.T) {
	store := NewStore()
	thinSession := store.NewSession("writer", "ship release notes")
	thinID, err := store.NewCheckpoint(thinSession, &Checkpoint{
		SessionID:  thinSession,
		AgentName:  "writer",
		Goal:       "ship release notes",
		ModelUsed:  "verbose-model",
		TokensUsed: 9000,
		Success:    true,
	})
	if err != nil {
		t.Fatal(err)
	}
	richSession := store.NewSession("writer", "ship release notes")
	richID, err := store.NewCheckpoint(richSession, &Checkpoint{
		SessionID:  richSession,
		AgentName:  "writer",
		Goal:       "ship release notes",
		ModelUsed:  "precise-model",
		TokensUsed: 700,
		Success:    true,
		TaskResults: map[string]string{
			"draft": "release notes shipped with migration caveats",
		},
		ArtifactRefs: map[string]types.ArtifactRef{
			"release-notes.md": {Name: "release-notes.md", Backend: "file", Ref: "file:/tmp/release-notes.md", SHA256: "abc123"},
		},
		MemoryProposals: []MemoryProposalRecord{{
			Kind:        "release-pattern",
			Approved:    true,
			MemoryID:    "mem-release",
			MemoryPath:  "memory/release.md",
			WhyReusable: "captures release checklist",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	got := store.GetSmartestCheckpoint("writer")

	if got == nil || got.ID != richID || got.ID == thinID {
		t.Fatalf("expected evidence-rich checkpoint %s over thin high-token %s, got %#v", richID, thinID, got)
	}
	score := store.SmartestScoreForCheckpoint(got)
	if !strings.Contains(score.Reason, "artifact_refs=1") ||
		!strings.Contains(score.Reason, "task_results=1") ||
		!strings.Contains(score.Reason, "approved_memory=1") {
		t.Fatalf("expected artifact/task/memory score reasons, got %#v", score)
	}
}

func recordSmartestSession(t *testing.T, store *Store, agent, goal string, metrics SessionMetrics) string {
	return recordSmartestSessionWithResults(t, store, agent, goal, map[string]string{"summary": goal}, metrics)
}

func recordSmartestSessionWithResults(t *testing.T, store *Store, agent, goal string, taskResults map[string]string, metrics SessionMetrics) string {
	t.Helper()
	id := store.NewSession(agent, goal)
	if err := store.Record(id, nil, taskResults, metrics); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Snapshot(id, "candidate"); err != nil {
		t.Fatal(err)
	}
	return id
}
