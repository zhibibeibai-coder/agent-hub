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

type realGoFixHarness struct{}

func (h realGoFixHarness) Name() string { return "real-go-fix" }

func (h realGoFixHarness) Run(ctx context.Context, input harness.Input, env harness.Env) (harness.Output, error) {
	if err := os.WriteFile(filepath.Join(env.Workspace, "calc.go"), []byte(`package demo

func Add(a, b int) int {
	return a + b
}
`), 0o644); err != nil {
		return harness.Output{}, err
	}
	return harness.Output{Content: "fixed Add and left real tests to verify", Model: "local-real-code", TokensUsed: 8}, nil
}

func TestPoolRunsRealCodingChangeThenRealGoTestHarness(t *testing.T) {
	prependGoBinForTest(t)
	ctx := context.Background()
	runner := gitops.ExecRunner{}
	repo := initRealGoRepo(t, runner)
	pool := NewPool([]orchestrator.Worker{NewGoroutineWorker("goroutine-real", llm.NewClient(llm.Config{}))}, PoolConfig{
		Size:     1,
		Strategy: LBStrategy("round_robin"),
		HarnessResolver: func(role string) harness.Harness {
			if role == "tester" {
				return harness.NewTestHarness(nil)
			}
			return realGoFixHarness{}
		},
	})

	codeRes, err := pool.Dispatch(ctx, types.ExecutionSpec{
		TaskID:       "code-real-go",
		NodeID:       "code-real-go",
		WorkspaceDir: repo,
		Agent:        types.AgentSpec{Role: "coder"},
		Backend:      types.BackendGoroutine,
		Worktree: types.WorktreePolicy{
			Enabled: true, BaseRef: "main", Branch: "agent/real-go-fix",
			VerificationCommands: []string{"go test ./..."}, AutoMerge: true, Cleanup: true,
		},
	})
	if err != nil {
		t.Fatalf("coding dispatch should pass real worktree go test: %v report=%#v", err, codeRes.Worktree)
	}
	if codeRes.Worktree.Status != "merged" || !codeRes.Worktree.Merged {
		t.Fatalf("expected verified auto-merge, got %#v", codeRes.Worktree)
	}

	testRes, err := pool.Dispatch(ctx, types.ExecutionSpec{
		TaskID:       "test-real-go",
		NodeID:       "test-real-go",
		WorkspaceDir: repo,
		Agent:        types.AgentSpec{Role: "tester"},
		Backend:      types.BackendGoroutine,
	})
	if err != nil {
		t.Fatalf("tester dispatch should run real go build/vet/test: %v\n%s", err, testRes.Output)
	}
	for _, want := range []string{"go build ./...", "go vet ./...", "go test ./...", "Exit: 0"} {
		if !strings.Contains(testRes.Output, want) {
			t.Fatalf("tester output missing %q:\n%s", want, testRes.Output)
		}
	}
	if got := readWorkerFile(t, filepath.Join(repo, "calc.go")); !strings.Contains(got, "return a + b") {
		t.Fatalf("source repo should contain verified fix, got:\n%s", got)
	}
	if status := runner.Git(ctx, repo, "status", "--porcelain"); strings.TrimSpace(status.Stdout) != "" {
		t.Fatalf("source repo should be clean after verified merge, got %q", status.Stdout)
	}
}

func initRealGoRepo(t *testing.T, runner gitops.ExecRunner) string {
	t.Helper()
	repo := t.TempDir()
	gitWorkerOK(t, runner, repo, "init", "-b", "main")
	gitWorkerOK(t, runner, repo, "config", "user.email", "test@example.com")
	gitWorkerOK(t, runner, repo, "config", "user.name", "Agent Hub Test")
	gitWorkerOK(t, runner, repo, "config", "core.autocrlf", "false")
	writeRealGoFile(t, repo, "go.mod", "module example.com/demo\n\ngo 1.22\n")
	writeRealGoFile(t, repo, "calc.go", "package demo\n\nfunc Add(a, b int) int {\n\treturn a - b\n}\n")
	writeRealGoFile(t, repo, "calc_test.go", "package demo\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"Add should sum inputs\")\n\t}\n}\n")
	gitWorkerOK(t, runner, repo, "add", "-A")
	gitWorkerOK(t, runner, repo, "commit", "-m", "broken add fixture")
	return repo
}

func writeRealGoFile(t *testing.T, repo, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(repo, name), []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

func prependGoBinForTest(t *testing.T) {
	t.Helper()
	goBin := `E:\go\bin`
	if _, err := os.Stat(filepath.Join(goBin, "go.exe")); err != nil {
		t.Skipf("real Go command test requires %s: %v", filepath.Join(goBin, "go.exe"), err)
	}
	t.Setenv("PATH", goBin+string(os.PathListSeparator)+os.Getenv("PATH"))
}
