package gitops

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type WorktreeLease struct {
	Runner  Runner
	Report  types.WorktreeReport
	Policy  types.WorktreePolicy
	Cleanup bool
}

func PrepareWorktree(ctx context.Context, policy types.WorktreePolicy, nodeID, fallbackRepo string, runner Runner) (*WorktreeLease, error) {
	if !policy.Enabled {
		return nil, nil
	}
	if runner == nil {
		runner = ExecRunner{}
	}
	repoDir := firstNonEmpty(policy.RepoDir, fallbackRepo)
	if strings.TrimSpace(repoDir) == "" {
		return nil, fmt.Errorf("worktree repo directory is required")
	}
	repoDir, err := filepath.Abs(repoDir)
	if err != nil {
		return nil, err
	}
	unlock := lockRepo(repoDir)
	defer unlock()
	if dirty := runner.Git(ctx, repoDir, "status", "--porcelain"); dirty.ExitCode != 0 || strings.TrimSpace(dirty.Stdout) != "" {
		return nil, fmt.Errorf("source repo must be clean before worktree isolation")
	}
	baseRef := policy.BaseRef
	if baseRef == "" {
		base := runner.Git(ctx, repoDir, "rev-parse", "--abbrev-ref", "HEAD")
		if base.ExitCode != 0 {
			return nil, fmt.Errorf("resolve base ref: %s", strings.TrimSpace(base.Stderr))
		}
		baseRef = strings.TrimSpace(base.Stdout)
	}
	branch := firstNonEmpty(policy.Branch, "agent-hub/"+safeRef(nodeID)+"-"+time.Now().Format("20060102150405"))
	worktreeDir := policy.WorktreeDir
	if worktreeDir == "" {
		worktreeDir, err = os.MkdirTemp("", "agent-hub-worktree-"+safeRef(nodeID)+"-*")
		if err != nil {
			return nil, err
		}
	}
	worktreeDir, err = filepath.Abs(worktreeDir)
	if err != nil {
		return nil, err
	}
	add := runner.Git(ctx, repoDir, "worktree", "add", "-b", branch, worktreeDir, baseRef)
	if add.ExitCode != 0 {
		return nil, fmt.Errorf("git worktree add: %s", strings.TrimSpace(add.Stderr))
	}
	return &WorktreeLease{
		Runner:  runner,
		Policy:  policy,
		Cleanup: policy.Cleanup,
		Report: types.WorktreeReport{
			Enabled:              true,
			Status:               "prepared",
			RepoDir:              repoDir,
			WorktreeDir:          worktreeDir,
			Branch:               branch,
			BaseRef:              baseRef,
			VerificationCommands: append([]string(nil), policy.VerificationCommands...),
		},
	}, nil
}

func (l *WorktreeLease) Finish(ctx context.Context, policy types.WorktreePolicy, nodeID string) types.WorktreeReport {
	if l == nil {
		return types.WorktreeReport{}
	}
	policy = effectivePolicy(l.Policy, policy)
	if l.Cleanup {
		defer l.Runner.Git(context.Background(), l.Report.RepoDir, "worktree", "remove", "--force", l.Report.WorktreeDir)
	}
	report := l.Report
	if policy.AutoMerge && len(nonEmptyCommands(policy.VerificationCommands)) == 0 {
		report.Status = "verification_required"
		report.Error = "auto-merge requires verification commands"
		return report
	}
	report.Verification = runVerification(ctx, l.Runner, report.WorktreeDir, policy.VerificationCommands)
	for _, command := range report.Verification {
		if command.ExitCode != 0 {
			report.Status = "verification_failed"
			report.Error = "verification command failed: " + command.Command
			return report
		}
	}
	if add := l.Runner.Git(ctx, report.WorktreeDir, "add", "-A"); add.ExitCode != 0 {
		return failReport(report, "stage changes: "+strings.TrimSpace(add.Stderr))
	}
	if diff := l.Runner.Git(ctx, report.WorktreeDir, "diff", "--cached", "--quiet"); diff.ExitCode == 0 {
		report.Status = "no_changes"
		return report
	}
	msg := "agent-hub node " + firstNonEmpty(nodeID, report.Branch)
	if commit := l.Runner.Git(ctx, report.WorktreeDir, "commit", "-m", msg); commit.ExitCode != 0 {
		return failReport(report, "commit changes: "+strings.TrimSpace(commit.Stderr))
	}
	if rev := l.Runner.Git(ctx, report.WorktreeDir, "rev-parse", "HEAD"); rev.ExitCode == 0 {
		report.Commit = strings.TrimSpace(rev.Stdout)
	}
	if !policy.AutoMerge {
		report.Status = "verified_unmerged"
		return report
	}
	return mergeBranch(ctx, l.Runner, report)
}

func effectivePolicy(base, override types.WorktreePolicy) types.WorktreePolicy {
	if len(override.VerificationCommands) > 0 {
		base.VerificationCommands = append([]string(nil), override.VerificationCommands...)
	}
	if override.AutoMerge {
		base.AutoMerge = true
	}
	if override.Cleanup {
		base.Cleanup = true
	}
	return base
}

func (l *WorktreeLease) Abort(reason string) types.WorktreeReport {
	if l == nil {
		return types.WorktreeReport{}
	}
	if l.Cleanup {
		l.Runner.Git(context.Background(), l.Report.RepoDir, "worktree", "remove", "--force", l.Report.WorktreeDir)
	}
	report := l.Report
	report.Status = "abandoned"
	report.Error = reason
	return report
}

func runVerification(ctx context.Context, runner Runner, dir string, commands []string) []types.WorktreeCommandReport {
	commands = nonEmptyCommands(commands)
	reports := make([]types.WorktreeCommandReport, 0, len(commands))
	for _, command := range commands {
		result := runner.Shell(ctx, dir, command)
		reports = append(reports, types.WorktreeCommandReport{
			Command: command, ExitCode: result.ExitCode, Stdout: result.Stdout, Stderr: result.Stderr,
		})
		if result.ExitCode != 0 {
			break
		}
	}
	return reports
}

func nonEmptyCommands(commands []string) []string {
	out := make([]string, 0, len(commands))
	for _, command := range commands {
		if strings.TrimSpace(command) != "" {
			out = append(out, command)
		}
	}
	return out
}

func mergeBranch(ctx context.Context, runner Runner, report types.WorktreeReport) types.WorktreeReport {
	unlock := lockRepo(report.RepoDir)
	defer unlock()
	if dirty := runner.Git(ctx, report.RepoDir, "status", "--porcelain"); dirty.ExitCode != 0 || strings.TrimSpace(dirty.Stdout) != "" {
		return failReport(report, "source repo changed before merge")
	}
	if report.BaseRef != "HEAD" {
		if checkout := runner.Git(ctx, report.RepoDir, "checkout", report.BaseRef); checkout.ExitCode != 0 {
			return failReport(report, "checkout base ref: "+strings.TrimSpace(checkout.Stderr))
		}
	}
	merge := runner.Git(ctx, report.RepoDir, "merge", "--no-ff", "--no-edit", report.Branch)
	if merge.ExitCode != 0 {
		runner.Git(context.Background(), report.RepoDir, "merge", "--abort")
		report.Status = "merge_conflict"
		report.Error = strings.TrimSpace(merge.Stderr)
		if report.Error == "" {
			report.Error = strings.TrimSpace(merge.Stdout)
		}
		return report
	}
	report.Status = "merged"
	report.Merged = true
	return report
}

func failReport(report types.WorktreeReport, reason string) types.WorktreeReport {
	report.Status = "failed"
	report.Error = reason
	return report
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func safeRef(value string) string {
	var b strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '-' || r == '_' || r == '/':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	return strings.Trim(b.String(), "-/")
}
