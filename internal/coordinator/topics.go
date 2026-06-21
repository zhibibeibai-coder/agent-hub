package coordinator

import (
	"context"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

// extractSubTopics uses a cheap LLM call to break the goal into parallel sub-topics.
func (c *DefaultCoordinator) extractSubTopics(ctx context.Context, goal string) ([]string, error) {
	messages := []types.Message{
		{
			Role: "system",
			Content: `You are a research planner. Given a research goal, break it into 3 distinct sub-topics that can be researched independently in parallel.

Rules:
- Each sub-topic must be self-contained (no dependencies on other sub-topics)
- Sub-topics should cover different angles of the main goal
- Output ONLY the 3 sub-topics, one per line, no numbering, no extra text
- Each line should be a concise topic description (1 sentence)

Example:
Goal: "Compare AI agent frameworks"
Output:
Architecture comparison of LangGraph vs AutoGen
Performance benchmarks of multi-agent communication protocols
Real-world production deployment patterns`,
		},
		{Role: "user", Content: goal},
	}

	req := types.LLMRequest{
		Model:       "",
		Messages:    messages,
		MaxTokens:   512,
		Temperature: 0.3,
	}

	resp, err := c.client.Chat(ctx, llm.RoutePrimary, req)
	if err != nil {
		return []string{
			goal + " - angle 1: overview and background",
			goal + " - angle 2: technical deep-dive",
			goal + " - angle 3: practical applications and future trends",
		}, nil
	}

	lines := strings.Split(strings.TrimSpace(resp.Content), "\n")
	topics := make([]string, 0, 3)
	for _, line := range lines {
		line = strings.TrimSpace(line)
		line = strings.TrimLeft(line, "0123456789.)-* \t")
		if line != "" && len(topics) < 3 {
			topics = append(topics, line)
		}
	}

	if len(topics) == 0 {
		topics = append(topics, goal)
	}

	return topics, nil
}
