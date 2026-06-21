package pipeline

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func (e *Engine) evaluateGate(ctx context.Context, stage Stage, output, priorCtx string) gateEvalResult {
	if stage.Gate.Type == "none" || stage.Gate.Prompt == "" {
		return gateEvalResult{Accepted: true, Score: 100}
	}

	criteriaText := ""
	for i, c := range stage.Gate.Criteria {
		criteriaText += fmt.Sprintf("%d. %s\n", i+1, c)
	}

	reviewPrompt := fmt.Sprintf(`%s\n\n--- OUTPUT TO REVIEW ---\n%s\n\n--- CRITERIA ---\n%s\n\nScore 0-100. Format:\nSCORE: <number>\nVERDICT: <PASS or REVISE>\nFEEDBACK: <specific revision instructions>`,
		stage.Gate.Prompt, truncateStr(output, 8000), criteriaText)

	messages := []types.Message{
		{Role: "system", Content: "You are a rigorous quality reviewer. Be specific. Score honestly."},
		{Role: "user", Content: reviewPrompt},
	}

	req := types.LLMRequest{Model: "", Messages: messages, MaxTokens: 2048, Temperature: 0.2}
	resp, err := e.llmClient.Chat(ctx, llm.RouteQuality, req)
	if err != nil {
		log.Printf("[gate] quality route failed: %v; trying primary", err)
		resp, err = e.llmClient.Chat(ctx, llm.RoutePrimary, req)
		if err != nil {
			log.Printf("[gate] primary also failed: %v; auto-accepting", err)
			return gateEvalResult{Accepted: true, Score: 70, Feedback: "Review unavailable; auto-accepted"}
		}
	}

	return parseGateResponse(resp.Content, stage.Gate.Threshold)
}

type gateEvalResult struct {
	Accepted bool
	Score    int
	Feedback string
}

func parseGateResponse(content string, threshold int) gateEvalResult {
	r := gateEvalResult{Score: 50}
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "SCORE:") {
			fmt.Sscanf(line, "SCORE: %d", &r.Score)
		}
		if strings.HasPrefix(line, "VERDICT:") {
			r.Accepted = !strings.Contains(strings.ToUpper(line), "REVISE")
		}
		if strings.HasPrefix(line, "FEEDBACK:") {
			r.Feedback = strings.TrimPrefix(line, "FEEDBACK:")
		}
	}
	if r.Accepted && r.Score < threshold {
		r.Accepted = false
	}
	if !r.Accepted && r.Score >= threshold {
		r.Accepted = true
	}
	return r
}
