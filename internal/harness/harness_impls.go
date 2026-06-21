package harness

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

// 鈹€鈹€鈹€ ShellHarness 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

// ShellHarness runs shell commands with timeout and exit-code capture.
// Capability requirement: ExecuteCommands = true.
type ShellHarness struct {
	client *llm.Client
}

func NewShellHarness(client *llm.Client) *ShellHarness {
	return &ShellHarness{client: client}
}

func (h *ShellHarness) Name() string { return "shell" }

func (h *ShellHarness) Run(ctx context.Context, input Input, env Env) (Output, error) {
	if !env.Capabilities.ExecuteCommands {
		return Output{}, fmt.Errorf("shell harness requires ExecuteCommands capability")
	}

	// Extract the shell command from the task input
	// Simple heuristic: find lines that look like commands or code blocks
	cmdStr := extractCommand(input.Task.Input)

	result, _ := resolveCommandRunner(env).Run(ctx, cmdStr, env.Workspace)
	return Output{
		Content:    fmt.Sprintf("Command: %s\nExit: %d\nStdout: %s\nStderr: %s", cmdStr, result.ExitCode, result.Stdout, result.Stderr),
		TokensUsed: len(cmdStr) / 4,
	}, nil
}

func runShellCmd(ctx context.Context, cmdStr, workDir string) CommandResult {
	if cmdStr == "" {
		return CommandResult{ExitCode: -1, Stderr: "no command found"}
	}

	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "bash", "-c", cmdStr)
	if workDir != "" {
		cmd.Dir = workDir
	}
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = -1
		}
	}

	return CommandResult{
		ExitCode: exitCode,
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
	}
}

type localCommandRunner struct{}

func (localCommandRunner) Run(ctx context.Context, command string, workDir string) (CommandResult, error) {
	return runShellCmd(ctx, command, workDir), nil
}

func resolveCommandRunner(env Env) CommandRunner {
	if env.CommandRunner != nil {
		return env.CommandRunner
	}
	return localCommandRunner{}
}

// extractCommand finds the first shell command in the input.
func extractCommand(input string) string {
	for _, line := range strings.Split(input, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "$ ") {
			return strings.TrimPrefix(line, "$ ")
		}
		if strings.HasPrefix(line, "```bash") || strings.HasPrefix(line, "```sh") {
			continue
		}
	}
	// Fallback: if input is a single line, treat it as a command
	if !strings.Contains(input, "\n") {
		return strings.TrimSpace(input)
	}
	return ""
}

// 鈹€鈹€鈹€ ReviewHarness 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

// ReviewHarness evaluates code/docs against criteria and returns a structured verdict.
// Capability: ReadFS = true, NetworkAccess = true (for LLM call).
type ReviewHarness struct {
	client *llm.Client
}

func NewReviewHarness(client *llm.Client) *ReviewHarness {
	return &ReviewHarness{client: client}
}

func (h *ReviewHarness) Name() string { return "review" }

func (h *ReviewHarness) Run(ctx context.Context, input Input, env Env) (Output, error) {
	// Read the artifact to review (patch, doc, code)
	var artifact string
	if input.Task.Context != nil {
		if a, ok := input.Task.Context["artifact"]; ok {
			artifact = fmt.Sprint(a)
		}
	}
	if artifact == "" {
		artifact = input.Task.Input
	}

	messages := []types.Message{
		{Role: "system", Content: RenderSystemPrompt(input.SystemPrompt, env)},
		{Role: "user", Content: artifact},
	}

	req := types.LLMRequest{
		Model:       env.Model,
		Messages:    messages,
		MaxTokens:   2048,
		Temperature: 0.2,
	}

	resp, err := h.client.Chat(ctx, llm.RouteQuality, req)
	if err != nil {
		return Output{}, err
	}

	return Output{Content: resp.Content, Model: resp.Model, TokensUsed: resp.TokensUsed}, nil
}

// 鈹€鈹€鈹€ TestHarness 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

// TestHarness runs go build/vet/test and reports results.
// Capability: ExecuteCommands = true, ReadFS = true.
type TestHarness struct {
	client *llm.Client
}

func NewTestHarness(client *llm.Client) *TestHarness {
	return &TestHarness{client: client}
}

func (h *TestHarness) Name() string { return "test" }

func (h *TestHarness) Run(ctx context.Context, input Input, env Env) (Output, error) {
	if !env.Capabilities.ExecuteCommands {
		return Output{}, fmt.Errorf("test harness requires ExecuteCommands capability")
	}

	var builder strings.Builder
	builder.WriteString("# Test Results\n\n")
	runner := resolveCommandRunner(env)

	// Run go build
	buildResult := runHarnessCommand(ctx, runner, "go build ./...", env.Workspace)
	builder.WriteString(fmt.Sprintf("## Build\n- Command: `go build ./...`\n- Exit: %d\n- Stdout: %s\n- Stderr: %s\n\n",
		buildResult.ExitCode, buildResult.Stdout, buildResult.Stderr))

	// Run go vet
	vetResult := runHarnessCommand(ctx, runner, "go vet ./...", env.Workspace)
	builder.WriteString(fmt.Sprintf("## Vet\n- Command: `go vet ./...`\n- Exit: %d\n- Stdout: %s\n- Stderr: %s\n\n",
		vetResult.ExitCode, vetResult.Stdout, vetResult.Stderr))

	// Run go test
	testResult := runHarnessCommand(ctx, runner, "go test ./...", env.Workspace)
	builder.WriteString(fmt.Sprintf("## Test\n- Command: `go test ./...`\n- Exit: %d\n- Stdout: %s\n- Stderr: %s\n\n",
		testResult.ExitCode, testResult.Stdout, testResult.Stderr))

	content := builder.String()
	if buildResult.ExitCode != 0 || vetResult.ExitCode != 0 || testResult.ExitCode != 0 {
		return Output{
			Content:    content,
			TokensUsed: len(content) / 4,
			Model:      "local",
		}, fmt.Errorf("test harness failed: build=%d vet=%d test=%d", buildResult.ExitCode, vetResult.ExitCode, testResult.ExitCode)
	}

	return Output{
		Content:    content,
		TokensUsed: len(content) / 4,
		Model:      "local",
	}, nil
}

func runHarnessCommand(ctx context.Context, runner CommandRunner, command string, workDir string) CommandResult {
	result, err := runner.Run(ctx, command, workDir)
	if err == nil {
		return result
	}
	if result.ExitCode == 0 {
		result.ExitCode = -1
	}
	if result.Stderr != "" {
		result.Stderr += "\n"
	}
	result.Stderr += err.Error()
	return result
}

// 鈹€鈹€鈹€ ResearchHarness 鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€鈹€

// ResearchHarness performs deep research via LLM with web search.
type ResearchHarness struct {
	client *llm.Client
}

func NewResearchHarness(client *llm.Client) *ResearchHarness {
	return &ResearchHarness{client: client}
}

func (h *ResearchHarness) Name() string { return "research" }

func (h *ResearchHarness) Run(ctx context.Context, input Input, env Env) (Output, error) {
	messages := []types.Message{
		{Role: "system", Content: RenderSystemPrompt(input.SystemPrompt, env)},
		{Role: "user", Content: input.Task.Input},
	}

	req := types.LLMRequest{
		Model:       env.Model,
		Messages:    messages,
		MaxTokens:   4096,
		Temperature: 0.3,
	}

	resp, err := h.client.Chat(ctx, llm.RoutePrimary, req)
	if err != nil {
		return Output{}, err
	}

	return Output{Content: resp.Content, Model: resp.Model, TokensUsed: resp.TokensUsed}, nil
}

// WritingHarness drafts long-form deliverables through the formal harness path.
// It is distinct from the legacy no-harness LLM path so sandbox_required writer
// nodes can fail closed only for real runtime failures, not missing execution kernels.
type WritingHarness struct {
	client *llm.Client
}

func NewWritingHarness(client *llm.Client) *WritingHarness {
	return &WritingHarness{client: client}
}

func (h *WritingHarness) Name() string { return "writing" }

func (h *WritingHarness) Run(ctx context.Context, input Input, env Env) (Output, error) {
	messages := []types.Message{
		{Role: "system", Content: RenderSystemPrompt(input.SystemPrompt, env)},
		{Role: "user", Content: input.Task.Input},
	}

	req := types.LLMRequest{
		Model:       env.Model,
		Messages:    messages,
		MaxTokens:   4096,
		Temperature: 0.3,
	}

	resp, err := h.client.Chat(ctx, llm.RouteQuality, req)
	if err != nil {
		return Output{}, err
	}

	return Output{Content: resp.Content, Model: resp.Model, TokensUsed: resp.TokensUsed}, nil
}
