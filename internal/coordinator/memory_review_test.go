package coordinator

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type fakeMemoryReviewClient struct {
	reply func(types.LLMRequest) (string, error)
}

func (c fakeMemoryReviewClient) Chat(ctx context.Context, route llm.Route, req types.LLMRequest) (types.LLMResponse, error) {
	if c.reply == nil {
		return types.LLMResponse{Content: "REJECT: default"}, nil
	}
	content, err := c.reply(req)
	if err != nil {
		return types.LLMResponse{}, err
	}
	return types.LLMResponse{Content: content, Model: "fake-reviewer"}, nil
}

func TestReviewMemoryProposalsWritesOnlyApprovedProposals(t *testing.T) {
	mm, err := session.NewMemoryManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	client := fakeMemoryReviewClient{reply: func(req types.LLMRequest) (string, error) {
		body := req.Messages[len(req.Messages)-1].Content
		if strings.Contains(body, "safe reusable pattern") {
			return "APPROVE: reusable project invariant", nil
		}
		return "REJECT: task-local note", nil
	}}

	results, err := ReviewMemoryProposals(context.Background(), client, mm, "approved", []session.MemoryProposalRecord{
		{
			ID:               "proposal-1",
			SourceNode:       "research#1",
			SourceCheckpoint: "ckpt-1",
			Kind:             "pattern",
			ContentSummary:   "safe reusable pattern",
			WhyReusable:      "applies to future DAG workers",
		},
		{
			ID:               "proposal-2",
			SourceNode:       "scratch",
			SourceCheckpoint: "ckpt-2",
			Kind:             "note",
			ContentSummary:   "temporary local note",
			WhyReusable:      "only useful now",
		},
	})
	if err != nil {
		t.Fatalf("ReviewMemoryProposals returned error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if !results[0].Approved || results[0].MemoryID == "" || results[0].MemoryPath == "" {
		t.Fatalf("first proposal should be approved and written, got %#v", results[0])
	}
	if results[1].Approved || results[1].MemoryID != "" || results[1].MemoryPath != "" {
		t.Fatalf("second proposal should be rejected without memory refs, got %#v", results[1])
	}

	stores := mm.ListStores()
	if len(stores) != 1 {
		t.Fatalf("expected one memory store for approved proposal, got %d", len(stores))
	}
	memories := stores[0].ListAll()
	if len(memories) != 1 {
		t.Fatalf("expected one memory entry, got %d", len(memories))
	}
	if !strings.Contains(memories[0].Content, "safe reusable pattern") {
		t.Fatalf("memory content did not contain approved proposal summary: %q", memories[0].Content)
	}
}

func TestReviewMemoryProposalsDoesNotCreateStoreWhenAllRejected(t *testing.T) {
	mm, err := session.NewMemoryManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	client := fakeMemoryReviewClient{reply: func(req types.LLMRequest) (string, error) {
		return "REJECT: not reusable", nil
	}}

	results, err := ReviewMemoryProposals(context.Background(), client, mm, "approved", []session.MemoryProposalRecord{{
		ID:             "proposal-1",
		SourceNode:     "worker",
		Kind:           "note",
		ContentSummary: "task-local scratch",
		WhyReusable:    "none",
	}})
	if err != nil {
		t.Fatalf("ReviewMemoryProposals returned error: %v", err)
	}
	if len(results) != 1 || results[0].Approved {
		t.Fatalf("expected one rejected result, got %#v", results)
	}
	if stores := mm.ListStores(); len(stores) != 0 {
		t.Fatalf("rejected proposals must not create memory stores, got %d", len(stores))
	}
}

func TestReviewMemoryProposalsRejectsInvalidOrFailedReviewerResponses(t *testing.T) {
	mm, err := session.NewMemoryManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	results, err := ReviewMemoryProposals(context.Background(), fakeMemoryReviewClient{reply: func(req types.LLMRequest) (string, error) {
		return "maybe useful", nil
	}}, mm, "approved", []session.MemoryProposalRecord{{ID: "invalid", Kind: "note"}})
	if err != nil {
		t.Fatalf("invalid response should not return top-level error: %v", err)
	}
	if len(results) != 1 || results[0].Approved || !strings.Contains(results[0].Reason, "invalid") {
		t.Fatalf("invalid reviewer response should reject proposal, got %#v", results)
	}

	results, err = ReviewMemoryProposals(context.Background(), fakeMemoryReviewClient{reply: func(req types.LLMRequest) (string, error) {
		return "", errors.New("model offline")
	}}, mm, "approved", []session.MemoryProposalRecord{{ID: "failed", Kind: "note"}})
	if err != nil {
		t.Fatalf("reviewer failure should not return top-level error: %v", err)
	}
	if len(results) != 1 || results[0].Approved || !strings.Contains(results[0].Reason, "model offline") {
		t.Fatalf("failed reviewer should reject proposal with reason, got %#v", results)
	}
	if stores := mm.ListStores(); len(stores) != 0 {
		t.Fatalf("invalid or failed reviews must not write memory, got %d stores", len(stores))
	}
}
