package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func (c *Client) doAnthropicCall(ctx context.Context, url, key, modelName string, body map[string]any) (types.LLMResponse, error) {
	c.requests.Add(1)

	payload, _ := json.Marshal(body)
	httpReq, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(payload))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", key)
	httpReq.Header.Set("anthropic-version", "2023-06-01")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return types.LLMResponse{}, fmt.Errorf("%s http: %w", modelName, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return types.LLMResponse{}, fmt.Errorf("%s %d: %s", modelName, resp.StatusCode, string(body[:min(len(body), 200)]))
	}

	var ar struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&ar); err != nil {
		return types.LLMResponse{}, fmt.Errorf("%s parse: %w", modelName, err)
	}

	content := ""
	for _, block := range ar.Content {
		if block.Type == "text" {
			content += block.Text
		}
	}

	tokens := ar.Usage.InputTokens + ar.Usage.OutputTokens
	c.tokens.Add(int64(tokens))
	return types.LLMResponse{Content: content, Model: modelName, TokensUsed: tokens}, nil
}

func (c *Client) doOpenAICall(ctx context.Context, url, key, modelName string, body map[string]any) (types.LLMResponse, error) {
	c.requests.Add(1)

	payload, _ := json.Marshal(body)
	httpReq, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(payload))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+key)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return types.LLMResponse{}, fmt.Errorf("%s http: %w", modelName, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		snippet := string(body[:min(len(body), 300)])
		if strings.Contains(resp.Header.Get("Content-Type"), "text/event-stream") {
			content := extractSSEContent(snippet)
			if content != "" {
				return types.LLMResponse{Content: content, Model: modelName, TokensUsed: len(content) / 4}, nil
			}
		}
		return types.LLMResponse{}, fmt.Errorf("%s %d: %s", modelName, resp.StatusCode, snippet)
	}

	var or struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			TotalTokens int `json:"total_tokens"`
		} `json:"usage"`
	}

	rawBody, _ := io.ReadAll(resp.Body)
	if err := json.Unmarshal(rawBody, &or); err != nil {
		content := extractSSEContent(string(rawBody))
		if content != "" {
			return types.LLMResponse{Content: content, Model: modelName, TokensUsed: len(content) / 4}, nil
		}
		return types.LLMResponse{}, fmt.Errorf("%s parse: %w", modelName, err)
	}

	content := ""
	if len(or.Choices) > 0 {
		content = or.Choices[0].Message.Content
	}

	c.tokens.Add(int64(or.Usage.TotalTokens))
	return types.LLMResponse{Content: content, Model: modelName, TokensUsed: or.Usage.TotalTokens}, nil
}

func extractSSEContent(raw string) string {
	var content strings.Builder
	scanner := bufio.NewScanner(strings.NewReader(raw))
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := strings.TrimPrefix(line, "data: ")
		if data == "[DONE]" {
			continue
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}
		for _, choice := range chunk.Choices {
			content.WriteString(choice.Delta.Content)
		}
	}
	return content.String()
}

func toAnthropicMessages(msgs []types.Message) []map[string]any {
	out := make([]map[string]any, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, map[string]any{"role": m.Role, "content": m.Content})
	}
	return out
}

func toOpenAIMessages(msgs []types.Message) []map[string]any {
	out := make([]map[string]any, 0, len(msgs))
	for _, m := range msgs {
		out = append(out, map[string]any{"role": m.Role, "content": m.Content})
	}
	return out
}

func orDefault(val, def string) string {
	if val == "" {
		return def
	}
	return val
}

func orDefaultInt(val, def int) int {
	if val == 0 {
		return def
	}
	return val
}
