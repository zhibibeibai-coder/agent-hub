package receptionist

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

type WorkOrder struct {
	ID                   int
	RunID                string
	Goal                 string
	TaskType             string
	Route                string
	Plan                 WorkOrderPlan
	Workspace            string
	Priority             int
	Artifacts            map[string]string
	ArtifactRefs         map[string]types.ArtifactRef
	Status               string
	SessionID            string
	BaselineCheckpointID string
	NodeRuns             map[string]orchestrator.NodeRunRecord
	NodeCheckpoints      map[string]string
	NodeSessions         map[string]string
	NodeBackends         map[string]types.BackendType
	NodeArtifacts        map[string]map[string]string
	NodeArtifactRefs     map[string]map[string]types.ArtifactRef
	NodeMemoryProposals  map[string][]types.MemoryProposal
	NodeReplacements     []NodeReplacement
	MemoryReviews        []types.MemoryReviewResult
	CreatedAt            time.Time
	StartedAt            time.Time
	FinishedAt           time.Time
	LastHeartbeat        time.Time
	ResumeCount          int
	Summary              string
	WaitingOn            string
	Timeline             []WorkOrderTimelineEvent
	Result               *orchestrator.RunResult
	Err                  string
}

type WorkOrderTimelineEvent struct {
	Sequence int64
	At       time.Time
	Kind     string
	Status   string
	Summary  string
	Detail   string
	Waiting  string
	Error    string
}

type WorkOrderNotification struct {
	Sequence int64
	Cursor   string
	TaskID   int
	Goal     string
	Event    WorkOrderTimelineEvent
}

type WorkOrderSnapshot struct {
	NextTaskID        int
	NextEventSequence int64
	Foreground        int
	Tasks             []*WorkOrder
}

type WorkOrderLoadReport struct {
	ResumeIDs []int
	Resumed   int
	Active    int
	Waiting   int
	Recovered int
}

type WorkOrderLoadOptions struct {
	RunningHeartbeatTTL time.Duration
	Now                 func() time.Time
}

type WorkOrderStore struct {
	mu                sync.RWMutex
	nextTaskID        int
	nextEventSequence int64
	foreground        int
	tasks             map[int]*WorkOrder
	statePath         string
}

type workOrderTrackedFields struct {
	Status  string
	Summary string
	Waiting string
	Error   string
}

type workOrderPersist struct {
	NextTaskID        int          `json:"next_task_id"`
	NextEventSequence int64        `json:"next_event_sequence"`
	Foreground        int          `json:"foreground"`
	Tasks             []*WorkOrder `json:"tasks"`
}

func NewWorkOrderStore(statePath string) *WorkOrderStore {
	return &WorkOrderStore{
		tasks:     make(map[int]*WorkOrder),
		statePath: statePath,
	}
}

func (s *WorkOrderStore) Create(goal, workspace string, decision RouteDecision) *WorkOrder {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	s.nextTaskID++
	task := &WorkOrder{
		ID:               s.nextTaskID,
		Goal:             goal,
		TaskType:         decision.TaskType,
		Route:            decision.Route,
		Plan:             BuildWorkOrderPlan(goal, decision),
		Workspace:        workspace,
		Priority:         s.maxPriorityLocked() + 10,
		Status:           "queued",
		CreatedAt:        now,
		LastHeartbeat:    now,
		NodeRuns:         make(map[string]orchestrator.NodeRunRecord),
		NodeCheckpoints:  make(map[string]string),
		NodeSessions:     make(map[string]string),
		NodeBackends:     make(map[string]types.BackendType),
		NodeArtifacts:    make(map[string]map[string]string),
		NodeArtifactRefs: make(map[string]map[string]types.ArtifactRef),
		Summary:          "Coordinator accepted the request and is preparing a work order.",
	}
	s.appendWorkOrderTimelineLocked(task, WorkOrderTimelineEvent{
		At:      now,
		Kind:    "created",
		Status:  task.Status,
		Summary: task.Summary,
	})
	s.tasks[task.ID] = task
	s.foreground = task.ID
	s.saveLocked()
	return cloneWorkOrder(task)
}

func (s *WorkOrderStore) Get(id int) (*WorkOrder, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	task := s.tasks[id]
	if task == nil {
		return nil, false
	}
	return cloneWorkOrder(task), true
}

func (s *WorkOrderStore) Update(id int, fn func(*WorkOrder)) (*WorkOrder, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	task := s.tasks[id]
	if task == nil {
		return nil, false
	}
	before := trackedFields(task)
	fn(task)
	s.appendTimelineForTrackedChangeLocked(task, before, time.Now())
	s.saveLocked()
	return cloneWorkOrder(task), true
}

func (s *WorkOrderStore) Focus(id int) (*WorkOrder, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	task := s.tasks[id]
	if task == nil {
		return nil, false
	}
	maxPriority := s.maxPriorityLocked()
	if task.Priority <= maxPriority {
		task.Priority = maxPriority + 10
	}
	s.foreground = id
	s.saveLocked()
	return cloneWorkOrder(task), true
}

func (s *WorkOrderStore) ClaimForRun(id int, now time.Time) (*WorkOrder, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	task := s.tasks[id]
	if task == nil || strings.ToLower(strings.TrimSpace(task.Status)) != "queued" {
		return nil, false
	}
	task.Status = "running"
	task.StartedAt = now
	task.LastHeartbeat = now
	task.Summary = "Coordinator decomposed the goal and is running the workflow in the background."
	s.appendWorkOrderTimelineLocked(task, WorkOrderTimelineEvent{
		At:      now,
		Kind:    "claimed",
		Status:  task.Status,
		Summary: task.Summary,
	})
	s.saveLocked()
	return cloneWorkOrder(task), true
}

func (s *WorkOrderStore) Snapshot() WorkOrderSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := WorkOrderSnapshot{
		NextTaskID:        s.nextTaskID,
		NextEventSequence: s.nextEventSequence,
		Foreground:        s.foreground,
		Tasks:             make([]*WorkOrder, 0, len(s.tasks)),
	}
	for id := 1; id <= s.nextTaskID; id++ {
		if task := s.tasks[id]; task != nil {
			out.Tasks = append(out.Tasks, cloneWorkOrder(task))
		}
	}
	return out
}

func (s *WorkOrderStore) NotificationsSince(afterSequence int64, limit int) []WorkOrderNotification {
	if afterSequence < 0 {
		afterSequence = 0
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	notifications := s.collectNotificationsLocked(func(event WorkOrderTimelineEvent) bool {
		return event.Sequence > afterSequence
	})
	if limit > 0 && len(notifications) > limit {
		notifications = notifications[:limit]
	}
	return notifications
}

func (s *WorkOrderStore) LatestNotifications(limit int) []WorkOrderNotification {
	s.mu.RLock()
	defer s.mu.RUnlock()
	notifications := s.collectNotificationsLocked(func(event WorkOrderTimelineEvent) bool {
		return event.Sequence > 0
	})
	if limit > 0 && len(notifications) > limit {
		notifications = notifications[len(notifications)-limit:]
	}
	return notifications
}

func (s *WorkOrderStore) Load() WorkOrderLoadReport {
	return s.LoadWithOptions(WorkOrderLoadOptions{})
}

func (s *WorkOrderStore) LoadWithOptions(opts WorkOrderLoadOptions) WorkOrderLoadReport {
	data, err := os.ReadFile(s.statePath)
	if err != nil {
		return WorkOrderLoadReport{}
	}
	var persist workOrderPersist
	if err := json.Unmarshal(data, &persist); err != nil {
		return WorkOrderLoadReport{}
	}

	now := time.Now()
	if opts.Now != nil {
		now = opts.Now()
	}

	report := WorkOrderLoadReport{}
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextTaskID = persist.NextTaskID
	s.nextEventSequence = persist.NextEventSequence
	s.foreground = persist.Foreground
	s.tasks = make(map[int]*WorkOrder)
	for _, task := range persist.Tasks {
		if task == nil {
			continue
		}
		for _, event := range task.Timeline {
			if event.Sequence > s.nextEventSequence {
				s.nextEventSequence = event.Sequence
			}
		}
	}
	for _, task := range persist.Tasks {
		if task == nil {
			continue
		}
		s.ensureTimelineSequencesLocked(task)
		if planIsEmpty(task.Plan) {
			task.Plan = BuildWorkOrderPlan(task.Goal, RouteDecision{TaskType: task.TaskType, Route: task.Route})
		}
		if task.Priority == 0 {
			task.Priority = task.ID * 10
		}
		s.tasks[task.ID] = task
		switch {
		case shouldResumeLoadedTask(task, now, opts.RunningHeartbeatTTL):
			task.Status = "queued"
			task.StartedAt = time.Time{}
			task.FinishedAt = time.Time{}
			task.LastHeartbeat = now
			task.ResumeCount++
			task.Summary = "Auto-resumed by receptionist after shell restart."
			s.appendWorkOrderTimelineLocked(task, WorkOrderTimelineEvent{
				At:      now,
				Kind:    "auto_resumed",
				Status:  task.Status,
				Summary: task.Summary,
			})
			report.ResumeIDs = append(report.ResumeIDs, task.ID)
			report.Resumed++
		case isActiveRunningTask(task, now, opts.RunningHeartbeatTTL):
			report.Active++
		case task.Status == "waiting":
			report.Waiting++
		case task.Status == "completed" || task.Status == "failed" || task.Status == "rejected":
			report.Recovered++
		}
	}
	s.saveLocked()
	return report
}

func shouldResumeLoadedTask(task *WorkOrder, now time.Time, runningHeartbeatTTL time.Duration) bool {
	if task == nil || strings.TrimSpace(task.WaitingOn) != "" {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(task.Status)) {
	case "queued":
		return true
	case "running":
		return runningHeartbeatTTL <= 0 || task.LastHeartbeat.IsZero() || now.Sub(task.LastHeartbeat) > runningHeartbeatTTL
	default:
		return false
	}
}

func isActiveRunningTask(task *WorkOrder, now time.Time, runningHeartbeatTTL time.Duration) bool {
	if task == nil || runningHeartbeatTTL <= 0 {
		return false
	}
	return strings.ToLower(strings.TrimSpace(task.Status)) == "running" &&
		strings.TrimSpace(task.WaitingOn) == "" &&
		!task.LastHeartbeat.IsZero() &&
		now.Sub(task.LastHeartbeat) <= runningHeartbeatTTL
}

func (s *WorkOrderStore) Save() {
	s.mu.RLock()
	defer s.mu.RUnlock()
	s.saveLocked()
}

func (s *WorkOrderStore) saveLocked() {
	persist := workOrderPersist{
		NextTaskID:        s.nextTaskID,
		NextEventSequence: s.nextEventSequence,
		Foreground:        s.foreground,
		Tasks:             make([]*WorkOrder, 0, len(s.tasks)),
	}
	for id := 1; id <= s.nextTaskID; id++ {
		if task := s.tasks[id]; task != nil {
			persist.Tasks = append(persist.Tasks, cloneWorkOrder(task))
		}
	}
	data, err := json.MarshalIndent(persist, "", "  ")
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(s.statePath), 0755)
	_ = os.WriteFile(s.statePath, data, 0644)
}

func (s *WorkOrderStore) maxPriorityLocked() int {
	maxPriority := 0
	for _, task := range s.tasks {
		if task != nil && task.Priority > maxPriority {
			maxPriority = task.Priority
		}
	}
	return maxPriority
}

func (s *WorkOrderStore) collectNotificationsLocked(keep func(WorkOrderTimelineEvent) bool) []WorkOrderNotification {
	notifications := make([]WorkOrderNotification, 0)
	for id := 1; id <= s.nextTaskID; id++ {
		task := s.tasks[id]
		if task == nil {
			continue
		}
		for _, event := range task.Timeline {
			if !keep(event) {
				continue
			}
			notifications = append(notifications, WorkOrderNotification{
				Sequence: event.Sequence,
				Cursor:   FormatNotificationCursor(event.Sequence),
				TaskID:   task.ID,
				Goal:     task.Goal,
				Event:    event,
			})
		}
	}
	sort.SliceStable(notifications, func(i, j int) bool {
		return notifications[i].Sequence < notifications[j].Sequence
	})
	return cloneNotifications(notifications)
}

func (s *WorkOrderStore) appendTimelineForTrackedChangeLocked(task *WorkOrder, before workOrderTrackedFields, at time.Time) {
	after := trackedFields(task)
	if before == after {
		return
	}
	kind := "updated"
	if before.Status != after.Status {
		kind = "status_changed"
	}
	s.appendWorkOrderTimelineLocked(task, WorkOrderTimelineEvent{
		At:      at,
		Kind:    kind,
		Status:  task.Status,
		Summary: task.Summary,
		Waiting: task.WaitingOn,
		Error:   task.Err,
		Detail:  timelineChangeDetail(before, after),
	})
}

func (s *WorkOrderStore) appendWorkOrderTimelineLocked(task *WorkOrder, event WorkOrderTimelineEvent) {
	if task == nil {
		return
	}
	if event.At.IsZero() {
		event.At = time.Now()
	}
	if event.Sequence <= 0 {
		s.nextEventSequence++
		event.Sequence = s.nextEventSequence
	}
	if event.Sequence > s.nextEventSequence {
		s.nextEventSequence = event.Sequence
	}
	appendWorkOrderTimeline(task, event)
}

func (s *WorkOrderStore) ensureTimelineSequencesLocked(task *WorkOrder) {
	if task == nil {
		return
	}
	for i := range task.Timeline {
		if task.Timeline[i].Sequence > 0 {
			continue
		}
		s.nextEventSequence++
		task.Timeline[i].Sequence = s.nextEventSequence
	}
}

func cloneWorkOrder(task *WorkOrder) *WorkOrder {
	if task == nil {
		return nil
	}
	copyTask := *task
	copyTask.Plan = cloneWorkOrderPlan(task.Plan)
	copyTask.Artifacts = cloneStringMap(task.Artifacts)
	copyTask.ArtifactRefs = cloneArtifactRefs(task.ArtifactRefs)
	copyTask.NodeRuns = cloneNodeRuns(task.NodeRuns)
	copyTask.NodeCheckpoints = cloneStringMap(task.NodeCheckpoints)
	copyTask.NodeSessions = cloneStringMap(task.NodeSessions)
	copyTask.NodeBackends = cloneBackendMap(task.NodeBackends)
	copyTask.NodeArtifacts = cloneNestedStringMap(task.NodeArtifacts)
	copyTask.NodeArtifactRefs = cloneNestedArtifactRefs(task.NodeArtifactRefs)
	copyTask.NodeMemoryProposals = cloneMemoryProposalMap(task.NodeMemoryProposals)
	copyTask.NodeReplacements = cloneNodeReplacements(task.NodeReplacements)
	copyTask.MemoryReviews = cloneMemoryReviews(task.MemoryReviews)
	copyTask.Timeline = cloneTimeline(task.Timeline)
	return &copyTask
}

func trackedFields(task *WorkOrder) workOrderTrackedFields {
	if task == nil {
		return workOrderTrackedFields{}
	}
	return workOrderTrackedFields{
		Status:  task.Status,
		Summary: task.Summary,
		Waiting: task.WaitingOn,
		Error:   task.Err,
	}
}

func timelineChangeDetail(before, after workOrderTrackedFields) string {
	var parts []string
	if before.Status != after.Status {
		parts = append(parts, "status: "+before.Status+" -> "+after.Status)
	}
	if before.Waiting != after.Waiting {
		parts = append(parts, "waiting changed")
	}
	if before.Error != after.Error {
		parts = append(parts, "error changed")
	}
	if before.Summary != after.Summary {
		parts = append(parts, "summary changed")
	}
	return strings.Join(parts, "; ")
}

func appendWorkOrderTimeline(task *WorkOrder, event WorkOrderTimelineEvent) {
	if task == nil {
		return
	}
	if event.At.IsZero() {
		event.At = time.Now()
	}
	task.Timeline = append(task.Timeline, event)
	const maxTimelineEvents = 200
	if len(task.Timeline) > maxTimelineEvents {
		task.Timeline = append([]WorkOrderTimelineEvent(nil), task.Timeline[len(task.Timeline)-maxTimelineEvents:]...)
	}
}

func cloneStringMap(src map[string]string) map[string]string {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func cloneBackendMap(src map[string]types.BackendType) map[string]types.BackendType {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]types.BackendType, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func cloneNestedStringMap(src map[string]map[string]string) map[string]map[string]string {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]map[string]string, len(src))
	for key, value := range src {
		dst[key] = cloneStringMap(value)
	}
	return dst
}

func cloneArtifactRefs(src map[string]types.ArtifactRef) map[string]types.ArtifactRef {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]types.ArtifactRef, len(src))
	for key, value := range src {
		dst[key] = value
	}
	return dst
}

func cloneNestedArtifactRefs(src map[string]map[string]types.ArtifactRef) map[string]map[string]types.ArtifactRef {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]map[string]types.ArtifactRef, len(src))
	for key, value := range src {
		dst[key] = cloneArtifactRefs(value)
	}
	return dst
}

func cloneNodeRuns(src map[string]orchestrator.NodeRunRecord) map[string]orchestrator.NodeRunRecord {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]orchestrator.NodeRunRecord, len(src))
	for key, value := range src {
		dst[key] = value
	}
	return dst
}

func cloneMemoryProposalMap(src map[string][]types.MemoryProposal) map[string][]types.MemoryProposal {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string][]types.MemoryProposal, len(src))
	for key, value := range src {
		dst[key] = append([]types.MemoryProposal(nil), value...)
	}
	return dst
}

func cloneMemoryReviews(src []types.MemoryReviewResult) []types.MemoryReviewResult {
	if len(src) == 0 {
		return nil
	}
	dst := make([]types.MemoryReviewResult, len(src))
	copy(dst, src)
	return dst
}

func cloneTimeline(src []WorkOrderTimelineEvent) []WorkOrderTimelineEvent {
	if len(src) == 0 {
		return nil
	}
	dst := make([]WorkOrderTimelineEvent, len(src))
	copy(dst, src)
	return dst
}

func cloneNotifications(src []WorkOrderNotification) []WorkOrderNotification {
	if len(src) == 0 {
		return nil
	}
	dst := make([]WorkOrderNotification, len(src))
	copy(dst, src)
	return dst
}
