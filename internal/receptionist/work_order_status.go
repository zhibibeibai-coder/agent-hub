package receptionist

import (
	"sort"
	"strings"
	"time"
)

type WorkOrderStatus struct {
	At                  time.Time                          `json:"at"`
	NextTaskID          int                                `json:"next_task_id"`
	NextEventSequence   int64                              `json:"next_event_sequence"`
	LatestEventSequence int64                              `json:"latest_event_sequence"`
	Foreground          int                                `json:"foreground"`
	Total               int                                `json:"total"`
	Queued              int                                `json:"queued"`
	Running             int                                `json:"running"`
	Waiting             int                                `json:"waiting"`
	Completed           int                                `json:"completed"`
	Failed              int                                `json:"failed"`
	Rejected            int                                `json:"rejected"`
	Interrupted         int                                `json:"interrupted"`
	Other               int                                `json:"other"`
	ActiveTasks         []WorkOrderStatusTask              `json:"active_tasks,omitempty"`
	LatestEvents        []WorkOrderStatusEvent             `json:"latest_events,omitempty"`
	WorkerFleet         *WorkOrderWorkerFleet              `json:"worker_fleet,omitempty"`
	AgentRoster         *WorkOrderAgentRoster              `json:"agent_roster,omitempty"`
	DaemonQueue         *WorkOrderDaemonQueue              `json:"daemon_queue,omitempty"`
	DispatchCapacity    *WorkOrderDispatchCapacity         `json:"dispatch_capacity,omitempty"`
	WorkerProcesses     *WorkOrderWorkerProcessSupervision `json:"worker_process_supervision,omitempty"`
	DAGPlans            *WorkOrderDAGPlans                 `json:"dag_plans,omitempty"`
	PipelineTemplates   *WorkOrderPipelineTemplates        `json:"pipeline_templates,omitempty"`
	DAGNodes            *WorkOrderDAGNodes                 `json:"dag_nodes,omitempty"`
	DAGMetrics          *WorkOrderDAGMetrics               `json:"dag_metrics,omitempty"`
	MemoryMounts        *WorkOrderMemoryMounts             `json:"memory_mounts,omitempty"`
	SessionStore        *WorkOrderSessionStore             `json:"session_store,omitempty"`
	VaultRefs           *WorkOrderVaultRefs                `json:"vault_refs,omitempty"`
	SkillRefs           *WorkOrderSkillRefs                `json:"skill_refs,omitempty"`
	EnvironmentRefs     *WorkOrderEnvironmentRefs          `json:"environment_refs,omitempty"`
	ModelEfficiency     *WorkOrderModelEfficiency          `json:"model_efficiency,omitempty"`
	TokenPolicy         *WorkOrderTokenPolicy              `json:"token_policy,omitempty"`
	WorkerLaunches      []WorkOrderLaunchStatus            `json:"worker_launches,omitempty"`
}

type WorkOrderStatusTask struct {
	ID                  int       `json:"id"`
	RunID               string    `json:"run_id,omitempty"`
	Goal                string    `json:"goal,omitempty"`
	TaskType            string    `json:"task_type,omitempty"`
	Route               string    `json:"route,omitempty"`
	Status              string    `json:"status"`
	Priority            int       `json:"priority,omitempty"`
	WaitingOn           string    `json:"waiting_on,omitempty"`
	Summary             string    `json:"summary,omitempty"`
	Error               string    `json:"error,omitempty"`
	ResumeCount         int       `json:"resume_count,omitempty"`
	NodeRunCount        int       `json:"node_run_count,omitempty"`
	NodeCheckpointCount int       `json:"node_checkpoint_count,omitempty"`
	LastEventSequence   int64     `json:"last_event_sequence,omitempty"`
	LastHeartbeat       time.Time `json:"last_heartbeat,omitempty"`
	StartedAt           time.Time `json:"started_at,omitempty"`
	FinishedAt          time.Time `json:"finished_at,omitempty"`
}

type WorkOrderStatusEvent struct {
	Sequence int64     `json:"sequence"`
	TaskID   int       `json:"task_id"`
	Goal     string    `json:"goal,omitempty"`
	At       time.Time `json:"at"`
	Kind     string    `json:"kind,omitempty"`
	Status   string    `json:"status,omitempty"`
	Summary  string    `json:"summary,omitempty"`
	Waiting  string    `json:"waiting,omitempty"`
	Error    string    `json:"error,omitempty"`
	Detail   string    `json:"detail,omitempty"`
}

type WorkOrderWorkerFleet struct {
	PoolSize          int                     `json:"pool_size"`
	Active            int                     `json:"active"`
	QueueDepth        int64                   `json:"queue_depth"`
	TotalDispatched   int64                   `json:"total_dispatched"`
	TotalCompleted    int64                   `json:"total_completed"`
	TotalFailed       int64                   `json:"total_failed"`
	PeakQueueDepth    int64                   `json:"peak_queue_depth"`
	DaemonMaxInFlight int                     `json:"daemon_max_in_flight,omitempty"`
	Workers           []WorkOrderWorkerStatus `json:"workers,omitempty"`
}

type WorkOrderWorkerStatus struct {
	Name              string   `json:"name"`
	Backends          []string `json:"backends,omitempty"`
	BackendCapable    bool     `json:"backend_capable"`
	BackendBlind      bool     `json:"backend_blind,omitempty"`
	InFlight          int64    `json:"in_flight"`
	SupportsSandbox   bool     `json:"supports_sandbox"`
	SupportsGoroutine bool     `json:"supports_goroutine"`
}

func BuildWorkOrderStatus(snapshot WorkOrderSnapshot, now time.Time) WorkOrderStatus {
	return BuildWorkOrderStatusWithFleet(snapshot, now, nil)
}

func BuildWorkOrderStatusWithFleet(snapshot WorkOrderSnapshot, now time.Time, fleet *WorkOrderWorkerFleet) WorkOrderStatus {
	return BuildWorkOrderStatusWithObservations(snapshot, now, fleet, nil)
}

func BuildWorkOrderStatusWithObservations(snapshot WorkOrderSnapshot, now time.Time, fleet *WorkOrderWorkerFleet, launches []WorkOrderLaunchStatus) WorkOrderStatus {
	return BuildWorkOrderStatusWithRuntimeObservations(snapshot, now, fleet, nil, nil, nil, nil, nil, nil, launches)
}

func BuildWorkOrderStatusWithRuntimeObservations(snapshot WorkOrderSnapshot, now time.Time, fleet *WorkOrderWorkerFleet, agentRoster *WorkOrderAgentRoster, daemon *WorkOrderDaemonQueue, dispatch *WorkOrderDispatchCapacity, dagNodes *WorkOrderDAGNodes, dagMetrics *WorkOrderDAGMetrics, memoryMounts *WorkOrderMemoryMounts, launches []WorkOrderLaunchStatus) WorkOrderStatus {
	return BuildWorkOrderStatusWithRuntimeObservationSet(snapshot, now, WorkOrderRuntimeObservations{
		WorkerFleet:      fleet,
		AgentRoster:      agentRoster,
		DaemonQueue:      daemon,
		DispatchCapacity: dispatch,
		DAGNodes:         dagNodes,
		DAGMetrics:       dagMetrics,
		MemoryMounts:     memoryMounts,
		WorkerLaunches:   launches,
	})
}

func BuildWorkOrderStatusWithRuntimeObservationSet(snapshot WorkOrderSnapshot, now time.Time, observations WorkOrderRuntimeObservations) WorkOrderStatus {
	if now.IsZero() {
		now = time.Now()
	}
	status := WorkOrderStatus{
		At:                  now,
		NextTaskID:          snapshot.NextTaskID,
		NextEventSequence:   snapshot.NextEventSequence,
		LatestEventSequence: snapshot.NextEventSequence,
		Foreground:          snapshot.Foreground,
	}
	events := make([]WorkOrderStatusEvent, 0)
	for _, task := range snapshot.Tasks {
		if task == nil {
			continue
		}
		status.Total++
		normalizedStatus := strings.ToLower(strings.TrimSpace(task.Status))
		switch normalizedStatus {
		case "queued":
			status.Queued++
		case "running":
			status.Running++
		case "waiting":
			status.Waiting++
		case "completed":
			status.Completed++
		case "failed":
			status.Failed++
		case "rejected":
			status.Rejected++
		case "interrupted":
			status.Interrupted++
		default:
			status.Other++
		}
		if isActiveStatus(normalizedStatus) {
			status.ActiveTasks = append(status.ActiveTasks, summarizeStatusTask(task))
		}
		events = append(events, summarizeStatusEvents(task)...)
	}
	sortStatusTasks(status.ActiveTasks)
	status.LatestEvents = latestStatusEvents(events, 20)
	status.WorkerFleet = cloneWorkerFleet(observations.WorkerFleet)
	status.AgentRoster = cloneWorkOrderAgentRoster(observations.AgentRoster)
	status.DaemonQueue = cloneWorkOrderDaemonQueue(observations.DaemonQueue)
	status.DispatchCapacity = cloneWorkOrderDispatchCapacity(observations.DispatchCapacity)
	status.WorkerProcesses = cloneWorkOrderWorkerProcessSupervision(observations.WorkerProcesses)
	status.DAGPlans = cloneWorkOrderDAGPlans(observations.DAGPlans)
	status.PipelineTemplates = cloneWorkOrderPipelineTemplates(observations.PipelineTemplates)
	status.DAGNodes = cloneWorkOrderDAGNodes(observations.DAGNodes)
	status.DAGMetrics = cloneWorkOrderDAGMetrics(observations.DAGMetrics)
	status.MemoryMounts = cloneWorkOrderMemoryMounts(observations.MemoryMounts)
	status.SessionStore = cloneWorkOrderSessionStore(observations.SessionStore)
	status.VaultRefs = cloneWorkOrderVaultRefs(observations.VaultRefs)
	status.SkillRefs = cloneWorkOrderSkillRefs(observations.SkillRefs)
	status.EnvironmentRefs = cloneWorkOrderEnvironmentRefs(observations.EnvironmentRefs)
	status.ModelEfficiency = cloneWorkOrderModelEfficiency(observations.ModelEfficiency)
	status.TokenPolicy = cloneWorkOrderTokenPolicy(observations.TokenPolicy)
	status.WorkerLaunches = cloneWorkerLaunchStatuses(observations.WorkerLaunches)
	return status
}

func WriteWorkOrderStatusFile(path string, snapshot WorkOrderSnapshot, now time.Time) error {
	return WriteWorkOrderStatusFileWithFleet(path, snapshot, now, nil)
}

func WriteWorkOrderStatusFileWithFleet(path string, snapshot WorkOrderSnapshot, now time.Time, fleet *WorkOrderWorkerFleet) error {
	return WriteWorkOrderStatusFileWithObservations(path, snapshot, now, fleet, nil)
}

func WriteWorkOrderStatusFileWithObservations(path string, snapshot WorkOrderSnapshot, now time.Time, fleet *WorkOrderWorkerFleet, launches []WorkOrderLaunchStatus) error {
	return WriteWorkOrderStatusFileWithRuntimeObservations(path, snapshot, now, fleet, nil, nil, nil, nil, nil, nil, launches)
}

func WriteWorkOrderStatusFileWithRuntimeObservations(path string, snapshot WorkOrderSnapshot, now time.Time, fleet *WorkOrderWorkerFleet, agentRoster *WorkOrderAgentRoster, daemon *WorkOrderDaemonQueue, dispatch *WorkOrderDispatchCapacity, dagNodes *WorkOrderDAGNodes, dagMetrics *WorkOrderDAGMetrics, memoryMounts *WorkOrderMemoryMounts, launches []WorkOrderLaunchStatus) error {
	return WriteWorkOrderStatusFileWithRuntimeObservationSet(path, snapshot, now, WorkOrderRuntimeObservations{
		WorkerFleet:      fleet,
		AgentRoster:      agentRoster,
		DaemonQueue:      daemon,
		DispatchCapacity: dispatch,
		DAGNodes:         dagNodes,
		DAGMetrics:       dagMetrics,
		MemoryMounts:     memoryMounts,
		WorkerLaunches:   launches,
	})
}

func isActiveStatus(status string) bool {
	switch status {
	case "queued", "running", "waiting", "failed", "interrupted":
		return true
	default:
		return false
	}
}

func summarizeStatusTask(task *WorkOrder) WorkOrderStatusTask {
	summary := WorkOrderStatusTask{
		ID:                  task.ID,
		RunID:               task.RunID,
		Goal:                task.Goal,
		TaskType:            task.TaskType,
		Route:               task.Route,
		Status:              task.Status,
		Priority:            task.Priority,
		WaitingOn:           task.WaitingOn,
		Summary:             task.Summary,
		Error:               task.Err,
		ResumeCount:         task.ResumeCount,
		NodeRunCount:        len(task.NodeRuns),
		NodeCheckpointCount: len(task.NodeCheckpoints),
		LastHeartbeat:       task.LastHeartbeat,
		StartedAt:           task.StartedAt,
		FinishedAt:          task.FinishedAt,
	}
	for _, event := range task.Timeline {
		if event.Sequence > summary.LastEventSequence {
			summary.LastEventSequence = event.Sequence
		}
	}
	return summary
}

func summarizeStatusEvents(task *WorkOrder) []WorkOrderStatusEvent {
	if task == nil || len(task.Timeline) == 0 {
		return nil
	}
	events := make([]WorkOrderStatusEvent, 0, len(task.Timeline))
	for _, event := range task.Timeline {
		if event.Sequence <= 0 {
			continue
		}
		events = append(events, WorkOrderStatusEvent{
			Sequence: event.Sequence,
			TaskID:   task.ID,
			Goal:     task.Goal,
			At:       event.At,
			Kind:     event.Kind,
			Status:   event.Status,
			Summary:  event.Summary,
			Waiting:  event.Waiting,
			Error:    event.Error,
			Detail:   event.Detail,
		})
	}
	return events
}

func sortStatusTasks(tasks []WorkOrderStatusTask) {
	sort.SliceStable(tasks, func(i, j int) bool {
		if tasks[i].Priority == tasks[j].Priority {
			return tasks[i].ID < tasks[j].ID
		}
		return tasks[i].Priority > tasks[j].Priority
	})
}

func latestStatusEvents(events []WorkOrderStatusEvent, limit int) []WorkOrderStatusEvent {
	if len(events) == 0 {
		return nil
	}
	sort.SliceStable(events, func(i, j int) bool {
		return events[i].Sequence < events[j].Sequence
	})
	if limit > 0 && len(events) > limit {
		events = events[len(events)-limit:]
	}
	out := make([]WorkOrderStatusEvent, len(events))
	copy(out, events)
	return out
}

func cloneWorkerFleet(fleet *WorkOrderWorkerFleet) *WorkOrderWorkerFleet {
	if fleet == nil {
		return nil
	}
	cloned := *fleet
	if len(fleet.Workers) > 0 {
		cloned.Workers = make([]WorkOrderWorkerStatus, len(fleet.Workers))
		for i, worker := range fleet.Workers {
			cloned.Workers[i] = worker
			if len(worker.Backends) > 0 {
				cloned.Workers[i].Backends = append([]string(nil), worker.Backends...)
			}
		}
	}
	return &cloned
}
