package worker

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type captureHarness struct {
	inputTask types.Task
}

func (h *captureHarness) Name() string { return "capture" }

func (h *captureHarness) Run(ctx context.Context, input harness.Input, env harness.Env) (harness.Output, error) {
	h.inputTask = input.Task
	return harness.Output{Content: "captured", Model: "capture", TokensUsed: 1}, nil
}

func TestGoroutineWorkerHarnessReceivesMergedExecutionInput(t *testing.T) {
	h := &captureHarness{}
	worker := NewGoroutineWorkerWithHarness("goroutine", llm.NewClient(llm.Config{}), h)

	_, err := worker.Execute(context.Background(), types.ExecutionSpec{
		TaskID: "task-1",
		Input:  "[upstream][ckpt-1]\napproved memory context\n\nwrite final output",
		Task: types.Task{
			ID:      "task-1",
			Input:   "write final output",
			Context: map[string]any{"raw": "context"},
		},
		Agent: types.AgentSpec{Role: "coder"},
		MergedContext: map[string]any{
			"upstream.ckpt-1.memory.mem-1.research_method": "approved memory context",
		},
		Backend: types.BackendGoroutine,
	})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if !strings.Contains(h.inputTask.Input, "approved memory context") {
		t.Fatalf("expected merged execution input, got %q", h.inputTask.Input)
	}
	if h.inputTask.Context["upstream.ckpt-1.memory.mem-1.research_method"] == nil {
		t.Fatalf("expected merged context to be passed to harness, got %#v", h.inputTask.Context)
	}
}

func TestGoroutineWorkerHarnessErrorPreservesProvenance(t *testing.T) {
	workspaceDir := t.TempDir()
	artifactDir := filepath.Join(workspaceDir, "artifacts")
	writeTestArtifact(t, artifactDir)
	worker := NewGoroutineWorker("goroutine", llm.NewClient(llm.Config{}))
	worker = worker.WithLaunch(failingHarness{}, harness.Env{Workspace: workspaceDir}, LaunchContract{
		Backend:      types.BackendGoroutine,
		WorkspaceDir: workspaceDir,
		ArtifactDir:  artifactDir,
	})

	res, err := worker.Execute(context.Background(), types.ExecutionSpec{
		TaskID:               "task-1",
		InputSessionID:       "session-1",
		InputCheckpointID:    "ckpt-1",
		WorkspaceSnapshotRef: "ws-1",
		Task:                 types.Task{ID: "task-1"},
		Agent:                types.AgentSpec{Role: "coder"},
		Backend:              types.BackendGoroutine,
	})
	if err == nil {
		t.Fatal("expected harness error")
	}
	if !res.Degraded || !strings.Contains(res.FallbackReason, "goroutine harness execution failed") {
		t.Fatalf("expected degraded harness failure provenance, got %#v", res)
	}
	if res.SessionID != "session-1" || res.CheckpointID != "ckpt-1" || res.WorkspaceSnapshotRef != "ws-1" {
		t.Fatalf("harness failure should preserve session/checkpoint/workspace refs, got %#v", res)
	}
	if res.Artifacts["preflight.txt"] == "" {
		t.Fatalf("harness failure should preserve artifact refs, got %#v", res.Artifacts)
	}
}

func TestGoroutineWorkerMissingHarnessFailsClosedWithProvenance(t *testing.T) {
	workspaceDir := t.TempDir()
	artifactDir := filepath.Join(workspaceDir, "artifacts")
	writeTestArtifact(t, artifactDir)
	worker := NewGoroutineWorker("goroutine", llm.NewClient(llm.Config{}))
	worker = worker.WithLaunch(nil, harness.Env{Workspace: workspaceDir}, LaunchContract{
		Backend:      types.BackendGoroutine,
		WorkspaceDir: workspaceDir,
		ArtifactDir:  artifactDir,
	})

	res, err := worker.Execute(context.Background(), types.ExecutionSpec{
		TaskID:               "task-1",
		InputSessionID:       "session-1",
		InputCheckpointID:    "ckpt-1",
		WorkspaceSnapshotRef: "ws-1",
		Task:                 types.Task{ID: "task-1"},
		Agent:                types.AgentSpec{Role: "researcher"},
		Backend:              types.BackendGoroutine,
	})
	if err == nil {
		t.Fatal("expected missing harness error")
	}
	if !res.Degraded ||
		!strings.Contains(res.FallbackReason, "goroutine worker harness unavailable") ||
		!strings.Contains(res.FallbackReason, "no-harness goroutine execution disabled") {
		t.Fatalf("expected degraded missing-harness failure provenance, got %#v", res)
	}
	if res.SessionID != "session-1" || res.CheckpointID != "ckpt-1" || res.WorkspaceSnapshotRef != "ws-1" {
		t.Fatalf("missing-harness failure should preserve session/checkpoint/workspace refs, got %#v", res)
	}
	if res.Artifacts["preflight.txt"] == "" {
		t.Fatalf("missing-harness failure should preserve artifact refs, got %#v", res.Artifacts)
	}
}

func TestSandboxWorkerFallbackHarnessReceivesMergedExecutionInput(t *testing.T) {
	h := &captureHarness{}
	worker := NewSandboxWorker("sandbox", llm.NewClient(llm.Config{}), SandboxConfig{})
	worker.runtime = nil
	worker = worker.WithLaunch(LaunchContract{
		Backend:        types.BackendSandbox,
		RequireSandbox: false,
		WorkspaceDir:   t.TempDir(),
	}, h, harness.Env{})

	res, err := worker.Execute(context.Background(), types.ExecutionSpec{
		TaskID: "task-1",
		Input:  "[approved-memory][ckpt-1][mem-1:path]\nreusable rubric\n\nreview output",
		Task: types.Task{
			ID:    "task-1",
			Input: "review output",
		},
		Agent: types.AgentSpec{Role: "reviewer"},
		MergedContext: map[string]any{
			"upstream.ckpt-1.memory.mem-1.path": "reusable rubric",
		},
		Backend: types.BackendSandbox,
	})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if !res.Degraded {
		t.Fatalf("expected sandbox fallback to be marked degraded")
	}
	if !strings.Contains(h.inputTask.Input, "reusable rubric") {
		t.Fatalf("expected merged execution input in sandbox fallback, got %q", h.inputTask.Input)
	}
	if h.inputTask.Context["upstream.ckpt-1.memory.mem-1.path"] == nil {
		t.Fatalf("expected merged context in sandbox fallback, got %#v", h.inputTask.Context)
	}
}
