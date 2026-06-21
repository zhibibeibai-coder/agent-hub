package worker

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestPoolDispatchRecordsLaunchRequestWhenBackendWorkerMissing(t *testing.T) {
	requestPath := filepath.Join(t.TempDir(), "launch-requests.jsonl")
	secretValue := "secret-token-value"
	goroutineWorker := &backendAwarePoolTestWorker{name: "goroutine-worker", backend: types.BackendGoroutine}
	pool := NewPool([]orchestrator.Worker{goroutineWorker}, PoolConfig{
		Size:           1,
		Strategy:       LBFirstAvailable,
		LaunchRequests: NewJSONLWorkerLaunchRequestStore(requestPath),
	})

	_, err := pool.Dispatch(context.Background(), types.ExecutionSpec{
		TaskID:            "task-1",
		NodeID:            "code_a",
		Backend:           types.BackendSandbox,
		Agent:             types.AgentSpec{Role: "coder"},
		ModelOverride:     "codex-model",
		InputSessionID:    "session-7",
		InputCheckpointID: "ckpt-9",
		WorkspaceDir:      "E:\\repo",
		SandboxTemplate:   "cube-template",
		RequireSandbox:    true,
		Skills:            []types.SkillBinding{{Name: "go", Enabled: true}},
		MCPServers: []types.MCPServerBinding{{
			Name:      "repo",
			Transport: "stdio",
			Command:   "secret-command",
			Args:      []string{"--token", secretValue},
			Env:       map[string]string{"TOKEN": secretValue},
			Enabled:   true,
			Required:  true,
		}},
	})
	if err == nil || !strings.Contains(err.Error(), "no worker available for backend sandbox") {
		t.Fatalf("expected backend dispatch error, got %v", err)
	}
	errText := err.Error()
	if goroutineWorker.calls != 0 {
		t.Fatalf("missing backend must not execute fallback worker, calls=%d", goroutineWorker.calls)
	}

	var req WorkerLaunchRequest
	readSingleLaunchRequest(t, requestPath, &req)
	if req.TaskID != "task-1" || req.NodeID != "code_a" || req.Backend != types.BackendSandbox ||
		req.AgentRole != "coder" || req.ModelOverride != "codex-model" ||
		req.SessionID != "session-7" || req.InputCheckpointID != "ckpt-9" ||
		req.WorkspaceDir != "E:\\repo" || req.SandboxTemplate != "cube-template" ||
		!req.RequireSandbox || len(req.Skills) != 1 || len(req.MCPServers) != 1 ||
		!strings.Contains(req.Reason, "no worker available for backend sandbox") {
		t.Fatalf("launch request missing worker startup context: %#v", req)
	}
	if req.ID == "" || req.CreatedAt.IsZero() {
		t.Fatalf("launch request should include id and timestamp: %#v", req)
	}
	raw := readLaunchRequestRaw(t, requestPath)
	for _, forbidden := range []string{secretValue, "secret-command", "--token"} {
		if strings.Contains(raw, forbidden) {
			t.Fatalf("launch request JSONL leaked %q:\n%s", forbidden, raw)
		}
	}
	if req.MCPServers[0].Name != "repo" || req.MCPServers[0].Transport != "stdio" ||
		!req.MCPServers[0].Enabled || !req.MCPServers[0].Required ||
		req.MCPServers[0].Env["TOKEN"] != "redacted" ||
		req.MCPServers[0].Command != "redacted" ||
		len(req.MCPServers[0].Args) != 2 || req.MCPServers[0].Args[0] != "redacted" {
		t.Fatalf("launch request should keep safe MCP metadata and redact secret-bearing fields: %#v", req.MCPServers[0])
	}
	if !strings.Contains(errText, "launch_request="+req.ID) {
		t.Fatalf("dispatch error should expose launch request id %q, got %q", req.ID, errText)
	}
}

func TestPoolRecordsDistinctLaunchRequestIDsForRepeatedMissingBackend(t *testing.T) {
	requestPath := filepath.Join(t.TempDir(), "launch-requests.jsonl")
	pool := NewPool(nil, PoolConfig{
		Size:           1,
		LaunchRequests: NewJSONLWorkerLaunchRequestStore(requestPath),
	})
	spec := types.ExecutionSpec{
		TaskID:  "task-repeat",
		NodeID:  "code_a",
		Backend: types.BackendSandbox,
		Agent:   types.AgentSpec{Role: "coder"},
	}

	first := pool.recordLaunchRequest(context.Background(), spec, "no sandbox worker")
	second := pool.recordLaunchRequest(context.Background(), spec, "no sandbox worker")

	if first == "" || second == "" || first == second {
		t.Fatalf("expected distinct launch request ids, first=%q second=%q", first, second)
	}
	requests, err := readWorkerLaunchRequests(requestPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(requests) != 2 || requests[0].ID != first || requests[1].ID != second {
		t.Fatalf("expected both launch requests to persist independently, got %#v", requests)
	}
}

func TestPoolLaunchRequestIDUsesSafeTokenParts(t *testing.T) {
	requestPath := filepath.Join(t.TempDir(), "launch-requests.jsonl")
	pool := NewPool(nil, PoolConfig{
		Size:           1,
		LaunchRequests: NewJSONLWorkerLaunchRequestStore(requestPath),
	})
	spec := types.ExecutionSpec{
		TaskID:  "task with spaces/pipe|unsafe",
		NodeID:  "code/a | branch",
		Backend: types.BackendSandbox,
		Agent:   types.AgentSpec{Role: "coder"},
	}

	id := pool.recordLaunchRequest(context.Background(), spec, "no sandbox worker")

	if id == "" || strings.ContainsAny(id, " /|") {
		t.Fatalf("launch request id should be safe for task-answer parsing, got %q", id)
	}
	requests, err := readWorkerLaunchRequests(requestPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(requests) != 1 || requests[0].ID != id {
		t.Fatalf("expected persisted safe launch request id %q, got %#v", id, requests)
	}
	if requests[0].TaskID != spec.TaskID || requests[0].NodeID != spec.NodeID {
		t.Fatalf("safe id must not strip original launch context, got %#v", requests[0])
	}
}

func readLaunchRequestRaw(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func readSingleLaunchRequest(t *testing.T, path string, out *WorkerLaunchRequest) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected one launch request line, got %d:\n%s", len(lines), data)
	}
	if err := json.Unmarshal([]byte(lines[0]), out); err != nil {
		t.Fatal(err)
	}
}
