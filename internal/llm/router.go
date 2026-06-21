package llm

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func (c *Client) Chat(ctx context.Context, route Route, req types.LLMRequest) (types.LLMResponse, error) {
	switch route {
	case RoutePrimary:
		return c.primaryWithBackup(ctx, req)
	case RouteBackup:
		return c.callDeepSeek(ctx, req)
	case RouteQuality:
		return c.qualityWithBackup(ctx, req)
	default:
		return c.primaryWithBackup(ctx, req)
	}
}

func (c *Client) primaryWithBackup(ctx context.Context, req types.LLMRequest) (types.LLMResponse, error) {
	if c.mimoKey != "" && c.isAvailable("mimo") {
		resp, err := c.callMiMo(ctx, req)
		if err == nil {
			return resp, nil
		}
		c.recordFailure("mimo")
	}

	if c.deepseekKey != "" && c.isAvailable("deepseek") {
		resp, err := c.callDeepSeek(ctx, req)
		if err == nil {
			return resp, nil
		}
		c.recordFailure("deepseek")
	}

	return types.LLMResponse{}, fmt.Errorf("all primary backends exhausted")
}

func (c *Client) qualityWithBackup(ctx context.Context, req types.LLMRequest) (types.LLMResponse, error) {
	if c.claudeKey != "" && c.isAvailable("claude") {
		resp, err := c.callClaude(ctx, req)
		if err == nil {
			return resp, nil
		}
		c.recordFailure("claude")
	}

	if c.gptKey != "" && c.isAvailable("gpt") {
		resp, err := c.callGPT(ctx, req)
		if err == nil {
			return resp, nil
		}
		c.recordFailure("gpt")
	}

	log.Printf("[llm] quality backends unavailable, falling back to primary route")
	return c.primaryWithBackup(ctx, req)
}

func (c *Client) callMiMo(ctx context.Context, req types.LLMRequest) (types.LLMResponse, error) {
	body := map[string]any{
		"model":      orDefault(req.Model, "mimo-v2.5-pro"),
		"max_tokens": orDefaultInt(req.MaxTokens, 4096),
		"messages":   toAnthropicMessages(req.Messages),
	}
	return c.doAnthropicCall(ctx, c.mimoURL, c.mimoKey, "mimo", body)
}

func (c *Client) callClaude(ctx context.Context, req types.LLMRequest) (types.LLMResponse, error) {
	body := map[string]any{
		"model":      orDefault(req.Model, "claude-sonnet-4-20250514"),
		"max_tokens": orDefaultInt(req.MaxTokens, 4096),
		"messages":   toAnthropicMessages(req.Messages),
	}
	return c.doAnthropicCall(ctx, c.claudeURL, c.claudeKey, "claude", body)
}

func (c *Client) callDeepSeek(ctx context.Context, req types.LLMRequest) (types.LLMResponse, error) {
	body := map[string]any{
		"model":    orDefault(req.Model, "deepseek-chat"),
		"messages": toOpenAIMessages(req.Messages),
	}
	return c.doOpenAICall(ctx, c.deepseekURL, c.deepseekKey, "deepseek", body)
}

func (c *Client) callGPT(ctx context.Context, req types.LLMRequest) (types.LLMResponse, error) {
	body := map[string]any{
		"model":    orDefault(req.Model, "gpt-5.5"),
		"messages": toOpenAIMessages(req.Messages),
	}
	return c.doOpenAICall(ctx, c.gptURL, c.gptKey, "gpt", body)
}

func (c *Client) isAvailable(model string) bool {
	b, ok := c.breakers[model]
	if !ok {
		return true
	}
	if !b.open.Load() {
		return true
	}
	lastFail, _ := b.lastFailure.Load().(time.Time)
	if time.Since(lastFail) > 30*time.Second {
		b.open.Store(false)
		return true
	}
	return false
}

func (c *Client) recordFailure(model string) {
	if f, ok := c.failures[model]; ok {
		f.Add(1)
	}
	if b, ok := c.breakers[model]; ok {
		b.failures.Add(1)
		b.lastFailure.Store(time.Now())
		if b.failures.Load() >= 5 {
			b.open.Store(true)
		}
	}
}
