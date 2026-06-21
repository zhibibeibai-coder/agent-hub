package worker

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/zhibibeibai-coder/agent-hub/internal/gitops"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func (p *Pool) withWorktreeIsolation(ctx context.Context, spec types.ExecutionSpec, launch LaunchContract) (types.ExecutionSpec, LaunchContract, *gitops.WorktreeLease, error) {
	if !launch.Worktree.Enabled {
		return spec, launch, nil, nil
	}
	lease, err := gitops.PrepareWorktree(ctx, launch.Worktree, spec.NodeID, spec.WorkspaceDir, gitops.ExecRunner{})
	if err != nil {
		return spec, launch, nil, err
	}
	spec.WorkspaceDir = lease.Report.WorktreeDir
	launch.WorkspaceDir = lease.Report.WorktreeDir
	if launch.ArtifactDir != "" {
		launch.ArtifactDir = filepath.Join(lease.Report.WorktreeDir, "artifacts")
		spec.ArtifactDir = launch.ArtifactDir
	}
	return spec, launch, lease, nil
}

func finishWorktreeIsolation(ctx context.Context, lease *gitops.WorktreeLease, policy types.WorktreePolicy, nodeID string, res types.Result, err error) (types.Result, error) {
	if lease == nil {
		return res, err
	}
	if err != nil {
		res.Worktree = lease.Abort(err.Error())
		return res, err
	}
	report := lease.Finish(ctx, policy, nodeID)
	res.Worktree = report
	if worktreeReportFailed(report) {
		worktreeErr := fmt.Errorf("worktree isolation failed: %s", report.Error)
		res.Error = appendWorkerError(res.Error, worktreeErr.Error())
		res.Degraded = true
		res.FallbackReason = appendReason(res.FallbackReason, "worktree isolation failed")
		return res, worktreeErr
	}
	return res, nil
}

func worktreeReportFailed(report types.WorktreeReport) bool {
	switch report.Status {
	case "", "merged", "verified_unmerged", "no_changes":
		return false
	default:
		return true
	}
}

func appendWorkerError(existing, next string) string {
	existing = strings.TrimSpace(existing)
	next = strings.TrimSpace(next)
	if existing == "" {
		return next
	}
	if next == "" || strings.Contains(existing, next) {
		return existing
	}
	return existing + "; " + next
}
