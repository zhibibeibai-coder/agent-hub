package harness

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/tools"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestCoderHarness_ToolLoop_EndToEnd(t *testing.T) {
	workspace := t.TempDir()
	writeFile(t, filepath.Join(workspace, "main.go"), "package main\n\nfunc main() {}\n")

	initGitRepo(t, workspace)

	responses := []string{
		"<tool_call>\n{\"name\":\"read_file\",\"arguments\":{\"path\":\"main.go\"}}\n</tool_call>",
		"<tool_call>\n{\"name\":\"write_file\",\"arguments\":{\"path\":\"main.go\",\"content\":\"package main\\n\\nimport \\\"fmt\\\"\\n\\nfunc main() {\\n\\tfmt.Println(\\\"hello\\\")\\n}\\n\"}}\n</tool_call>",
		"<tool_call>\n{\"name\":\"git_diff\",\"arguments\":{}}\n</tool_call>",
		"Done. Updated main.go to print hello and verified the diff.",
	}

	var (
		mu       sync.Mutex
		requests [][]types.Message
	)

	server := newFakeLLMServer(t, responses, &requests, &mu)
	defer server.Close()

	client := llm.NewClient(llm.Config{
		DeepSeekAPIKey:  "test-key",
		DeepSeekBaseURL: server.URL,
	})
	h := NewCoderHarness(client)

	output, err := h.Run(context.Background(), Input{
		Task: types.Task{
			ID:    "coder-e2e",
			Input: "Update main.go to print hello.",
		},
		SystemPrompt: "You are a coding agent.",
	}, Env{
		Workspace: workspace,
		AllowedTools: []tools.Tool{
			tools.NewReadFileTool(workspace),
			tools.NewWriteFileTool(workspace),
			tools.NewGitDiffTool(workspace),
		},
		Capabilities: Capabilities{
			ReadFS:  true,
			WriteFS: true,
		},
	})
	if err != nil {
		t.Fatalf("coder harness failed: %v", err)
	}

	if !strings.Contains(output.Content, "Updated main.go") {
		t.Fatalf("expected final answer in output, got: %q", output.Content)
	}
	if output.TokensUsed != 40 {
		t.Fatalf("expected 40 tokens across 4 rounds, got %d", output.TokensUsed)
	}

	gotFile := readFile(t, filepath.Join(workspace, "main.go"))
	if !strings.Contains(gotFile, `fmt.Println("hello")`) {
		t.Fatalf("expected updated main.go, got:\n%s", gotFile)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(requests) != 4 {
		t.Fatalf("expected 4 llm requests, got %d", len(requests))
	}
	if !containsMessage(requests[1], "[read_file] OK:") {
		t.Fatalf("expected round 2 context to include read_file result")
	}
	if !containsMessage(requests[2], "[write_file] OK:") {
		t.Fatalf("expected round 3 context to include write_file result")
	}
	if !containsMessage(requests[3], "[git_diff] OK:") {
		t.Fatalf("expected round 4 context to include git_diff result")
	}
}

func TestCoderHarness_ToolLoop_ToolFailureThenRecovery(t *testing.T) {
	workspace := t.TempDir()
	writeFile(t, filepath.Join(workspace, "main.go"), "package main\n\nfunc main() {}\n")
	initGitRepo(t, workspace)

	responses := []string{
		"<tool_call>\n{\"name\":\"read_file\",\"arguments\":{\"path\":\"missing.go\"}}\n</tool_call>\n<tool_call>\n{\"name\":\"read_file\",\"arguments\":{\"path\":\"main.go\"}}\n</tool_call>",
		"Recovered after reading the correct file.",
	}

	var (
		mu       sync.Mutex
		requests [][]types.Message
	)
	server := newFakeLLMServer(t, responses, &requests, &mu)
	defer server.Close()

	output, err := newHarnessWithServer(t, server.URL).Run(context.Background(), Input{
		Task:         types.Task{ID: "coder-recovery", Input: "Inspect the file."},
		SystemPrompt: "You are a coding agent.",
	}, testEnv(workspace))
	if err != nil {
		t.Fatalf("coder harness failed: %v", err)
	}
	if !strings.Contains(output.Content, "Recovered after reading the correct file.") {
		t.Fatalf("unexpected final content: %q", output.Content)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(requests) != 2 {
		t.Fatalf("expected 2 llm requests, got %d", len(requests))
	}
	if !containsMessage(requests[1], "[read_file] FAILED:") {
		t.Fatalf("expected round 2 context to include tool failure feedback")
	}
	if !containsMessage(requests[1], "[read_file] OK:") {
		t.Fatalf("expected round 2 context to include successful tool result")
	}
}

func TestCoderHarness_ToolLoop_AllToolsFailed(t *testing.T) {
	workspace := t.TempDir()
	writeFile(t, filepath.Join(workspace, "main.go"), "package main\n\nfunc main() {}\n")

	responses := []string{
		"<tool_call>\n{\"name\":\"read_file\",\"arguments\":{\"path\":\"missing.go\"}}\n</tool_call>",
	}

	var (
		mu       sync.Mutex
		requests [][]types.Message
	)
	server := newFakeLLMServer(t, responses, &requests, &mu)
	defer server.Close()

	output, err := newHarnessWithServer(t, server.URL).Run(context.Background(), Input{
		Task:         types.Task{ID: "coder-all-failed", Input: "Inspect the file."},
		SystemPrompt: "You are a coding agent.",
	}, testEnv(workspace))
	if err != nil {
		t.Fatalf("coder harness failed: %v", err)
	}
	if !strings.Contains(output.Content, "[ALL TOOLS FAILED:") {
		t.Fatalf("expected all-tools-failed marker, got: %q", output.Content)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(requests) != 1 {
		t.Fatalf("expected early stop after 1 llm request, got %d", len(requests))
	}
}

func TestCoderHarness_ToolLoop_MaxRoundsTriggersSynthesis(t *testing.T) {
	workspace := t.TempDir()
	writeFile(t, filepath.Join(workspace, "main.go"), "package main\n\nfunc main() {}\n")
	initGitRepo(t, workspace)

	responses := []string{
		"<tool_call>\n{\"name\":\"read_file\",\"arguments\":{\"path\":\"main.go\"}}\n</tool_call>",
		"<tool_call>\n{\"name\":\"read_file\",\"arguments\":{\"path\":\"main.go\"}}\n</tool_call>",
		"<tool_call>\n{\"name\":\"read_file\",\"arguments\":{\"path\":\"main.go\"}}\n</tool_call>",
		"<tool_call>\n{\"name\":\"read_file\",\"arguments\":{\"path\":\"main.go\"}}\n</tool_call>",
		"<tool_call>\n{\"name\":\"read_file\",\"arguments\":{\"path\":\"main.go\"}}\n</tool_call>",
		"Final synthesis after max rounds.",
	}

	var (
		mu       sync.Mutex
		requests [][]types.Message
	)
	server := newFakeLLMServer(t, responses, &requests, &mu)
	defer server.Close()

	output, err := newHarnessWithServer(t, server.URL).Run(context.Background(), Input{
		Task:         types.Task{ID: "coder-max-rounds", Input: "Keep reading until forced to stop."},
		SystemPrompt: "You are a coding agent.",
	}, testEnv(workspace))
	if err != nil {
		t.Fatalf("coder harness failed: %v", err)
	}
	if !strings.Contains(output.Content, "Final synthesis after max rounds.") {
		t.Fatalf("unexpected synthesis content: %q", output.Content)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(requests) != 6 {
		t.Fatalf("expected 6 llm requests (5 rounds + synthesis), got %d", len(requests))
	}
	last := requests[len(requests)-1]
	if len(last) == 0 || !strings.Contains(last[len(last)-1].Content, "maximum number of tool-calling rounds") {
		t.Fatalf("expected final synthesis prompt in last request")
	}
}

func TestCoderHarness_SystemPrompt_AllowsMultipleToolCallBlocks(t *testing.T) {
	h := NewCoderHarness(nil)
	prompt := h.buildSystemPrompt("base prompt", []tools.Tool{
		tools.NewReadFileTool("C:\\tmp\\ws"),
		tools.NewWriteFileTool("C:\\tmp\\ws"),
	})

	if !strings.Contains(prompt, "one or more `<tool_call>` blocks") {
		t.Fatalf("expected prompt to allow multiple tool_call blocks, got:\n%s", prompt)
	}
	if !strings.Contains(prompt, "each block must contain exactly one tool call") {
		t.Fatalf("expected per-block constraint in prompt, got:\n%s", prompt)
	}
}

func containsMessage(messages []types.Message, needle string) bool {
	for _, msg := range messages {
		if strings.Contains(msg.Content, needle) {
			return true
		}
	}
	return false
}

func newHarnessWithServer(t *testing.T, serverURL string) *CoderHarness {
	t.Helper()
	client := llm.NewClient(llm.Config{
		DeepSeekAPIKey:  "test-key",
		DeepSeekBaseURL: serverURL,
	})
	return NewCoderHarness(client)
}

func testEnv(workspace string) Env {
	return Env{
		Workspace: workspace,
		AllowedTools: []tools.Tool{
			tools.NewReadFileTool(workspace),
			tools.NewWriteFileTool(workspace),
			tools.NewGitDiffTool(workspace),
		},
		Capabilities: Capabilities{
			ReadFS:  true,
			WriteFS: true,
		},
	}
}

func newFakeLLMServer(t *testing.T, responses []string, requests *[][]types.Message, mu *sync.Mutex) *httptest.Server {
	t.Helper()
	index := 0
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []types.Message `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode request: %v", err)
		}

		mu.Lock()
		*requests = append(*requests, req.Messages)
		respIndex := index
		index++
		mu.Unlock()

		if respIndex >= len(responses) {
			t.Fatalf("unexpected extra llm call #%d", respIndex+1)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{
					"message": map[string]any{
						"content": responses[respIndex],
					},
				},
			},
			"usage": map[string]any{
				"total_tokens": 10,
			},
		})
	}))
}

func initGitRepo(t *testing.T, workspace string) {
	t.Helper()
	runCmd(t, workspace, "git", "init")
	runCmd(t, workspace, "git", "config", "user.email", "test@test")
	runCmd(t, workspace, "git", "config", "user.name", "test")
	runCmd(t, workspace, "git", "add", ".")
	runCmd(t, workspace, "git", "commit", "-m", "init")
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	return string(data)
}

func runCmd(t *testing.T, dir string, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v failed: %v\n%s", name, args, err, string(out))
	}
	_ = fmt.Sprintf("%s", out)
}
