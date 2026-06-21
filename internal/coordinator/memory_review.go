package coordinator

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type MemoryReviewClient interface {
	Chat(ctx context.Context, route llm.Route, req types.LLMRequest) (types.LLMResponse, error)
}

type MemoryReviewer struct {
	client MemoryReviewClient
}

func NewMemoryReviewer(client MemoryReviewClient) *MemoryReviewer {
	return &MemoryReviewer{client: client}
}

func (r *MemoryReviewer) ReviewMemoryProposals(ctx context.Context, mm *session.MemoryManager, storeName string, proposals []session.MemoryProposalRecord) ([]types.MemoryReviewResult, error) {
	return ReviewMemoryProposals(ctx, r.client, mm, storeName, proposals)
}

func ReviewMemoryProposals(ctx context.Context, client MemoryReviewClient, mm *session.MemoryManager, storeName string, proposals []session.MemoryProposalRecord) ([]types.MemoryReviewResult, error) {
	results := make([]types.MemoryReviewResult, 0, len(proposals))
	if len(proposals) == 0 {
		return results, nil
	}
	if mm == nil {
		for _, proposal := range proposals {
			results = append(results, types.MemoryReviewResult{ProposalID: proposal.ID, Approved: false, Reason: "memory manager unavailable"})
		}
		return results, nil
	}

	var ms *session.MemoryStore
	for _, proposal := range proposals {
		approved, reason := approveMemoryProposal(ctx, client, proposal)
		result := types.MemoryReviewResult{ProposalID: proposal.ID, Approved: approved, Reason: reason}
		if approved {
			if ms == nil {
				var err error
				ms, err = mm.GetOrCreateStore(storeName, "Coordinator-approved reusable memories")
				if err != nil {
					return nil, err
				}
			}
			path := fmt.Sprintf("%s/%s.md", safeMemorySegment(proposal.SourceNode), safeMemorySegment(proposal.ID))
			content := fmt.Sprintf("# %s\n\n%s\n\nReusable because: %s\nSource checkpoint: %s\n",
				proposal.Kind, proposal.ContentSummary, proposal.WhyReusable, proposal.SourceCheckpoint)
			if mem, err := ms.Upsert(path, content, "coordinator-approved", proposal.Kind); err == nil {
				result.MemoryID = ms.ID
				result.MemoryPath = mem.Path
			} else {
				result.Approved = false
				result.Reason = "memory write failed: " + err.Error()
			}
		}
		results = append(results, result)
	}
	return results, nil
}

func approveMemoryProposal(ctx context.Context, client MemoryReviewClient, proposal session.MemoryProposalRecord) (bool, string) {
	if client == nil {
		return false, "coordinator review model unavailable"
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	prompt := fmt.Sprintf(`You are the coordinator approving durable memory writes.

Only approve reusable, non-sensitive knowledge that will help future sessions.
Reject task-local, speculative, secret, or low-value memory.

Proposal:
- kind: %s
- source node: %s
- source checkpoint: %s
- summary: %s
- why reusable: %s

Reply exactly:
APPROVE: <reason>
or
REJECT: <reason>`,
		proposal.Kind, proposal.SourceNode, proposal.SourceCheckpoint, proposal.ContentSummary, proposal.WhyReusable)
	resp, err := client.Chat(ctx, llm.RouteQuality, types.LLMRequest{
		Messages: []types.Message{
			{Role: "system", Content: "You are a strict coordinator memory reviewer. Never approve secrets or task-local notes."},
			{Role: "user", Content: prompt},
		},
		MaxTokens:   160,
		Temperature: 0,
	})
	if err != nil {
		return false, "coordinator review failed: " + err.Error()
	}
	answer := strings.TrimSpace(resp.Content)
	upper := strings.ToUpper(answer)
	if strings.HasPrefix(upper, "APPROVE:") {
		return true, strings.TrimSpace(answer[len("APPROVE:"):])
	}
	if strings.HasPrefix(upper, "REJECT:") {
		return false, strings.TrimSpace(answer[len("REJECT:"):])
	}
	return false, "invalid coordinator review response"
}

func safeMemorySegment(value string) string {
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "" {
		return "unknown"
	}
	var b strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '-' || r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	return strings.Trim(b.String(), "-")
}
