package receptionist

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func (r *WorkOrderRunner) RunReplacementNode(ctx context.Context, taskID int, nodeID string) error {
	if r == nil || r.store == nil || r.hub == nil {
		return fmt.Errorf("targeted replacement runner is not configured")
	}
	task, ok := r.store.Get(taskID)
	if !ok {
		return fmt.Errorf("task #%d not found", taskID)
	}
	if task.Status != "failed" && task.Status != "interrupted" {
		return fmt.Errorf("task #%d is not ready for targeted replacement rerun from status %s", taskID, task.Status)
	}
	planNode, ok := workPlanNodeByID(task.Plan, nodeID)
	if !ok {
		return fmt.Errorf("node %q was not found in the work order plan", nodeID)
	}
	replacement, ok := latestPendingReplacement(task, nodeID)
	if !ok {
		return fmt.Errorf("node %q has no pending replacement rerun intent", nodeID)
	}
	dependencies, err := dependencyCheckpoints(task, planNode.DependsOn)
	if err != nil {
		return err
	}
	if len(planNode.DependsOn) == 0 && strings.TrimSpace(task.BaselineCheckpointID) == "" {
		return fmt.Errorf("task #%d has no baseline checkpoint for targeted rerun", taskID)
	}

	result, err := r.hub.RunTargetNode(ctx, orchestrator.TargetNodeRequest{
		RunID:                 fmt.Sprintf("%s-target-%s-%d", valueOrDash(task.RunID), nodeID, time.Now().UnixNano()),
		Goal:                  task.Goal,
		Node:                  replacementNode(task, planNode, replacement),
		BaselineCheckpointID:  task.BaselineCheckpointID,
		DependencyCheckpoints: dependencies,
		HostWorkspaceRoot:     task.Workspace,
	})
	if err != nil {
		markReplacementExecution(taskID, r.store, nodeID, "execution_failed", err.Error(), nil)
		return err
	}
	if len(result.Errors) > 0 {
		err := fmt.Errorf(strings.Join(result.Errors, "; "))
		markReplacementExecution(taskID, r.store, nodeID, "execution_failed", err.Error(), result)
		return err
	}
	markReplacementExecution(taskID, r.store, nodeID, "executed_target_node", "targeted replacement node executed; downstream nodes were not rerun", result)
	return nil
}

func replacementNode(task *WorkOrder, planNode WorkPlanNode, replacement NodeReplacement) *types.Node {
	return &types.Node{
		ID:        planNode.ID,
		DependsOn: append([]string(nil), planNode.DependsOn...),
		Task: types.Task{
			ID:    fmt.Sprintf("task-%d-%s-replacement", task.ID, planNode.ID),
			Goal:  replacement.ReplacementGoal,
			Input: fmt.Sprintf("Targeted replacement rerun for work order #%d node %s.\nOriginal task goal: %s", task.ID, planNode.ID, task.Goal),
			Agent: types.AgentSpec{Role: planNode.Role, MaxRetries: planNode.MaxRetries},
		},
	}
}

func markReplacementExecution(taskID int, store *WorkOrderStore, nodeID, status, reason string, result *orchestrator.RunResult) {
	store.Update(taskID, func(task *WorkOrder) {
		updateLatestReplacementStatus(task, nodeID, status, reason)
		if result != nil {
			mergeTargetResultIntoWorkOrder(task, nodeID, result)
		}
		task.Summary = reason
	})
}

func updateLatestReplacementStatus(task *WorkOrder, nodeID, status, reason string) {
	for i := len(task.NodeReplacements) - 1; i >= 0; i-- {
		if task.NodeReplacements[i].NodeID != nodeID || task.NodeReplacements[i].Status != "pending_rerun" {
			continue
		}
		task.NodeReplacements[i].Status = status
		task.NodeReplacements[i].Reason = strings.TrimSpace(reason)
		return
	}
}

func mergeTargetResultIntoWorkOrder(task *WorkOrder, nodeID string, result *orchestrator.RunResult) {
	ensureWorkOrderRunMaps(task)
	if run, ok := result.NodeRuns[nodeID]; ok {
		task.NodeRuns[nodeID] = run
	}
	if checkpoint := result.NodeCheckpoints[nodeID]; checkpoint != "" {
		task.NodeCheckpoints[nodeID] = checkpoint
	}
	if sessionID := result.NodeSessions[nodeID]; sessionID != "" {
		task.NodeSessions[nodeID] = sessionID
	}
	if backend := result.NodeBackends[nodeID]; backend != "" {
		task.NodeBackends[nodeID] = backend
	}
	if artifacts := result.NodeArtifacts[nodeID]; len(artifacts) > 0 {
		task.NodeArtifacts[nodeID] = cloneStringMap(artifacts)
	}
	if refs := result.NodeArtifactRefs[nodeID]; len(refs) > 0 {
		task.NodeArtifactRefs[nodeID] = cloneArtifactRefs(refs)
	}
	if proposals := result.NodeMemoryProposals[nodeID]; len(proposals) > 0 {
		task.NodeMemoryProposals[nodeID] = append([]types.MemoryProposal(nil), proposals...)
	}
	task.Result = mergeWorkOrderResult(task.Result, result, nodeID)
}

func ensureWorkOrderRunMaps(task *WorkOrder) {
	if task.NodeRuns == nil {
		task.NodeRuns = make(map[string]orchestrator.NodeRunRecord)
	}
	if task.NodeCheckpoints == nil {
		task.NodeCheckpoints = make(map[string]string)
	}
	if task.NodeSessions == nil {
		task.NodeSessions = make(map[string]string)
	}
	if task.NodeBackends == nil {
		task.NodeBackends = make(map[string]types.BackendType)
	}
	if task.NodeArtifacts == nil {
		task.NodeArtifacts = make(map[string]map[string]string)
	}
	if task.NodeArtifactRefs == nil {
		task.NodeArtifactRefs = make(map[string]map[string]types.ArtifactRef)
	}
	if task.NodeMemoryProposals == nil {
		task.NodeMemoryProposals = make(map[string][]types.MemoryProposal)
	}
}

func mergeWorkOrderResult(existing *orchestrator.RunResult, result *orchestrator.RunResult, nodeID string) *orchestrator.RunResult {
	if existing == nil {
		return result
	}
	if existing.NodeOutput == nil {
		existing.NodeOutput = make(map[string]string)
	}
	if output := result.NodeOutput[nodeID]; output != "" {
		existing.NodeOutput[nodeID] = output
		existing.FinalOutput = output
	}
	existing.NodeRuns[nodeID] = result.NodeRuns[nodeID]
	existing.NodeCheckpoints[nodeID] = result.NodeCheckpoints[nodeID]
	existing.NodeSessions[nodeID] = result.NodeSessions[nodeID]
	existing.NodeBackends[nodeID] = result.NodeBackends[nodeID]
	return existing
}

func latestPendingReplacement(task *WorkOrder, nodeID string) (NodeReplacement, bool) {
	for i := len(task.NodeReplacements) - 1; i >= 0; i-- {
		replacement := task.NodeReplacements[i]
		if replacement.NodeID == nodeID && replacement.Status == "pending_rerun" {
			return replacement, true
		}
	}
	return NodeReplacement{}, false
}

func dependencyCheckpoints(task *WorkOrder, deps []string) (map[string]string, error) {
	out := make(map[string]string, len(deps))
	for _, dep := range deps {
		checkpointID := task.NodeCheckpoints[dep]
		if strings.TrimSpace(checkpointID) == "" {
			return nil, fmt.Errorf("dependency %s has no checkpoint for targeted rerun", dep)
		}
		out[dep] = checkpointID
	}
	return out, nil
}

func workPlanNodeByID(plan WorkOrderPlan, nodeID string) (WorkPlanNode, bool) {
	for _, node := range plan.Nodes {
		if node.ID == nodeID {
			return node, true
		}
	}
	return WorkPlanNode{}, false
}
