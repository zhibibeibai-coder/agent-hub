package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
)

func (s *receptionistShell) createWorkOrder(goal string) *workOrder {
	task := s.prepareWorkOrderPlan(goal, "")
	fmt.Printf("Prepared work order #%d in %s\n", task.ID, filepath.Clean(task.Workspace))
	fmt.Printf("Task type: %s | Route: %s\n", task.TaskType, task.Route)
	fmt.Print(receptionistpolicy.RenderWorkOrderPlan(task.Plan))
	fmt.Printf("Use /approve %d to dispatch this whole plan, or /reject %d to cancel.\n", task.ID, task.ID)
	return task
}

func (s *receptionistShell) prepareWorkOrderPlan(goal, riskReason string) *workOrder {
	task := s.createWorkOrderAsync(goal)
	waitingOn := "whole plan approval"
	summary := "Coordinator proposed a swarm plan and is waiting for user approval."
	if task.TaskType == "research-paper" && task.Route == "pipeline:science-paper" {
		waitingOn = "research contract requires PI approval"
		summary = "Coordinator proposed a research contract and is waiting for PI approval before running experiments."
	}
	if strings.TrimSpace(riskReason) != "" {
		summary = fmt.Sprintf("Coordinator proposed a swarm plan. Risk approval required: %s", riskReason)
	}
	task, _ = s.store.Update(task.ID, func(task *workOrder) {
		task.Status = "waiting"
		task.WaitingOn = waitingOn
		task.Summary = summary
		task.Plan.RiskReason = riskReason
	})
	return task
}

func (s *receptionistShell) createWorkOrderAsync(goal string) *workOrder {
	cwd, _ := os.Getwd()
	decision := receptionistpolicy.ClassifyWorkOrder(goal)
	return s.store.Create(goal, cwd, decision)
}
