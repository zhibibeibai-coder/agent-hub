package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
)

func (s *receptionistShell) handleBuiltIn(line string) bool {
	lower := strings.ToLower(strings.TrimSpace(line))
	switch {
	case lower == "exit" || lower == "quit":
		fmt.Println("Reception desk closing.")
		os.Exit(0)
		return true
	case s.handleObservabilityBuiltIn(lower):
		return true
	case lower == "/events" || strings.HasPrefix(lower, "/events "):
		afterSequence := int64(-1)
		cursor := ""
		if len(line) > len("/events") {
			cursor = strings.TrimSpace(line[len("/events"):])
		}
		if cursor != "" {
			parsed, ok := receptionistpolicy.ParseNotificationCursor(cursor)
			if !ok {
				fmt.Printf("Invalid event cursor: %s\n", cursor)
				return true
			}
			afterSequence = parsed
		}
		fmt.Print(s.renderNotifications(afterSequence))
		return true
	case strings.HasPrefix(lower, "/task "):
		id, ok := parseTaskID(lower, "/task ")
		if ok {
			fmt.Print(s.renderTaskDetail(id))
		}
		return true
	case strings.HasPrefix(lower, "/approve "):
		id, ok := parseTaskID(lower, "/approve ")
		if ok {
			s.approveTask(id)
		}
		return true
	case strings.HasPrefix(lower, "/reject "):
		id, ok := parseTaskID(lower, "/reject ")
		if ok {
			s.rejectTask(id)
		}
		return true
	case strings.HasPrefix(lower, "/cancel "):
		id, ok := parseTaskID(lower, "/cancel ")
		if ok {
			s.cancelTask(id)
		}
		return true
	case strings.HasPrefix(lower, "/summary "):
		id, ok := parseTaskID(lower, "/summary ")
		if ok {
			fmt.Print(s.renderTaskSummary(id))
		}
		return true
	case strings.HasPrefix(lower, "/replace "):
		id, nodeID, replacement, ok := parseReplaceCommand(line)
		if ok {
			s.replaceNode(id, nodeID, replacement)
		}
		return true
	case strings.HasPrefix(lower, "/accept-policy-replacement "):
		id, nodeID, replacement, ok := parseAcceptPolicyReplacementCommand(line)
		if ok {
			s.acceptPolicyReplacement(id, nodeID, replacement)
		}
		return true
	case strings.HasPrefix(lower, "/accept-and-rerun-policy-replacement "):
		id, nodeID, replacement, ok := parseAcceptAndRerunPolicyReplacementCommand(line)
		if ok {
			s.acceptAndRerunPolicyReplacement(id, nodeID, replacement)
		}
		return true
	case strings.HasPrefix(lower, "/rerun "):
		id, ok := parseTaskID(lower, "/rerun ")
		if ok {
			s.rerunTask(id)
		}
		return true
	case strings.HasPrefix(lower, "/rerun-node "):
		id, nodeID, ok := parseRerunNodeCommand(line)
		if ok {
			s.rerunReplacementNode(id, nodeID)
		}
		return true
	case strings.HasPrefix(lower, "/rerun-branch "):
		id, nodeID, ok := parseRerunNodeCommand(strings.Replace(line, "/rerun-branch", "/rerun-node", 1))
		if ok {
			s.rerunReplacementBranch(id, nodeID)
		}
		return true
	case isSessionBuiltIn(lower):
		s.handleSessionBuiltIn(line, lower)
		return true
	case lower == "/help":
		fmt.Print(s.renderHelp())
		return true
	default:
		if action, ok := receptionistpolicy.ParseDeskAction(line); ok {
			s.handleDeskAction(action)
			return true
		}
		return false
	}
}

func (s *receptionistShell) handleDeskAction(action receptionistpolicy.DeskAction) {
	switch action.Kind {
	case receptionistpolicy.DeskActionShowTasks:
		fmt.Print(s.renderTaskHall())
	case receptionistpolicy.DeskActionShowMailbox:
		fmt.Print(s.renderMailbox())
	case receptionistpolicy.DeskActionShowEvents:
		fmt.Print(s.renderNotifications(-1))
	case receptionistpolicy.DeskActionShowTask:
		fmt.Print(s.renderTaskDetail(action.TaskID))
	case receptionistpolicy.DeskActionExplainTask,
		receptionistpolicy.DeskActionShowArtifacts,
		receptionistpolicy.DeskActionShowCheckpoints,
		receptionistpolicy.DeskActionShowFailures:
		fmt.Print(s.renderTaskAnswer(action.TaskID, action.Kind))
	case receptionistpolicy.DeskActionSummarizeTask:
		fmt.Print(s.renderTaskSummary(action.TaskID))
	case receptionistpolicy.DeskActionApprove:
		s.approveTask(action.TaskID)
	case receptionistpolicy.DeskActionReject:
		s.rejectTask(action.TaskID)
	case receptionistpolicy.DeskActionCancel:
		s.cancelTask(action.TaskID)
	case receptionistpolicy.DeskActionReplace:
		s.replaceNode(action.TaskID, action.NodeID, action.ReplacementGoal)
	case receptionistpolicy.DeskActionRerun:
		s.rerunTask(action.TaskID)
	case receptionistpolicy.DeskActionHelp:
		fmt.Print(s.renderHelp())
	case receptionistpolicy.DeskActionExit:
		fmt.Println("Reception desk closing.")
		os.Exit(0)
	}
}

func (s *receptionistShell) renderTaskSummary(id int) string {
	task, ok := s.store.Focus(id)
	if !ok {
		return fmt.Sprintf("Task #%d not found.\n", id)
	}
	return receptionistpolicy.RenderWorkOrderSummary(task)
}

func parseTaskID(line, prefix string) (int, bool) {
	idStr := strings.TrimSpace(strings.TrimPrefix(line, prefix))
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Printf("Invalid task id: %s\n", idStr)
		return 0, false
	}
	return id, true
}

func (s *receptionistShell) approveTask(id int) {
	task, ok := s.store.Get(id)
	if !ok {
		fmt.Printf("Task #%d not found.\n", id)
		return
	}
	if task.Status != "waiting" {
		fmt.Printf("Task #%d is not waiting for approval (status: %s).\n", id, task.Status)
		return
	}
	s.store.Update(id, func(task *workOrder) {
		task.Status = "queued"
		task.WaitingOn = ""
		task.Summary = "Approved by user. Dispatching to swarm."
	})
	fmt.Printf("Task #%d approved. Dispatching.\n", id)
	s.dispatchWorkOrder(id)
}

func (s *receptionistShell) rejectTask(id int) {
	task, ok := s.store.Get(id)
	if !ok {
		fmt.Printf("Task #%d not found.\n", id)
		return
	}
	if task.Status != "waiting" {
		fmt.Printf("Task #%d is not waiting for approval (status: %s).\n", id, task.Status)
		return
	}
	s.store.Update(id, func(task *workOrder) {
		task.Status = "rejected"
		task.WaitingOn = ""
		task.Summary = "Rejected by user."
		task.FinishedAt = time.Now()
	})
	fmt.Printf("Task #%d rejected.\n", id)
}

func (s *receptionistShell) cancelTask(id int) {
	task, ok := s.store.Get(id)
	if !ok {
		fmt.Printf("Task #%d not found.\n", id)
		return
	}
	switch task.Status {
	case "running":
		if s.runner != nil && s.runner.Cancel(id, "Canceled by user from task hall.") {
			fmt.Printf("Task #%d cancellation requested.\n", id)
			return
		}
		fmt.Printf("Task #%d is running but no active runner cancellation handle was found.\n", id)
	case "queued":
		s.store.Update(id, func(task *workOrder) {
			task.Status = "interrupted"
			task.WaitingOn = ""
			task.Err = "canceled before runner claimed task"
			task.Summary = "Canceled by user before execution started."
			task.FinishedAt = time.Now()
		})
		fmt.Printf("Task #%d canceled before execution.\n", id)
	case "waiting":
		s.rejectTask(id)
	default:
		fmt.Printf("Task #%d is not cancelable from status %s.\n", id, task.Status)
	}
}

func (s *receptionistShell) rerunTask(id int) {
	task, ok := s.store.Get(id)
	if !ok {
		fmt.Printf("Task #%d not found.\n", id)
		return
	}
	if task.Status != "failed" && task.Status != "interrupted" {
		fmt.Printf("Task #%d is not in a rerunnable state (status: %s).\n", id, task.Status)
		return
	}
	s.store.Update(id, func(task *workOrder) {
		task.Status = "queued"
		task.Err = ""
		task.Summary = "Re-queued by user."
		task.StartedAt = time.Time{}
		task.FinishedAt = time.Time{}
		task.ResumeCount++
	})
	fmt.Printf("Task #%d re-queued. Dispatching.\n", id)
	s.dispatchWorkOrder(id)
}
