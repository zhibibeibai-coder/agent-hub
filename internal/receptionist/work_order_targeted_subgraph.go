package receptionist

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func (r *WorkOrderRunner) RunReplacementSubgraph(ctx context.Context, taskID int, nodeID string) error {
	if err := r.RunReplacementNode(ctx, taskID, nodeID); err != nil {
		return err
	}
	ran := map[string]bool{nodeID: true}
	for {
		task, ok := r.store.Get(taskID)
		if !ok {
			return fmt.Errorf("task #%d not found", taskID)
		}
		next, ok := nextReadyDownstreamNode(task.Plan, nodeID, task.NodeCheckpoints, ran)
		if !ok {
			break
		}
		if err := r.runPlanNode(ctx, taskID, task, next, "executed_downstream_node", "downstream node recomputed after targeted replacement"); err != nil {
			return err
		}
		ran[next.ID] = true
	}
	r.store.Update(taskID, func(task *WorkOrder) {
		task.Summary = "Targeted replacement branch recomputed through available downstream nodes."
	})
	return nil
}

func (r *WorkOrderRunner) runPlanNode(ctx context.Context, taskID int, task *WorkOrder, planNode WorkPlanNode, status, reason string) error {
	dependencies, err := dependencyCheckpoints(task, planNode.DependsOn)
	if err != nil {
		return err
	}
	result, err := r.hub.RunTargetNode(ctx, targetNodeRequest(task, planNode, dependencies))
	if err != nil {
		return err
	}
	if len(result.Errors) > 0 {
		return fmt.Errorf(strings.Join(result.Errors, "; "))
	}
	r.store.Update(taskID, func(task *WorkOrder) {
		mergeTargetResultIntoWorkOrder(task, planNode.ID, result)
		task.NodeReplacements = append(task.NodeReplacements, NodeReplacement{
			NodeID:          planNode.ID,
			ReplacementGoal: planNode.Goal,
			Status:          status,
			Reason:          reason,
			CreatedAt:       time.Now(),
		})
	})
	return nil
}

func targetNodeRequest(task *WorkOrder, planNode WorkPlanNode, dependencies map[string]string) orchestrator.TargetNodeRequest {
	return orchestrator.TargetNodeRequest{
		RunID:                 fmt.Sprintf("%s-target-%s", valueOrDash(task.RunID), planNode.ID),
		Goal:                  task.Goal,
		Node:                  planNodeToTargetNode(task, planNode),
		BaselineCheckpointID:  task.BaselineCheckpointID,
		DependencyCheckpoints: dependencies,
		HostWorkspaceRoot:     task.Workspace,
	}
}

func planNodeToTargetNode(task *WorkOrder, planNode WorkPlanNode) *types.Node {
	return &types.Node{
		ID:        planNode.ID,
		DependsOn: append([]string(nil), planNode.DependsOn...),
		Task: types.Task{
			ID:    fmt.Sprintf("task-%d-%s-target", task.ID, planNode.ID),
			Goal:  planNode.Goal,
			Input: fmt.Sprintf("Targeted downstream recompute for work order #%d node %s.\nOriginal task goal: %s", task.ID, planNode.ID, task.Goal),
			Agent: types.AgentSpec{Role: planNode.Role, MaxRetries: planNode.MaxRetries},
		},
	}
}

func nextReadyDownstreamNode(plan WorkOrderPlan, rootID string, checkpoints map[string]string, ran map[string]bool) (WorkPlanNode, bool) {
	downstream := downstreamNodeSet(plan, rootID)
	for _, node := range plan.Nodes {
		if !downstream[node.ID] || ran[node.ID] {
			continue
		}
		ready := true
		for _, dep := range node.DependsOn {
			if strings.TrimSpace(checkpoints[dep]) == "" {
				ready = false
				break
			}
		}
		if ready {
			return node, true
		}
	}
	return WorkPlanNode{}, false
}

func downstreamNodeSet(plan WorkOrderPlan, rootID string) map[string]bool {
	out := map[string]bool{}
	changed := true
	for changed {
		changed = false
		for _, node := range plan.Nodes {
			if out[node.ID] || node.ID == rootID {
				continue
			}
			for _, dep := range node.DependsOn {
				if dep == rootID || out[dep] {
					out[node.ID] = true
					changed = true
					break
				}
			}
		}
	}
	return out
}
