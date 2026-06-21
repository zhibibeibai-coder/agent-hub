package orchestrator

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/session"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

// tryRecover attempts a single checkpoint-aware retry path.
//
// Recovery strategy (DAG ancestry first, agent history fallback):
//  1. If the node has an input checkpoint from a DAG edge, use that parent checkpoint.
//  2. Otherwise, fall back to the smartest checkpoint for the same agent role.
//
// This ensures recovery respects the DAG topology and doesn't inject state
// from unrelated branches or runs.
func (e *DAGEngine) tryRecover(ctx context.Context, node *types.Node, spec *types.ExecutionSpec, endpoint types.WorkerEndpoint) (types.Result, nodeRecoveryInfo, bool) {
	if ctx.Err() != nil || e.sessions == nil || spec == nil {
		return types.Result{}, nodeRecoveryInfo{}, false
	}
	if spec.TokenPolicy.RetryPreference == "semantic_review" {
		log.Printf("[recover] node %s skipped automatic recovery retry: token policy requested semantic review", node.ID)
		return types.Result{}, nodeRecoveryInfo{}, false
	}

	// Phase 1: Try DAG ancestry 鈥?use the parent checkpoint from the edge
	var recoveryCkpt *session.Checkpoint
	source := ""

	if spec.InputCheckpointID != "" {
		if parent := e.sessions.GetCheckpoint(spec.InputCheckpointID); parent != nil && !parent.Degraded {
			recoveryCkpt = parent
			source = "dag-edge"
		}
	}

	// Phase 2: Fallback to smartest checkpoint for same role
	if recoveryCkpt == nil {
		smart := e.sessions.GetSmartestCheckpoint(spec.Agent.Role)
		if smart == nil || smart.Degraded {
			return types.Result{}, nodeRecoveryInfo{}, false
		}
		recoveryCkpt = smart
		source = "agent-history"
	}

	log.Printf("[recover] node %s failed 鈥?retrying from %s checkpoint %s (role: %s, tokens: %d)",
		node.ID, source, recoveryCkpt.ID, spec.Agent.Role, recoveryCkpt.TokensUsed)

	recoverySpec := *spec
	recoverySpec.InputCheckpointID = recoveryCkpt.ID
	recoverySpec.WorkspaceSnapshotRef = recoveryCkpt.WorkspaceSnapshotRef
	recoverySpec.MemoryIDs = append([]string(nil), recoveryCkpt.MemoryIDs...)
	recoverySpec.MergedContext = cloneMap(recoveryCkpt.Context)
	recoverySpec.Input = strings.TrimSpace(fmt.Sprintf(
		"RECOVERY RETRY from %s checkpoint %s.\nOriginal goal: %s\n\nPrevious attempt failed. Use the restored checkpoint state but pursue the current node goal carefully.\n\nOriginal input:\n%s",
		source, recoveryCkpt.ID, spec.Goal, spec.Input))

	if err := e.restoreWorkspace(recoverySpec.WorkspaceSnapshotRef, recoverySpec.WorkspaceDir); err != nil {
		log.Printf("[recover] restore workspace failed: %v", err)
		return types.Result{}, nodeRecoveryInfo{}, false
	}

	res, err := endpoint(ctx, recoverySpec)
	if err == nil {
		err = enforceRequiredSandboxResult(recoverySpec, &res)
	}
	if err != nil {
		log.Printf("[recover] retry also failed: %v", err)
		return types.Result{}, nodeRecoveryInfo{}, false
	}
	res.FallbackReason = strings.TrimSpace(res.FallbackReason + "; recovered from " + source + " checkpoint " + recoveryCkpt.ID)
	return res, nodeRecoveryInfo{Recovered: true, Source: source, CheckpointID: recoveryCkpt.ID}, true
}

func (e *DAGEngine) snapshotSuccess(node *types.Node, res *types.Result, elapsed time.Duration) {
	_ = node
	_ = res
	_ = elapsed
}
