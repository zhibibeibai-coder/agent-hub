package gitops

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestWorktreeFlowMergesOnlyAfterVerificationPasses(t *testing.T) {
	ctx := context.Background()
	runner := ExecRunner{}
	repo := initRepo(t, runner)

	lease, err := PrepareWorktree(ctx, types.WorktreePolicy{
		Enabled: true, BaseRef: "main", Branch: "agent/test-success",
		VerificationCommands: []string{"git status --short"}, AutoMerge: true, Cleanup: true,
	}, "code-a", repo, runner)
	if err != nil {
		t.Fatalf("PrepareWorktree returned error: %v", err)
	}
	writeFile(t, filepath.Join(lease.Report.WorktreeDir, "app.txt"), "candidate\n")

	report := lease.Finish(ctx, types.WorktreePolicy{
		VerificationCommands: []string{"git status --short"},
	}, "code-a")
	if report.Status != "merged" || !report.Merged || report.Commit == "" {
		t.Fatalf("expected clean merge report, got %#v", report)
	}
	if got := readFile(t, filepath.Join(repo, "app.txt")); got != "candidate\n" {
		t.Fatalf("expected source repo to receive candidate change, got %q", got)
	}
	if status := runner.Git(ctx, repo, "status", "--porcelain"); strings.TrimSpace(status.Stdout) != "" {
		t.Fatalf("source repo should be clean after merge, got %q", status.Stdout)
	}
}

func TestWorktreeFlowVerificationFailureDoesNotMergeOrPolluteSource(t *testing.T) {
	ctx := context.Background()
	runner := ExecRunner{}
	repo := initRepo(t, runner)
	lease, err := PrepareWorktree(ctx, types.WorktreePolicy{
		Enabled: true, BaseRef: "main", Branch: "agent/test-verify-fail",
		VerificationCommands: []string{"git diff --quiet"}, Cleanup: true,
	}, "code-b", repo, runner)
	if err != nil {
		t.Fatalf("PrepareWorktree returned error: %v", err)
	}
	writeFile(t, filepath.Join(lease.Report.WorktreeDir, "app.txt"), "bad candidate\n")

	report := lease.Finish(ctx, types.WorktreePolicy{
		VerificationCommands: []string{"git diff --quiet"},
	}, "code-b")
	if report.Status != "verification_failed" || report.Merged {
		t.Fatalf("expected verification failure without merge, got %#v", report)
	}
	if got := readFile(t, filepath.Join(repo, "app.txt")); got != "base\n" {
		t.Fatalf("source repo should not be polluted, got %q", got)
	}
	if log := runner.Git(ctx, repo, "log", "--oneline", "--all"); strings.Contains(log.Stdout, "agent-hub node") {
		t.Fatalf("verification failure should not commit candidate branch, log:\n%s", log.Stdout)
	}
}

func TestWorktreeFlowAutoMergeRequiresVerificationCommands(t *testing.T) {
	ctx := context.Background()
	runner := ExecRunner{}
	repo := initRepo(t, runner)
	lease, err := PrepareWorktree(ctx, types.WorktreePolicy{
		Enabled: true, BaseRef: "main", Branch: "agent/test-no-verify",
		AutoMerge: true, Cleanup: true,
	}, "code-no-verify", repo, runner)
	if err != nil {
		t.Fatalf("PrepareWorktree returned error: %v", err)
	}
	writeFile(t, filepath.Join(lease.Report.WorktreeDir, "app.txt"), "untested candidate\n")

	report := lease.Finish(ctx, types.WorktreePolicy{}, "code-no-verify")
	if report.Status != "verification_required" || report.Merged {
		t.Fatalf("expected verification_required without merge, got %#v", report)
	}
	if got := readFile(t, filepath.Join(repo, "app.txt")); got != "base\n" {
		t.Fatalf("source repo should not be polluted, got %q", got)
	}
	if log := runner.Git(ctx, repo, "log", "--oneline", "--all"); strings.Contains(log.Stdout, "agent-hub node") {
		t.Fatalf("missing verification should not commit candidate branch, log:\n%s", log.Stdout)
	}
}

func TestWorktreeFlowMergeConflictAbortsWithoutPollutingSource(t *testing.T) {
	ctx := context.Background()
	runner := ExecRunner{}
	repo := initRepo(t, runner)
	lease, err := PrepareWorktree(ctx, types.WorktreePolicy{
		Enabled: true, BaseRef: "main", Branch: "agent/test-conflict",
		VerificationCommands: []string{"git status --short"}, AutoMerge: true, Cleanup: true,
	}, "code-c", repo, runner)
	if err != nil {
		t.Fatalf("PrepareWorktree returned error: %v", err)
	}
	writeFile(t, filepath.Join(lease.Report.WorktreeDir, "app.txt"), "candidate\n")
	writeFile(t, filepath.Join(repo, "app.txt"), "source\n")
	gitOK(t, runner, repo, "add", "-A")
	gitOK(t, runner, repo, "commit", "-m", "source change")

	report := lease.Finish(ctx, types.WorktreePolicy{
		VerificationCommands: []string{"git status --short"},
	}, "code-c")
	if report.Status != "merge_conflict" || report.Merged {
		t.Fatalf("expected merge conflict without merge, got %#v", report)
	}
	if got := readFile(t, filepath.Join(repo, "app.txt")); got != "source\n" {
		t.Fatalf("merge abort should restore source file, got %q", got)
	}
	if status := runner.Git(ctx, repo, "status", "--porcelain"); strings.TrimSpace(status.Stdout) != "" {
		t.Fatalf("source repo should be clean after merge abort, got %q", status.Stdout)
	}
}

func initRepo(t *testing.T, runner ExecRunner) string {
	t.Helper()
	repo := t.TempDir()
	gitOK(t, runner, repo, "init", "-b", "main")
	gitOK(t, runner, repo, "config", "user.email", "test@example.com")
	gitOK(t, runner, repo, "config", "user.name", "Agent Hub Test")
	gitOK(t, runner, repo, "config", "core.autocrlf", "false")
	writeFile(t, filepath.Join(repo, "app.txt"), "base\n")
	gitOK(t, runner, repo, "add", "-A")
	gitOK(t, runner, repo, "commit", "-m", "init")
	return repo
}

func gitOK(t *testing.T, runner ExecRunner, dir string, args ...string) {
	t.Helper()
	result := runner.Git(context.Background(), dir, args...)
	if result.ExitCode != 0 {
		t.Fatalf("git %v failed: stdout=%q stderr=%q", args, result.Stdout, result.Stderr)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}
