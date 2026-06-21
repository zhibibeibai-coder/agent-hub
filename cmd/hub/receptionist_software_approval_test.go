package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/gitops"
	"github.com/zhibibeibai-coder/agent-hub/internal/harness"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

type approvingSoftwareHarness struct {
	workspaces []string
}

func (h *approvingSoftwareHarness) Name() string { return "approving-software" }

func (h *approvingSoftwareHarness) Run(ctx context.Context, input harness.Input, env harness.Env) (harness.Output, error) {
	h.workspaces = append(h.workspaces, env.Workspace)
	content := "changed by " + input.Task.ID + "\n"
	if err := os.WriteFile(filepath.Join(env.Workspace, "app.txt"), []byte(content), 0644); err != nil {
		return harness.Output{}, err
	}
	return harness.Output{Content: "completed " + input.Task.ID, Model: "fake-software", TokensUsed: 3}, nil
}

func TestReceptionistApproveSoftwareWorkOrderRunsDAGWithWorktreeEvidence(t *testing.T) {
	runner := gitops.ExecRunner{}
	repo := initReceptionistSoftwareRepo(t, runner)
	writeReceptionistSoftwareDAG(t, repo)
	gitReceptionistOK(t, runner, repo, "add", "-A")
	gitReceptionistOK(t, runner, repo, "commit", "-m", "software dag fixture")

	restoreCwd := chdirForReceptionistTest(t, repo)
	defer restoreCwd()

	h := &approvingSoftwareHarness{}
	pool := worker.NewPool([]orchestrator.Worker{
		worker.NewGoroutineWorker("goroutine-software", llm.NewClient(llm.Config{})),
	}, worker.PoolConfig{
		Size:     1,
		Strategy: worker.LBStrategy("round_robin"),
		HarnessResolver: func(role string) harness.Harness {
			return h
		},
	})
	engine := orchestrator.NewDAGEngine()
	engine.SetDefaultBackend(types.BackendGoroutine)
	engine.RegisterWorker(pool)
	hub := orchestrator.NewHub(nil, engine)
	store := receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "work-orders.json"))
	task := store.Create("ship a tiny software change", repo, receptionistpolicy.RouteDecision{
		TaskType: "software-development",
		Route:    "dag:software-watch",
	})
	store.Update(task.ID, func(task *workOrder) {
		task.Status = "waiting"
		task.WaitingOn = "whole plan approval"
	})
	shell := &receptionistShell{
		store:  store,
		runner: receptionistpolicy.NewWorkOrderRunner(store, hub, nil),
	}

	out := captureStdout(t, func() {
		if !shell.handleBuiltIn("/approve 1") {
			t.Fatal("expected /approve to be handled")
		}
	})
	if !strings.Contains(out, "Task #1 approved. Dispatching.") {
		t.Fatalf("approval output missing dispatch text:\n%s", out)
	}

	stored := waitForReceptionistTaskStatus(t, store, task.ID, "completed")
	if len(h.workspaces) != 1 || h.workspaces[0] == repo {
		t.Fatalf("harness should run inside isolated worktree, workspaces=%#v repo=%q", h.workspaces, repo)
	}
	if got := readReceptionistFile(t, filepath.Join(repo, "app.txt")); got != "changed by code_watcher\n" {
		t.Fatalf("source repo should receive clean merged worktree change, got %q", got)
	}
	run := stored.NodeRuns["code_watcher"]
	if !run.Success || run.Worktree.Status != "merged" || !run.Worktree.Merged {
		t.Fatalf("expected merged worktree node run evidence, got %#v", run)
	}
	if run.Worktree.WorktreeDir != h.workspaces[0] || run.Worktree.RepoDir != repo {
		t.Fatalf("worktree evidence should point to isolated execution and source repo, got %#v", run.Worktree)
	}
	if stored.Result == nil || stored.Result.NodeOutput["code_watcher"] == "" || stored.NodeCheckpoints["code_watcher"] == "" {
		t.Fatalf("completed task should persist DAG output/checkpoint evidence: task=%#v", stored)
	}
	if !strings.Contains(shell.renderTaskSummary(task.ID), "worktrees:") {
		t.Fatalf("summary should expose worktree evidence")
	}
	if status := runner.Git(context.Background(), repo, "status", "--porcelain"); strings.TrimSpace(status.Stdout) != "" {
		t.Fatalf("source repo should stay clean after auto-merge, got %q", status.Stdout)
	}
}

func writeReceptionistSoftwareDAG(t *testing.T, repo string) {
	t.Helper()
	pipelineDir := filepath.Join(repo, "pipelines")
	if err := os.MkdirAll(pipelineDir, 0755); err != nil {
		t.Fatal(err)
	}
	dag := `name: "software-watch-feature"
nodes:
  - id: code_watcher
    worktree:
      enabled: true
      base_ref: main
      branch: agent-hub/test/code-watcher
      verification_commands:
        - git status --short
      auto_merge: true
      cleanup: true
    task:
      id: code_watcher
      goal: "make a tiny software change"
      input: ""
      agent:
        name: "Coder"
        role: "coder"
        system_prompt: "Write the requested patch."
        tools: ["write_file"]
        max_retries: 1
edges: []
`
	if err := os.WriteFile(filepath.Join(pipelineDir, "software-watch-feature.yaml"), []byte(dag), 0644); err != nil {
		t.Fatal(err)
	}
}

func initReceptionistSoftwareRepo(t *testing.T, runner gitops.ExecRunner) string {
	t.Helper()
	repo := t.TempDir()
	gitReceptionistOK(t, runner, repo, "init", "-b", "main")
	gitReceptionistOK(t, runner, repo, "config", "user.email", "test@example.com")
	gitReceptionistOK(t, runner, repo, "config", "user.name", "Agent Hub Test")
	gitReceptionistOK(t, runner, repo, "config", "core.autocrlf", "false")
	if err := os.WriteFile(filepath.Join(repo, "app.txt"), []byte("base\n"), 0644); err != nil {
		t.Fatal(err)
	}
	gitReceptionistOK(t, runner, repo, "add", "-A")
	gitReceptionistOK(t, runner, repo, "commit", "-m", "init")
	return repo
}

func gitReceptionistOK(t *testing.T, runner gitops.ExecRunner, dir string, args ...string) {
	t.Helper()
	result := runner.Git(context.Background(), dir, args...)
	if result.ExitCode != 0 {
		t.Fatalf("git %v failed: stdout=%q stderr=%q", args, result.Stdout, result.Stderr)
	}
}

func chdirForReceptionistTest(t *testing.T, dir string) func() {
	t.Helper()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	return func() {
		if err := os.Chdir(old); err != nil {
			t.Fatal(err)
		}
	}
}

func waitForReceptionistTaskStatus(t *testing.T, store *receptionistpolicy.WorkOrderStore, taskID int, status string) *workOrder {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		task, ok := store.Get(taskID)
		if ok && task.Status == status {
			return task
		}
		time.Sleep(10 * time.Millisecond)
	}
	task, _ := store.Get(taskID)
	t.Fatalf("task did not reach status %q, got %#v", status, task)
	return nil
}

func readReceptionistFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
