package harness

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/tools"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

// CoderHarness generates code via LLM with tool-augmented execution.
//
// Tool loop semantics:
//   - Up to maxRounds. If exhausted, a final synthesis prompt is sent.
//   - One tool call per <tool_call> block (ParseToolCalls enforces this).
//   - Tool errors are reported back to the LLM as feedback; execution continues.
//   - If ALL tools fail in a round, the loop terminates early with error.
//   - write_file is permitted in all rounds; read_file/git_diff are context tools.
type CoderHarness struct {
	client    *llm.Client
	maxRounds int
}

// NewCoderHarness creates a code-writing harness with default 5-round limit.
func NewCoderHarness(client *llm.Client) *CoderHarness {
	return &CoderHarness{client: client, maxRounds: 5}
}

func (h *CoderHarness) Name() string { return "coder" }

func (h *CoderHarness) Run(ctx context.Context, input Input, env Env) (Output, error) {
	if !env.Capabilities.WriteFS {
		return Output{}, fmt.Errorf("coder harness requires WriteFS capability")
	}

	hasTools := len(env.AllowedTools) > 0
	systemPrompt := RenderSystemPrompt(input.SystemPrompt, env)

	messages := []types.Message{
		{Role: "system", Content: h.buildSystemPrompt(systemPrompt, env.AllowedTools)},
		{Role: "user", Content: input.Task.Input},
	}

	totalTokens := 0
	lastModel := ""

	for round := 0; round < h.maxRounds; round++ {
		log.Printf("[coder] round %d/%d 鈥?%d msgs in context", round+1, h.maxRounds, len(messages))

		resp, err := h.client.Chat(ctx, llm.RoutePrimary, types.LLMRequest{
			Model:       env.Model,
			Messages:    messages,
			MaxTokens:   4096,
			Temperature: 0.3,
		})
		if err != nil {
			return Output{}, fmt.Errorf("round %d: %w", round+1, err)
		}
		totalTokens += resp.TokensUsed
		lastModel = resp.Model

		if !hasTools {
			log.Printf("[coder] round %d 鈥?no tools, returning final", round+1)
			return Output{Content: resp.Content, Model: resp.Model, TokensUsed: totalTokens}, nil
		}

		calls := tools.ParseToolCalls(resp.Content)

		if len(calls) == 0 {
			log.Printf("[coder] round %d 鈥?no tool calls, returning final (%d chars)", round+1, len(resp.Content))
			return Output{Content: resp.Content, Model: resp.Model, TokensUsed: totalTokens}, nil
		}

		log.Printf("[coder] round %d 鈥?%d tool call(s) parsed", round+1, len(calls))

		// Append assistant response with tool calls
		messages = append(messages, types.Message{Role: "assistant", Content: resp.Content})

		// Execute each call; collect results
		var toolResults strings.Builder
		failCount := 0

		for _, call := range calls {
			result, execErr := tools.ExecuteToolCall(ctx, env.AllowedTools, call)
			if execErr != nil {
				failCount++
				toolResults.WriteString(fmt.Sprintf("[%s] FAILED: %v\n", call.Name, execErr))
			} else {
				toolResults.WriteString(fmt.Sprintf("[%s] OK:\n%s\n", call.Name, result))
			}
		}

		// If ALL tools failed, bail 鈥?no point feeding empty results
		if failCount == len(calls) {
			log.Printf("[coder] round %d 鈥?all %d tool(s) failed, aborting tool loop", round+1, failCount)
			return Output{
				Content: resp.Content + "\n\n[ALL TOOLS FAILED: " + toolResults.String() + "]",
				Model:   lastModel, TokensUsed: totalTokens,
			}, nil
		}

		// Feed results back for next round
		messages = append(messages, types.Message{Role: "user", Content: toolResults.String()})
	}

	// Max rounds exhausted 鈥?final synthesis
	log.Printf("[coder] max rounds (%d) exhausted 鈥?synthesizing final answer", h.maxRounds)
	resp, err := h.client.Chat(ctx, llm.RoutePrimary, types.LLMRequest{
		Model: env.Model,
		Messages: append(messages, types.Message{
			Role:    "user",
			Content: "You have reached the maximum number of tool-calling rounds. Synthesize your final deliverable now. Include a summary of files you wrote and the git diff of changes.",
		}),
		MaxTokens:   4096,
		Temperature: 0.3,
	})
	if err != nil {
		log.Printf("[coder] final synthesis failed: %v", err)
		return Output{Model: lastModel, TokensUsed: totalTokens}, err
	}

	log.Printf("[coder] final synthesis complete (%d chars, %d tokens)", len(resp.Content), resp.TokensUsed)
	return Output{Content: resp.Content, Model: resp.Model, TokensUsed: totalTokens + resp.TokensUsed}, nil
}

// 鈹€鈹€鈹€ System Prompt Builder 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

func (h *CoderHarness) buildSystemPrompt(base string, allowed []tools.Tool) string {
	var b strings.Builder
	b.WriteString(base)
	b.WriteString("\n\n## Available Tools\n\n")
	b.WriteString("To use a tool, output EXACTLY this block (ONE tool per block):\n\n")
	b.WriteString("<tool_call>\n")
	b.WriteString(`{"name": "<tool_name>", "arguments": {<params>}}`)
	b.WriteString("\n</tool_call>\n\n")

	b.WriteString("### Tools:\n")
	for _, t := range allowed {
		b.WriteString(fmt.Sprintf("- **%s**\n", t.Name()))
	}

	b.WriteString("\n## Rules\n")
	b.WriteString("- You may output one or more `<tool_call>` blocks in a single response, but each block must contain exactly one tool call.\n")
	b.WriteString("- Only call tools listed above.\n")
	b.WriteString("- `read_file` takes {\"path\":\"...\"}.\n")
	b.WriteString("- `write_file` takes {\"path\":\"...\",\"content\":\"...\"}.\n")
	b.WriteString("- `git_diff` takes no arguments.\n")
	b.WriteString("- When the task is complete, output your final answer WITHOUT any `<tool_call>` tags.\n")

	return b.String()
}
