package gitops

import (
	"context"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestWorktreeFlowSerializesConcurrentCleanMergesForSameRepo(t *testing.T) {
	ctx := context.Background()
	runner := ExecRunner{}
	repo := initRepo(t, runner)

	leaseA := prepareParallelLease(t, ctx, runner, repo, "agent/test-parallel-a", "code-a")
	leaseB := prepareParallelLease(t, ctx, runner, repo, "agent/test-parallel-b", "code-b")
	writeFile(t, filepath.Join(leaseA.Report.WorktreeDir, "feature-a.txt"), "a\n")
	writeFile(t, filepath.Join(leaseB.Report.WorktreeDir, "feature-b.txt"), "b\n")

	var wg sync.WaitGroup
	reports := make(chan types.WorktreeReport, 2)
	for _, lease := range []*WorktreeLease{leaseA, leaseB} {
		wg.Add(1)
		go func(l *WorktreeLease) {
			defer wg.Done()
			reports <- l.Finish(ctx, types.WorktreePolicy{
				VerificationCommands: []string{"git status --short"},
			}, l.Report.Branch)
		}(lease)
	}
	wg.Wait()
	close(reports)

	for report := range reports {
		if report.Status != "merged" || !report.Merged {
			t.Fatalf("expected both concurrent candidates to merge cleanly, got %#v", report)
		}
	}
	if got := readFile(t, filepath.Join(repo, "feature-a.txt")); got != "a\n" {
		t.Fatalf("expected feature-a merge, got %q", got)
	}
	if got := readFile(t, filepath.Join(repo, "feature-b.txt")); got != "b\n" {
		t.Fatalf("expected feature-b merge, got %q", got)
	}
	if status := runner.Git(ctx, repo, "status", "--porcelain"); strings.TrimSpace(status.Stdout) != "" {
		t.Fatalf("source repo should stay clean after concurrent merges, got %q", status.Stdout)
	}
}

func prepareParallelLease(t *testing.T, ctx context.Context, runner ExecRunner, repo, branch, nodeID string) *WorktreeLease {
	t.Helper()
	lease, err := PrepareWorktree(ctx, types.WorktreePolicy{
		Enabled: true, BaseRef: "main", Branch: branch,
		VerificationCommands: []string{"git status --short"}, AutoMerge: true, Cleanup: true,
	}, nodeID, repo, runner)
	if err != nil {
		t.Fatalf("PrepareWorktree(%s) returned error: %v", nodeID, err)
	}
	return lease
}
