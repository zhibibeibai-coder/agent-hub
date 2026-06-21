package receptionist

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/types"
)

func TestWorkOrderStoreLoadAutoResumesSafeQueuedAndRunningTasks(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "receptionist-state.json")
	persist := workOrderPersist{
		NextTaskID: 4,
		Foreground: 2,
		Tasks: []*WorkOrder{
			{ID: 1, Goal: "safe queued", Status: "queued"},
			{ID: 2, Goal: "safe running", Status: "running"},
			{ID: 3, Goal: "needs approval", Status: "waiting", WaitingOn: "push has external side effects"},
			{
				ID:                   4,
				Goal:                 "done",
				Status:               "completed",
				SessionID:            "sess-1",
				BaselineCheckpointID: "ckpt-0",
				NodeCheckpoints:      map[string]string{"n1": "ckpt-1"},
				NodeBackends:         map[string]types.BackendType{"n1": types.BackendSandbox},
			},
		},
	}
	data, err := json.Marshal(persist)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath, data, 0644); err != nil {
		t.Fatal(err)
	}

	store := NewWorkOrderStore(statePath)
	report := store.Load()

	if len(report.ResumeIDs) != 2 || report.ResumeIDs[0] != 1 || report.ResumeIDs[1] != 2 {
		t.Fatalf("expected tasks 1 and 2 to auto-resume, got %#v", report.ResumeIDs)
	}
	if report.Resumed != 2 || report.Waiting != 1 || report.Recovered != 1 {
		t.Fatalf("unexpected load report: %#v", report)
	}
	task1, _ := store.Get(1)
	if task1.Status != "queued" || task1.ResumeCount != 1 {
		t.Fatalf("task 1 was not marked for resumed queue: %#v", task1)
	}
	task2, _ := store.Get(2)
	if task2.Status != "queued" || task2.ResumeCount != 1 {
		t.Fatalf("task 2 was not normalized back to queued: %#v", task2)
	}
	task3, _ := store.Get(3)
	if task3.Status != "waiting" || task3.ResumeCount != 0 {
		t.Fatalf("waiting task should not auto-resume: %#v", task3)
	}
	task4, _ := store.Get(4)
	if task4.SessionID != "sess-1" || task4.NodeCheckpoints["n1"] != "ckpt-1" {
		t.Fatalf("session lineage fields were not restored: %#v", task4)
	}
}

func TestWorkOrderStoreCreateUpdateAndSnapshot(t *testing.T) {
	store := NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json"))
	task := store.Create("ship a report", "E:\\repo", RouteDecision{TaskType: "deep-research", Route: "dag:three-way-research"})
	if task.ID != 1 || task.Status != "queued" {
		t.Fatalf("unexpected created task: %#v", task)
	}
	if len(task.Timeline) != 1 || task.Timeline[0].Kind != "created" {
		t.Fatalf("created task should record timeline event: %#v", task.Timeline)
	}
	updated, ok := store.Update(task.ID, func(task *WorkOrder) {
		task.Status = "waiting"
		task.WaitingOn = "approval"
	})
	if !ok || updated.Status != "waiting" || updated.WaitingOn != "approval" {
		t.Fatalf("unexpected updated task: ok=%v task=%#v", ok, updated)
	}
	if len(updated.Timeline) != 2 || updated.Timeline[1].Kind != "status_changed" {
		t.Fatalf("status update should append timeline event: %#v", updated.Timeline)
	}

	snapshot := store.Snapshot()
	if snapshot.Foreground != task.ID || len(snapshot.Tasks) != 1 {
		t.Fatalf("unexpected snapshot: %#v", snapshot)
	}
	snapshot.Tasks[0].Status = "mutated outside store"
	snapshot.Tasks[0].Timeline[0].Kind = "mutated"
	stored, _ := store.Get(task.ID)
	if stored.Status != "waiting" || stored.Timeline[0].Kind != "created" {
		t.Fatalf("snapshot mutation leaked into store: %#v", stored)
	}
}

func TestWorkOrderStoreClaimForRunIsSingleOwner(t *testing.T) {
	now := time.Date(2026, 6, 6, 12, 0, 0, 0, time.UTC)
	store := NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json"))
	task := store.Create("run once", "E:\\repo", RouteDecision{TaskType: "general", Route: "hub:auto"})

	claimed, ok := store.ClaimForRun(task.ID, now)
	if !ok {
		t.Fatal("expected queued task to be claimed")
	}
	if claimed.Status != "running" || !claimed.StartedAt.Equal(now) || !claimed.LastHeartbeat.Equal(now) {
		t.Fatalf("unexpected claimed task state: %#v", claimed)
	}
	if len(claimed.Timeline) != 2 || claimed.Timeline[1].Kind != "claimed" {
		t.Fatalf("claim should append timeline event: %#v", claimed.Timeline)
	}

	claimedAgain, ok := store.ClaimForRun(task.ID, now.Add(time.Second))
	if ok || claimedAgain != nil {
		t.Fatalf("running task should not be claimable twice: ok=%v task=%#v", ok, claimedAgain)
	}
}

func TestWorkOrderStoreTimelinePersistsAndSkipsHeartbeatOnlyUpdates(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "state.json")
	store := NewWorkOrderStore(statePath)
	task := store.Create("track me", "E:\\repo", RouteDecision{TaskType: "general", Route: "hub:auto"})
	claimed, ok := store.ClaimForRun(task.ID, time.Now())
	if !ok {
		t.Fatal("expected task to be claimed")
	}
	beforeHeartbeatEvents := len(claimed.Timeline)
	store.Update(task.ID, func(task *WorkOrder) {
		task.LastHeartbeat = time.Now().Add(time.Minute)
	})
	heartbeatOnly, _ := store.Get(task.ID)
	if len(heartbeatOnly.Timeline) != beforeHeartbeatEvents {
		t.Fatalf("heartbeat-only update should not append timeline event: %#v", heartbeatOnly.Timeline)
	}
	store.Update(task.ID, func(task *WorkOrder) {
		task.Status = "failed"
		task.Err = "boom"
		task.Summary = "failed"
	})

	reloaded := NewWorkOrderStore(statePath)
	report := reloaded.Load()
	if report.Recovered != 1 {
		t.Fatalf("expected failed task to recover from state, got %#v", report)
	}
	persisted, _ := reloaded.Get(task.ID)
	if len(persisted.Timeline) != 3 ||
		persisted.Timeline[0].Kind != "created" ||
		persisted.Timeline[1].Kind != "claimed" ||
		persisted.Timeline[2].Kind != "status_changed" {
		t.Fatalf("unexpected persisted timeline: %#v", persisted.Timeline)
	}
	if persisted.Timeline[0].Sequence == 0 || persisted.Timeline[2].Sequence <= persisted.Timeline[1].Sequence {
		t.Fatalf("timeline events should have increasing notification sequences: %#v", persisted.Timeline)
	}
}

func TestWorkOrderStoreNotificationsSinceCursor(t *testing.T) {
	store := NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json"))
	task := store.Create("notify me", "E:\\repo", RouteDecision{TaskType: "general", Route: "hub:auto"})
	store.Update(task.ID, func(task *WorkOrder) {
		task.Status = "running"
		task.Summary = "working"
	})
	store.Update(task.ID, func(task *WorkOrder) {
		task.Status = "completed"
		task.Summary = "done"
	})

	all := store.NotificationsSince(0, 0)
	if len(all) != 3 {
		t.Fatalf("expected 3 notification events, got %#v", all)
	}
	if all[0].TaskID != task.ID || all[0].Event.Kind != "created" || all[0].Cursor == "" {
		t.Fatalf("unexpected first notification: %#v", all[0])
	}
	afterFirst := store.NotificationsSince(all[0].Sequence, 10)
	if len(afterFirst) != 2 || afterFirst[0].Sequence <= all[0].Sequence {
		t.Fatalf("cursor should return only newer events: %#v", afterFirst)
	}
	latest := store.LatestNotifications(1)
	if len(latest) != 1 || latest[0].Event.Status != "completed" {
		t.Fatalf("latest notification should be the completed event: %#v", latest)
	}
}

func TestWorkOrderStoreLoadAssignsSequencesToLegacyTimelineEvents(t *testing.T) {
	statePath := writeWorkOrderState(t, []*WorkOrder{{
		ID:       1,
		Goal:     "legacy",
		Status:   "completed",
		Timeline: []WorkOrderTimelineEvent{{At: time.Now(), Kind: "created"}},
	}})

	store := NewWorkOrderStore(statePath)
	report := store.Load()
	if report.Recovered != 1 {
		t.Fatalf("expected completed task to recover, got %#v", report)
	}
	notifications := store.NotificationsSince(0, 0)
	if len(notifications) != 1 || notifications[0].Sequence == 0 {
		t.Fatalf("legacy event should receive a notification sequence: %#v", notifications)
	}
}

func TestWorkOrderStoreFocusRaisesForegroundPriority(t *testing.T) {
	store := NewWorkOrderStore(filepath.Join(t.TempDir(), "state.json"))
	task1 := store.Create("first task", "E:\\repo", RouteDecision{TaskType: "general", Route: "hub:auto"})
	task2 := store.Create("second task", "E:\\repo", RouteDecision{TaskType: "general", Route: "hub:auto"})
	if task2.Priority <= task1.Priority {
		t.Fatalf("newer task should start with higher foreground priority: task1=%#v task2=%#v", task1, task2)
	}

	focused, ok := store.Focus(task1.ID)
	if !ok {
		t.Fatal("expected task 1 to be focusable")
	}
	if focused.Priority <= task2.Priority {
		t.Fatalf("focused task should outrank previous foreground: focused=%#v task2=%#v", focused, task2)
	}
	snapshot := store.Snapshot()
	if snapshot.Foreground != task1.ID {
		t.Fatalf("focused task should become foreground, got snapshot %#v", snapshot)
	}
}

func TestWorkOrderStoreLoadLeavesFreshRunningTasksActive(t *testing.T) {
	now := time.Date(2026, 6, 6, 12, 0, 0, 0, time.UTC)
	statePath := writeWorkOrderState(t, []*WorkOrder{{
		ID:            1,
		Goal:          "still running",
		Status:        "running",
		LastHeartbeat: now.Add(-30 * time.Second),
		StartedAt:     now.Add(-2 * time.Minute),
	}})

	store := NewWorkOrderStore(statePath)
	report := store.LoadWithOptions(WorkOrderLoadOptions{
		RunningHeartbeatTTL: time.Minute,
		Now:                 func() time.Time { return now },
	})

	if report.Active != 1 || report.Resumed != 0 || len(report.ResumeIDs) != 0 {
		t.Fatalf("fresh running task should stay active, got %#v", report)
	}
	task, _ := store.Get(1)
	if task.Status != "running" || task.ResumeCount != 0 {
		t.Fatalf("fresh running task was modified unexpectedly: %#v", task)
	}
}

func TestWorkOrderStoreLoadResumesStaleRunningTasks(t *testing.T) {
	now := time.Date(2026, 6, 6, 12, 0, 0, 0, time.UTC)
	statePath := writeWorkOrderState(t, []*WorkOrder{{
		ID:            1,
		Goal:          "stale running",
		Status:        "running",
		LastHeartbeat: now.Add(-3 * time.Minute),
		StartedAt:     now.Add(-10 * time.Minute),
	}})

	store := NewWorkOrderStore(statePath)
	report := store.LoadWithOptions(WorkOrderLoadOptions{
		RunningHeartbeatTTL: time.Minute,
		Now:                 func() time.Time { return now },
	})

	if report.Resumed != 1 || len(report.ResumeIDs) != 1 || report.ResumeIDs[0] != 1 {
		t.Fatalf("stale running task should resume, got %#v", report)
	}
	task, _ := store.Get(1)
	if task.Status != "queued" || task.ResumeCount != 1 || !task.StartedAt.IsZero() {
		t.Fatalf("stale running task was not reset for queue: %#v", task)
	}
	if !task.LastHeartbeat.Equal(now) {
		t.Fatalf("expected heartbeat to be refreshed to load time, got %s", task.LastHeartbeat)
	}
}

func writeWorkOrderState(t *testing.T, tasks []*WorkOrder) string {
	t.Helper()
	statePath := filepath.Join(t.TempDir(), "receptionist-state.json")
	data, err := json.Marshal(workOrderPersist{
		NextTaskID: len(tasks),
		Foreground: len(tasks),
		Tasks:      tasks,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(statePath, data, 0644); err != nil {
		t.Fatal(err)
	}
	return statePath
}
