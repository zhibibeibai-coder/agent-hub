package worker

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/gitops"
	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type worktreeWriteHarness struct {
	workspace string
}

func (h *worktreeWriteHarness) Name() string { return "worktree-write" }

func (h *worktreeWriteHarness) Run(ctx context.Context, input harness.Input, env harness.Env) (harness.Output, error) {
	h.workspace = env.Workspace
	if err := os.WriteFile(filepath.Join(env.Workspace, "app.txt"), []byte("candidate\n"), 0644); err != nil {
		return harness.Output{}, err
	}
	return harness.Output{Content: "changed app.txt", Model: "fake", TokensUsed: 1}, nil
}

func TestPoolDispatchRunsHarnessInIsolatedWorktreeAndMergesCleanChange(t *testing.T) {
	ctx := context.Background()
	runner := gitops.ExecRunner{}
	repo := initWorkerRepo(t, runner)
	h := &worktreeWriteHarness{}
	pool := NewPool([]orchestrator.Worker{NewGoroutineWorker("goroutine", llm.NewClient(llm.Config{}))}, PoolConfig{
		Size:     1,
		Strategy: LBStrategy("round_robin"),
		HarnessResolver: func(role string) harness.Harness {
			return h
		},
	})

	res, err := pool.Dispatch(ctx, types.ExecutionSpec{
		TaskID:       "task-1",
		NodeID:       "code-a",
		WorkspaceDir: repo,
		Agent:        types.AgentSpec{Role: "coder"},
		Backend:      types.BackendGoroutine,
		Worktree: types.WorktreePolicy{
			Enabled: true, BaseRef: "main", Branch: "agent/pool-success",
			VerificationCommands: []string{"git status --short"}, AutoMerge: true, Cleanup: true,
		},
	})
	if err != nil {
		t.Fatalf("Dispatch returned error: %v result=%#v", err, res.Worktree)
	}
	if h.workspace == "" || h.workspace == repo {
		t.Fatalf("harness should run inside isolated worktree, got %q repo=%q", h.workspace, repo)
	}
	if res.Worktree.Status != "merged" || !res.Worktree.Merged || res.Worktree.WorktreeDir != h.workspace {
		t.Fatalf("expected merged worktree report, got %#v", res.Worktree)
	}
	if got := readWorkerFile(t, filepath.Join(repo, "app.txt")); got != "candidate\n" {
		t.Fatalf("source repo should receive merged candidate, got %q", got)
	}
}

func TestPoolDispatchWorktreeVerificationFailureFailsNodeWithoutMerge(t *testing.T) {
	ctx := context.Background()
	runner := gitops.ExecRunner{}
	repo := initWorkerRepo(t, runner)
	h := &worktreeWriteHarness{}
	pool := NewPool([]orchestrator.Worker{NewGoroutineWorker("goroutine", llm.NewClient(llm.Config{}))}, PoolConfig{
		Size:     1,
		Strategy: LBStrategy("round_robin"),
		HarnessResolver: func(role string) harness.Harness {
			return h
		},
	})

	res, err := pool.Dispatch(ctx, types.ExecutionSpec{
		TaskID:       "task-1",
		NodeID:       "code-b",
		WorkspaceDir: repo,
		Agent:        types.AgentSpec{Role: "coder"},
		Backend:      types.BackendGoroutine,
		Worktree: types.WorktreePolicy{
			Enabled: true, BaseRef: "main", Branch: "agent/pool-fail",
			VerificationCommands: []string{"git diff --quiet"}, AutoMerge: true, Cleanup: true,
		},
	})
	if err == nil || !strings.Contains(err.Error(), "worktree isolation failed") {
		t.Fatalf("expected worktree verification failure, got err=%v report=%#v", err, res.Worktree)
	}
	if res.Worktree.Status != "verification_failed" || res.Worktree.Merged {
		t.Fatalf("expected failed worktree report, got %#v", res.Worktree)
	}
	if got := readWorkerFile(t, filepath.Join(repo, "app.txt")); got != "base\n" {
		t.Fatalf("source repo should not be polluted by failed node, got %q", got)
	}
}

func TestPoolDispatchWorktreeAutoMergeRequiresVerificationCommands(t *testing.T) {
	ctx := context.Background()
	runner := gitops.ExecRunner{}
	repo := initWorkerRepo(t, runner)
	h := &worktreeWriteHarness{}
	pool := NewPool([]orchestrator.Worker{NewGoroutineWorker("goroutine", llm.NewClient(llm.Config{}))}, PoolConfig{
		Size:     1,
		Strategy: LBStrategy("round_robin"),
		HarnessResolver: func(role string) harness.Harness {
			return h
		},
	})

	res, err := pool.Dispatch(ctx, types.ExecutionSpec{
		TaskID:       "task-1",
		NodeID:       "code-no-verify",
		WorkspaceDir: repo,
		Agent:        types.AgentSpec{Role: "coder"},
		Backend:      types.BackendGoroutine,
		Worktree: types.WorktreePolicy{
			Enabled: true, BaseRef: "main", Branch: "agent/pool-no-verify",
			AutoMerge: true, Cleanup: true,
		},
	})
	if err == nil || !strings.Contains(err.Error(), "worktree isolation failed") {
		t.Fatalf("expected worktree verification-required failure, got err=%v report=%#v", err, res.Worktree)
	}
	if res.Worktree.Status != "verification_required" || res.Worktree.Merged {
		t.Fatalf("expected verification_required report, got %#v", res.Worktree)
	}
	if got := readWorkerFile(t, filepath.Join(repo, "app.txt")); got != "base\n" {
		t.Fatalf("source repo should not be polluted by unverified auto-merge, got %q", got)
	}
}

func initWorkerRepo(t *testing.T, runner gitops.ExecRunner) string {
	t.Helper()
	repo := t.TempDir()
	gitWorkerOK(t, runner, repo, "init", "-b", "main")
	gitWorkerOK(t, runner, repo, "config", "user.email", "test@example.com")
	gitWorkerOK(t, runner, repo, "config", "user.name", "Agent Hub Test")
	gitWorkerOK(t, runner, repo, "config", "core.autocrlf", "false")
	if err := os.WriteFile(filepath.Join(repo, "app.txt"), []byte("base\n"), 0644); err != nil {
		t.Fatalf("write base file: %v", err)
	}
	gitWorkerOK(t, runner, repo, "add", "-A")
	gitWorkerOK(t, runner, repo, "commit", "-m", "init")
	return repo
}

func gitWorkerOK(t *testing.T, runner gitops.ExecRunner, dir string, args ...string) {
	t.Helper()
	result := runner.Git(context.Background(), dir, args...)
	if result.ExitCode != 0 {
		t.Fatalf("git %v failed: stdout=%q stderr=%q", args, result.Stdout, result.Stderr)
	}
}

func readWorkerFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}
