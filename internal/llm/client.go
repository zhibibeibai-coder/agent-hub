// Package llm provides a unified client for multiple LLM backends.
package llm

import (
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Route int

const (
	RoutePrimary Route = iota
	RouteBackup
	RouteQuality
)

type Client struct {
	httpClient *http.Client

	mimoURL     string
	mimoKey     string
	deepseekURL string
	deepseekKey string
	claudeURL   string
	claudeKey   string
	gptURL      string
	gptKey      string

	requests atomic.Int64
	tokens   atomic.Int64
	failures map[string]*atomic.Int64
	mu       sync.RWMutex
	breakers map[string]*modelBreaker
}

type modelBreaker struct {
	failures    atomic.Int64
	lastFailure atomic.Value
	open        atomic.Bool
}

type Config struct {
	MiMoAPIKey      string
	MiMoBaseURL     string
	DeepSeekAPIKey  string
	DeepSeekBaseURL string
	ClaudeAPIKey    string
	ClaudeBaseURL   string
	GPTAPIKey       string
	GPTBaseURL      string
}

func NewClient(cfg Config) *Client {
	if cfg.MiMoBaseURL == "" {
		cfg.MiMoBaseURL = "https://api.xiaomimimo.com/anthropic"
	}
	if cfg.DeepSeekBaseURL == "" {
		cfg.DeepSeekBaseURL = "https://api.deepseek.com"
	}
	if cfg.ClaudeBaseURL == "" {
		cfg.ClaudeBaseURL = "https://api.anthropic.com"
	}
	if cfg.GPTBaseURL == "" {
		cfg.GPTBaseURL = "https://api.openai.com"
	}

	c := &Client{
		httpClient:  &http.Client{Timeout: 120 * time.Second},
		mimoURL:     strings.TrimRight(cfg.MiMoBaseURL, "/") + "/v1/messages",
		mimoKey:     cfg.MiMoAPIKey,
		deepseekURL: strings.TrimRight(cfg.DeepSeekBaseURL, "/") + "/v1/chat/completions",
		deepseekKey: cfg.DeepSeekAPIKey,
		claudeURL:   strings.TrimRight(cfg.ClaudeBaseURL, "/") + "/v1/messages",
		claudeKey:   cfg.ClaudeAPIKey,
		gptURL:      strings.TrimRight(cfg.GPTBaseURL, "/") + "/v1/chat/completions",
		gptKey:      cfg.GPTAPIKey,
		failures:    make(map[string]*atomic.Int64),
		breakers:    make(map[string]*modelBreaker),
	}
	for _, m := range []string{"mimo", "deepseek", "claude", "gpt"} {
		c.failures[m] = &atomic.Int64{}
		c.breakers[m] = &modelBreaker{}
	}
	return c
}

func (c *Client) Stats() map[string]any {
	return map[string]any{
		"total_requests": c.requests.Load(),
		"total_tokens":   c.tokens.Load(),
		"failures": map[string]int64{
			"mimo":     c.failures["mimo"].Load(),
			"deepseek": c.failures["deepseek"].Load(),
			"claude":   c.failures["claude"].Load(),
			"gpt":      c.failures["gpt"].Load(),
		},
	}
}
