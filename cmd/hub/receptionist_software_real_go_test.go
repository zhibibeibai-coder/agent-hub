package main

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
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

type receptionistRealGoFixHarness struct{}

func (h receptionistRealGoFixHarness) Name() string { return "receptionist-real-go-fix" }

func (h receptionistRealGoFixHarness) Run(ctx context.Context, input harness.Input, env harness.Env) (harness.Output, error) {
	if err := ctx.Err(); err != nil {
		return harness.Output{}, err
	}
	if err := os.WriteFile(filepath.Join(env.Workspace, "calc.go"), []byte(`package demo

func Add(a, b int) int {
	return a + b
}
`), 0o644); err != nil {
		return harness.Output{}, err
	}
	return harness.Output{
		Content:    "fixed Add through receptionist approved software DAG",
		Model:      "local-real-code",
		TokensUsed: 12,
	}, nil
}

func TestReceptionistApproveSoftwareWorkOrderRunsRealGoFixAndTestHarness(t *testing.T) {
	prependGoBinForReceptionistTest(t)
	runner := gitops.ExecRunner{}
	repo := initReceptionistRealGoRepo(t, runner)
	writeReceptionistRealGoSoftwareDAG(t, repo)
	gitReceptionistOK(t, runner, repo, "add", "-A")
	gitReceptionistOK(t, runner, repo, "commit", "-m", "real go software dag fixture")

	restoreCwd := chdirForReceptionistTest(t, repo)
	defer restoreCwd()

	pool := worker.NewPool([]orchestrator.Worker{
		worker.NewGoroutineWorker("goroutine-real-go", llm.NewClient(llm.Config{})),
	}, worker.PoolConfig{
		Size:     1,
		Strategy: worker.LBStrategy("round_robin"),
		HarnessResolver: func(role string) harness.Harness {
			if role == "tester" {
				return harness.NewTestHarness(nil)
			}
			return receptionistRealGoFixHarness{}
		},
	})
	engine := orchestrator.NewDAGEngine()
	engine.SetDefaultBackend(types.BackendGoroutine)
	engine.RegisterWorker(pool)
	hub := orchestrator.NewHub(nil, engine)
	store := receptionistpolicy.NewWorkOrderStore(filepath.Join(t.TempDir(), "work-orders.json"))
	task := store.Create("fix Add and prove it with real Go commands", repo, receptionistpolicy.RouteDecision{
		TaskType: "software-development",
		Route:    "dag:software-watch",
	})
	store.Update(task.ID, func(task *workOrder) {
		task.Status = "waiting"
		task.WaitingOn = "whole plan approval"
	})
	shell := &receptionistShell{store: store, runner: receptionistpolicy.NewWorkOrderRunner(store, hub, nil)}

	captureStdout(t, func() {
		if !shell.handleBuiltIn("/approve 1") {
			t.Fatal("expected /approve to be handled")
		}
	})

	stored := waitForReceptionistTaskStatus(t, store, task.ID, "completed")
	codeRun := stored.NodeRuns["code_real_go"]
	if !codeRun.Success || codeRun.Worktree.Status != "merged" || !codeRun.Worktree.Merged {
		t.Fatalf("code node should merge only after real go test, got %#v", codeRun)
	}
	testOutput := stored.Result.NodeOutput["test_real_go"]
	for _, want := range []string{"go build ./...", "go vet ./...", "go test ./...", "Exit: 0"} {
		if !strings.Contains(testOutput, want) {
			t.Fatalf("test node output missing %q:\n%s", want, testOutput)
		}
	}
	if got := readReceptionistFile(t, filepath.Join(repo, "calc.go")); !strings.Contains(got, "return a + b") {
		t.Fatalf("source repo should contain verified fix, got:\n%s", got)
	}
	if status := runner.Git(context.Background(), repo, "status", "--porcelain"); strings.TrimSpace(status.Stdout) != "" {
		t.Fatalf("source repo should stay clean after real Go software flow, got %q", status.Stdout)
	}
}

func writeReceptionistRealGoSoftwareDAG(t *testing.T, repo string) {
	t.Helper()
	pipelineDir := filepath.Join(repo, "pipelines")
	if err := os.MkdirAll(pipelineDir, 0o755); err != nil {
		t.Fatal(err)
	}
	dag := `name: "software-watch-feature"
nodes:
  - id: code_real_go
    worktree:
      enabled: true
      base_ref: main
      branch: agent-hub/test/real-go-fix
      verification_commands:
        - go test ./...
      auto_merge: true
      cleanup: true
    task:
      id: code_real_go
      goal: "fix Add in the Go repository"
      agent:
        name: "Coder"
        role: "coder"
        max_retries: 1
  - id: test_real_go
    depends_on: [code_real_go]
    worktree:
      enabled: true
      base_ref: main
      branch: agent-hub/test/real-go-test
      verification_commands:
        - go test ./...
      cleanup: true
    task:
      id: test_real_go
      goal: "prove the merged fix with real Go commands"
      agent:
        name: "Tester"
        role: "tester"
        max_retries: 1
edges: []
`
	if err := os.WriteFile(filepath.Join(pipelineDir, "software-watch-feature.yaml"), []byte(dag), 0o644); err != nil {
		t.Fatal(err)
	}
}

func initReceptionistRealGoRepo(t *testing.T, runner gitops.ExecRunner) string {
	t.Helper()
	repo := t.TempDir()
	gitReceptionistOK(t, runner, repo, "init", "-b", "main")
	gitReceptionistOK(t, runner, repo, "config", "user.email", "test@example.com")
	gitReceptionistOK(t, runner, repo, "config", "user.name", "Agent Hub Test")
	gitReceptionistOK(t, runner, repo, "config", "core.autocrlf", "false")
	if err := os.WriteFile(filepath.Join(repo, "go.mod"), []byte("module example.com/demo\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "calc.go"), []byte("package demo\n\nfunc Add(a, b int) int {\n\treturn a - b\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "calc_test.go"), []byte("package demo\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"Add should sum inputs\")\n\t}\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitReceptionistOK(t, runner, repo, "add", "-A")
	gitReceptionistOK(t, runner, repo, "commit", "-m", "broken add fixture")
	return repo
}

func prependGoBinForReceptionistTest(t *testing.T) {
	t.Helper()
	goBin := `E:\go\bin`
	if _, err := os.Stat(filepath.Join(goBin, "go.exe")); err != nil {
		t.Skipf("real Go command test requires %s: %v", filepath.Join(goBin, "go.exe"), err)
	}
	t.Setenv("PATH", goBin+string(os.PathListSeparator)+os.Getenv("PATH"))
}
