package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/config"
	"github.com/zhibibeibai-coder/agent-hub/internal/llm"
	"github.com/zhibibeibai-coder/agent-hub/internal/orchestrator"
	receptionistpolicy "github.com/zhibibeibai-coder/agent-hub/internal/receptionist"
	"github.com/zhibibeibai-coder/agent-hub/internal/types"
	"github.com/zhibibeibai-coder/agent-hub/internal/worker"
)

const receptionistRunningHeartbeatTTL = 2 * time.Minute

type receptionistShell struct {
	hub       *orchestrator.Hub
	pool      *worker.Pool
	llmClient *llm.Client

	mu      sync.RWMutex
	pending *clarificationDraft
	store   *receptionistpolicy.WorkOrderStore
	runner  *receptionistpolicy.WorkOrderRunner
}

type workOrder = receptionistpolicy.WorkOrder

type receptionistDaemonOptions struct {
	OutboxPath        string
	OutboxCursorPath  string
	WebhookURL        string
	WebhookCursorPath string
	NotificationPoll  time.Duration
	StatusPath        string
	StatusPoll        time.Duration
}

type clarificationDraft struct {
	Original string
	Question string
	Round    int
}

func runReceptionistShell(hub *orchestrator.Hub, pool *worker.Pool, llmClient *llm.Client) {
	store := receptionistpolicy.NewWorkOrderStore(currentReceptionistStatePath())
	shell := &receptionistShell{
		hub:       hub,
		pool:      pool,
		llmClient: llmClient,
		store:     store,
	}
	shell.runner = receptionistpolicy.NewWorkOrderRunner(store, hub, llmClient, receptionistpolicy.WithWorkOrderEvents(shell.printWorkOrderEvent))
	for _, taskID := range shell.load() {
		shell.runner.Start(taskID)
	}
	shell.loop()
}

func runReceptionistDaemon(ctx context.Context, hub *orchestrator.Hub, pool *worker.Pool, llmClient *llm.Client, opts receptionistDaemonOptions) {
	store := receptionistpolicy.NewWorkOrderStore(currentReceptionistStatePath())
	runner := receptionistpolicy.NewWorkOrderRunner(store, hub, llmClient, receptionistpolicy.WithWorkOrderEvents(printDaemonWorkOrderEvent))
	daemon := receptionistpolicy.NewWorkOrderDaemon(
		store,
		runner,
		receptionistpolicy.WithWorkOrderDaemonHeartbeatTTL(receptionistRunningHeartbeatTTL),
		receptionistpolicy.WithWorkOrderDaemonMaxInFlight(daemonMaxInFlightForPool(pool)),
		receptionistpolicy.WithWorkOrderDaemonEvents(func(event receptionistpolicy.WorkOrderDaemonEvent) {
			if event.Kind == "dispatched" {
				fmt.Printf("[daemon] dispatched work order #%d\n", event.TaskID)
			}
		}),
	)

	startNotificationOutbox(ctx, store, opts)
	startNotificationWebhook(ctx, store, opts)
	startWorkOrderStatusFileWithHub(ctx, hub, store, pool, opts)

	fmt.Println("Work order daemon running. Queued safe work orders will continue without the receptionist shell.")
	supervisor := receptionistpolicy.NewWorkOrderSupervisor(
		daemon,
		receptionistpolicy.WithWorkOrderSupervisorEvents(func(event receptionistpolicy.WorkOrderSupervisorEvent) {
			switch event.Kind {
			case "restarting":
				fmt.Fprintf(os.Stderr, "[daemon] supervisor restarting after error: %s\n", event.Error)
			case "stopped":
				fmt.Fprintf(os.Stderr, "[daemon] supervisor stopped after %d restart(s): %s\n", event.RestartCount, event.Error)
			}
		}),
	)
	if err := supervisor.Run(ctx); err != nil && err != context.Canceled {
		fmt.Fprintf(os.Stderr, "Work order daemon supervisor stopped: %v\n", err)
	}
}

func startNotificationOutbox(ctx context.Context, store *receptionistpolicy.WorkOrderStore, opts receptionistDaemonOptions) {
	if strings.TrimSpace(opts.OutboxPath) == "" {
		return
	}
	cursorPath := strings.TrimSpace(opts.OutboxCursorPath)
	if cursorPath == "" {
		cursorPath = opts.OutboxPath + ".cursor"
	}
	poll := opts.NotificationPoll
	if poll <= 0 {
		poll = 5 * time.Second
	}
	dispatcher := receptionistpolicy.NewWorkOrderNotificationDispatcher(
		store,
		cursorPath,
		receptionistpolicy.NewJSONLNotificationTransport(opts.OutboxPath),
	)
	go func() {
		flushNotificationDispatcher("notification outbox", dispatcher)
		ticker := time.NewTicker(poll)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				flushNotificationDispatcher("notification outbox", dispatcher)
				return
			case <-ticker.C:
				flushNotificationDispatcher("notification outbox", dispatcher)
			}
		}
	}()
}

func startNotificationWebhook(ctx context.Context, store *receptionistpolicy.WorkOrderStore, opts receptionistDaemonOptions) {
	if strings.TrimSpace(opts.WebhookURL) == "" {
		return
	}
	cursorPath := strings.TrimSpace(opts.WebhookCursorPath)
	if cursorPath == "" {
		cursorPath = filepath.Join(filepath.Dir(currentReceptionistStatePath()), "work-order-webhook.cursor")
	}
	poll := opts.NotificationPoll
	if poll <= 0 {
		poll = 5 * time.Second
	}
	dispatcher := receptionistpolicy.NewWorkOrderNotificationDispatcher(
		store,
		cursorPath,
		receptionistpolicy.NewWebhookNotificationTransport(opts.WebhookURL, nil),
	)
	go func() {
		flushNotificationDispatcher("notification webhook", dispatcher)
		ticker := time.NewTicker(poll)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				flushNotificationDispatcher("notification webhook", dispatcher)
				return
			case <-ticker.C:
				flushNotificationDispatcher("notification webhook", dispatcher)
			}
		}
	}()
}

func currentReceptionistStatePath() string {
	return config.ReceptionistStatePathFromEnv()
}

func flushNotificationDispatcher(label string, dispatcher *receptionistpolicy.WorkOrderNotificationDispatcher) {
	written, err := dispatcher.Flush(context.Background())
	if err != nil {
		fmt.Fprintf(os.Stderr, "[daemon] %s error: %v\n", label, err)
		return
	}
	if written > 0 {
		fmt.Printf("[daemon] %s delivered %d event(s)\n", label, written)
	}
}

func startWorkOrderStatusFile(ctx context.Context, store *receptionistpolicy.WorkOrderStore, pool *worker.Pool, opts receptionistDaemonOptions) {
	startWorkOrderStatusFileWithHub(ctx, nil, store, pool, opts)
}

func startWorkOrderStatusFileWithHub(ctx context.Context, hub *orchestrator.Hub, store *receptionistpolicy.WorkOrderStore, pool *worker.Pool, opts receptionistDaemonOptions) {
	if strings.TrimSpace(opts.StatusPath) == "" {
		return
	}
	poll := opts.StatusPoll
	if poll <= 0 {
		poll = 5 * time.Second
	}
	workerProcesses := newWorkOrderWorkerProcessStatusReader()
	writeWorkOrderStatusFileWithHubAndWorkerProcesses(hub, store, pool, workerProcesses, opts.StatusPath)
	go func() {
		ticker := time.NewTicker(poll)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				writeWorkOrderStatusFileWithHubAndWorkerProcesses(hub, store, pool, workerProcesses, opts.StatusPath)
				return
			case <-ticker.C:
				writeWorkOrderStatusFileWithHubAndWorkerProcesses(hub, store, pool, workerProcesses, opts.StatusPath)
			}
		}
	}()
}

func writeWorkOrderStatusFile(store *receptionistpolicy.WorkOrderStore, pool *worker.Pool, path string) {
	writeWorkOrderStatusFileWithHub(nil, store, pool, path)
}

func writeWorkOrderStatusFileWithHub(hub *orchestrator.Hub, store *receptionistpolicy.WorkOrderStore, pool *worker.Pool, path string) {
	writeWorkOrderStatusFileWithHubAndWorkerProcesses(hub, store, pool, newWorkOrderWorkerProcessStatusReader(), path)
}

func writeWorkOrderStatusFileWithHubAndWorkerProcesses(hub *orchestrator.Hub, store *receptionistpolicy.WorkOrderStore, pool *worker.Pool, workerProcesses *workOrderWorkerProcessStatusReader, path string) {
	writeWorkOrderStatusFileWithHubAndWorkerProcessesAt(hub, store, pool, workerProcesses, path, time.Now())
}

func writeWorkOrderStatusFileWithHubAndWorkerProcessesAt(hub *orchestrator.Hub, store *receptionistpolicy.WorkOrderStore, pool *worker.Pool, workerProcesses *workOrderWorkerProcessStatusReader, path string, now time.Time) {
	snapshot := store.Snapshot()
	observations := workOrderRuntimeObservations(hub, snapshot, pool, now)
	if workerProcesses != nil {
		observations.WorkerProcesses = workerProcesses.Snapshot(now)
	}
	if err := receptionistpolicy.WriteWorkOrderStatusFileWithRuntimeObservationSet(path, snapshot, now, observations); err != nil {
		fmt.Fprintf(os.Stderr, "[daemon] status file error: %v\n", err)
	}
}

func workerFleetStatus(pool *worker.Pool) *receptionistpolicy.WorkOrderWorkerFleet {
	if pool == nil {
		return nil
	}
	snapshot := pool.FleetSnapshot()
	fleet := &receptionistpolicy.WorkOrderWorkerFleet{
		PoolSize:          snapshot.PoolSize,
		Active:            snapshot.Active,
		QueueDepth:        snapshot.QueueDepth,
		TotalDispatched:   snapshot.TotalDispatched,
		TotalCompleted:    snapshot.TotalCompleted,
		TotalFailed:       snapshot.TotalFailed,
		PeakQueueDepth:    snapshot.PeakQueueDepth,
		DaemonMaxInFlight: daemonMaxInFlightForPool(pool),
		Workers:           make([]receptionistpolicy.WorkOrderWorkerStatus, 0, len(snapshot.Workers)),
	}
	for _, workerSnapshot := range snapshot.Workers {
		status := receptionistpolicy.WorkOrderWorkerStatus{
			Name:              workerSnapshot.Name,
			BackendCapable:    workerSnapshot.BackendCapable,
			BackendBlind:      workerSnapshot.BackendBlind,
			InFlight:          workerSnapshot.InFlight,
			SupportsSandbox:   workerSnapshot.SupportsSandbox,
			SupportsGoroutine: workerSnapshot.SupportsGoroutine,
		}
		for _, backend := range workerSnapshot.Backends {
			status.Backends = append(status.Backends, string(backend))
		}
		fleet.Workers = append(fleet.Workers, status)
	}
	return fleet
}

func (s *receptionistShell) loop() {
	reader := bufio.NewScanner(os.Stdin)
	fmt.Print(s.renderDeskView())
	fmt.Print("> ")
	for reader.Scan() {
		line := strings.TrimSpace(reader.Text())
		if line == "" {
			fmt.Print("> ")
			continue
		}
		if s.tryResolveClarification(line) {
			fmt.Print("> ")
			continue
		}
		if s.handleBuiltIn(line) {
			fmt.Print("> ")
			continue
		}
		if question, ok := receptionistpolicy.NeedsClarification(line); ok {
			s.setPending(line, question, 0)
			fmt.Println(question)
			fmt.Print("> ")
			continue
		}
		if question, ok := receptionistpolicy.NeedsControlledPaperClarification(line); ok {
			s.setPending(line, question, 0)
			fmt.Println(question)
			fmt.Print("> ")
			continue
		}
		if reason, ok := receptionistpolicy.NeedsApproval(line); ok {
			task := s.prepareWorkOrderPlan(line, reason)
			fmt.Printf("Work order #%d requires approval: %s\n", task.ID, reason)
			fmt.Print(receptionistpolicy.RenderWorkOrderPlan(task.Plan))
			fmt.Printf("Use /approve %d to dispatch, or /reject %d to cancel.\n", task.ID, task.ID)
			fmt.Print("> ")
			continue
		}
		if question := s.grillMe(line); question != "" {
			s.setPending(line, question, 0)
			fmt.Println(question)
			fmt.Print("> ")
			continue
		}

		s.createWorkOrder(line)
		fmt.Print("> ")
	}
	if err := reader.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Receptionist shell error: %v\n", err)
	}
}

func (s *receptionistShell) setPending(original, question string, round int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pending = &clarificationDraft{Original: original, Question: question, Round: round}
}

func (s *receptionistShell) tryResolveClarification(line string) bool {
	s.mu.Lock()
	draft := s.pending
	if draft == nil {
		s.mu.Unlock()
		return false
	}
	s.pending = nil
	s.mu.Unlock()

	combined := strings.TrimSpace(draft.Original + "\n\nClarification (round " + strconv.Itoa(draft.Round+1) + "):\n" + line)
	if draft.Round >= 3 {
		s.createWorkOrder(combined)
		return true
	}
	if question, ok := receptionistpolicy.NeedsControlledPaperClarification(combined); ok {
		s.setPending(combined, question, draft.Round+1)
		fmt.Println(question)
		return true
	}
	if question := s.grillMe(combined); question != "" {
		s.setPending(combined, question, draft.Round+1)
		fmt.Println(question)
		return true
	}
	s.createWorkOrder(combined)
	return true
}

func (s *receptionistShell) renderDeskView() string {
	snapshot := s.store.Snapshot()
	var running, waiting int
	for _, task := range snapshot.Tasks {
		switch task.Status {
		case "running", "queued":
			running++
		case "waiting":
			waiting++
		}
	}

	cwd, _ := os.Getwd()
	return fmt.Sprintf(
		"Agent Hub Receptionist\nWorkspace: %s\nRunning: %d work orders\nWaiting for approval: %d\n\nWhat do you want the swarm to work on?\n",
		filepath.Clean(cwd), running, waiting,
	)
}

func (s *receptionistShell) renderTaskHall() string {
	snapshot := s.store.Snapshot()

	if len(snapshot.Tasks) == 0 {
		return "Task hall is empty.\n"
	}

	var b strings.Builder
	b.WriteString("=== Task Hall ===\n")
	for _, task := range snapshot.Tasks {
		fg := ""
		if snapshot.Foreground == task.ID {
			fg = " [foreground]"
		}
		b.WriteString(fmt.Sprintf("#%d%s %s\n", task.ID, fg, truncateStr(task.Goal, 72)))
		b.WriteString(fmt.Sprintf("  status: %s | type: %s | route: %s | priority: %d | created: %s | resumes: %d\n", task.Status, task.TaskType, task.Route, task.Priority, task.CreatedAt.Format("15:04:05"), task.ResumeCount))
		if task.RunID != "" {
			b.WriteString(fmt.Sprintf("  run_id: %s\n", task.RunID))
		}
		if task.SessionID != "" || len(task.NodeSessions) > 0 || len(task.NodeCheckpoints) > 0 {
			session := task.SessionID
			if session == "" {
				session = "node-scoped"
			}
			b.WriteString(fmt.Sprintf("  session: %s | baseline: %s | checkpoints: %d | node_sessions: %d\n", session, task.BaselineCheckpointID, len(task.NodeCheckpoints), len(task.NodeSessions)))
		}
		if task.Summary != "" {
			b.WriteString(fmt.Sprintf("  summary: %s\n", task.Summary))
		}
	}
	return b.String()
}

func (s *receptionistShell) renderMailbox() string {
	return receptionistpolicy.RenderWorkOrderMailbox(s.store.Snapshot())
}

func (s *receptionistShell) renderNotifications(afterSequence int64) string {
	if afterSequence >= 0 {
		return receptionistpolicy.RenderWorkOrderNotifications(s.store.NotificationsSince(afterSequence, 20))
	}
	return receptionistpolicy.RenderWorkOrderNotifications(s.store.LatestNotifications(20))
}

func (s *receptionistShell) renderTaskDetail(id int) string {
	task, ok := s.store.Focus(id)
	if !ok {
		return fmt.Sprintf("Task #%d not found.\n", id)
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf("=== Work Order #%d ===\n", task.ID))
	b.WriteString(fmt.Sprintf("goal: %s\n", task.Goal))
	b.WriteString(fmt.Sprintf("workspace: %s\n", filepath.Clean(task.Workspace)))
	b.WriteString(fmt.Sprintf("task_type: %s\n", task.TaskType))
	b.WriteString(fmt.Sprintf("route: %s\n", task.Route))
	b.WriteString(fmt.Sprintf("priority: %d\n", task.Priority))
	b.WriteString(fmt.Sprintf("status: %s\n", task.Status))
	if task.RunID != "" {
		b.WriteString(fmt.Sprintf("run_id: %s\n", task.RunID))
	}
	b.WriteString(fmt.Sprintf("created: %s\n", task.CreatedAt.Format(time.RFC3339)))
	if !task.StartedAt.IsZero() {
		b.WriteString(fmt.Sprintf("started: %s\n", task.StartedAt.Format(time.RFC3339)))
	}
	if !task.FinishedAt.IsZero() {
		b.WriteString(fmt.Sprintf("finished: %s\n", task.FinishedAt.Format(time.RFC3339)))
	}
	if !task.LastHeartbeat.IsZero() {
		b.WriteString(fmt.Sprintf("last_heartbeat: %s\n", task.LastHeartbeat.Format(time.RFC3339)))
	}
	if task.SessionID != "" {
		b.WriteString(fmt.Sprintf("session_id: %s\n", task.SessionID))
	}
	if task.BaselineCheckpointID != "" {
		b.WriteString(fmt.Sprintf("baseline_checkpoint: %s\n", task.BaselineCheckpointID))
	}
	if len(task.NodeCheckpoints) > 0 {
		b.WriteString("node_lineage:\n")
		for nodeID, ckptID := range task.NodeCheckpoints {
			parts := []string{"checkpoint=" + ckptID}
			if sessionID := task.NodeSessions[nodeID]; sessionID != "" {
				parts = append(parts, "session="+sessionID)
			}
			if backend := task.NodeBackends[nodeID]; backend != "" {
				parts = append(parts, "backend="+string(backend))
			}
			b.WriteString(fmt.Sprintf("  %s: %s\n", nodeID, strings.Join(parts, " | ")))
		}
	}
	if len(task.NodeRuns) > 0 {
		b.WriteString("node_runs:\n")
		for nodeID, run := range task.NodeRuns {
			parts := []string{"status=" + run.Status}
			if run.WorkerName != "" {
				parts = append(parts, "worker="+run.WorkerName)
			}
			if run.AgentRole != "" {
				parts = append(parts, "role="+run.AgentRole)
			}
			if run.Backend != "" {
				parts = append(parts, "backend="+string(run.Backend))
			}
			if run.RequireSandbox {
				parts = append(parts, "sandbox_required=true")
			}
			if run.InputCheckpointID != "" {
				parts = append(parts, "input="+run.InputCheckpointID)
			}
			if run.OutputCheckpointID != "" {
				parts = append(parts, "output="+run.OutputCheckpointID)
			}
			if run.Recovered {
				parts = append(parts, "recovered="+run.RecoverySource+"/"+run.RecoveryCheckpointID)
			}
			if run.Degraded {
				parts = append(parts, "degraded=true")
			}
			if run.Duration > 0 {
				parts = append(parts, "duration="+run.Duration.String())
			}
			b.WriteString(fmt.Sprintf("  %s: %s\n", nodeID, strings.Join(parts, " | ")))
		}
	}
	if len(task.NodeArtifacts) > 0 {
		b.WriteString("node_artifacts:\n")
		for nodeID, artifacts := range task.NodeArtifacts {
			b.WriteString(fmt.Sprintf("  %s: %d artifact(s)\n", nodeID, len(artifacts)))
		}
	}
	if len(task.NodeMemoryProposals) > 0 {
		b.WriteString("memory_proposals:\n")
		for nodeID, proposals := range task.NodeMemoryProposals {
			b.WriteString(fmt.Sprintf("  %s: %d proposal(s)\n", nodeID, len(proposals)))
		}
	}
	b.WriteString(receptionistpolicy.RenderNodeReplacements(task))
	if len(task.MemoryReviews) > 0 {
		approved := 0
		for _, review := range task.MemoryReviews {
			if review.Approved {
				approved++
			}
		}
		b.WriteString(fmt.Sprintf("memory_reviews: %d total | %d approved | %d rejected\n", len(task.MemoryReviews), approved, len(task.MemoryReviews)-approved))
	}
	if task.Summary != "" {
		b.WriteString(fmt.Sprintf("summary: %s\n", task.Summary))
	}
	if task.WaitingOn != "" {
		b.WriteString(fmt.Sprintf("waiting_on: %s\n", task.WaitingOn))
	}
	if task.WaitingOn == "whole plan approval" || len(task.Plan.Nodes) > 0 {
		b.WriteString(receptionistpolicy.RenderWorkOrderPlan(task.Plan))
	}
	if task.Err != "" {
		b.WriteString(fmt.Sprintf("error: %s\n", task.Err))
	}
	if timeline := receptionistpolicy.RenderWorkOrderTimeline(task, 5); timeline != "" {
		b.WriteString(timeline)
	}
	if task.Result != nil && task.Result.FinalOutput != "" {
		b.WriteString(fmt.Sprintf("final_output_preview: %s\n", truncateStr(strings.ReplaceAll(task.Result.FinalOutput, "\n", " "), 200)))
	}
	if len(task.Artifacts) > 0 {
		b.WriteString("artifacts:\n")
		for name, path := range task.Artifacts {
			b.WriteString(fmt.Sprintf("  %s: %s\n", name, filepath.Clean(path)))
		}
	}
	return b.String()
}

func (s *receptionistShell) renderTaskAnswer(id int, kind receptionistpolicy.DeskActionKind) string {
	task, ok := s.store.Focus(id)
	if !ok {
		return fmt.Sprintf("Task #%d not found.\n", id)
	}
	return receptionistpolicy.RenderWorkOrderAnswerWithLaunchStatuses(task, kind, workerLaunchStatusesFromEnv())
}

func (s *receptionistShell) load() []int {
	report := s.store.LoadWithOptions(receptionistpolicy.WorkOrderLoadOptions{
		RunningHeartbeatTTL: receptionistRunningHeartbeatTTL,
	})
	if report.Resumed > 0 {
		fmt.Printf("%d safe task(s) auto-resumed from last receptionist session.\n", report.Resumed)
	}
	if report.Active > 0 {
		fmt.Printf("%d running task(s) still have a fresh heartbeat; leaving them active.\n", report.Active)
	}
	if report.Waiting > 0 {
		fmt.Printf("%d task(s) are still waiting for approval.\n", report.Waiting)
	}
	if report.Recovered > 0 {
		fmt.Printf("%d finished task(s) recovered from last receptionist session.\n", report.Recovered)
	}
	return report.ResumeIDs
}

func (s *receptionistShell) printWorkOrderEvent(event receptionistpolicy.WorkOrderEvent) {
	if event.Status == "failed" {
		fmt.Printf("\n[Work order #%d failed] %v\n", event.TaskID, event.Err)
		fmt.Print("> ")
		return
	}
	if event.Status == "completed" {
		fmt.Printf("\n[Work order #%d completed] %s\n", event.TaskID, event.Summary)
		fmt.Print("> ")
	}
}

func printDaemonWorkOrderEvent(event receptionistpolicy.WorkOrderEvent) {
	if event.Status == "failed" {
		fmt.Printf("[daemon] work order #%d failed: %v\n", event.TaskID, event.Err)
		return
	}
	if event.Status == "completed" {
		fmt.Printf("[daemon] work order #%d completed: %s\n", event.TaskID, event.Summary)
	}
}

func (s *receptionistShell) dispatchWorkOrder(taskID int) {
	if s.runner != nil {
		s.runner.Start(taskID)
	}
}

func (s *receptionistShell) grillMe(goal string) string {
	if s.llmClient == nil {
		if isHighCostGoal(goal) {
			return "This is a long-running or high-cost task, but the clarification model is unavailable. Please specify the deliverable, experiment target, and success criteria before I dispatch the swarm."
		}
		return ""
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	prompt := fmt.Sprintf(`You are a receptionist at an AI agent swarm. A user just said:

"%s"

Analyze this request. Is it specific enough to dispatch to a swarm of workers?

Reply with EXACTLY one of:
- CLEAR - if the goal is specific, actionable, and has a deliverable outcome
- QUESTION: <your clarification question> - if the goal is vague, ambiguous, or missing critical details

Reply with ONLY CLEAR or QUESTION: <text>. Nothing else.`, goal)

	resp, err := s.llmClient.Chat(ctx, llm.RoutePrimary, types.LLMRequest{
		Messages:    []types.Message{{Role: "user", Content: prompt}},
		MaxTokens:   200,
		Temperature: 0.1,
	})
	if err != nil {
		if isHighCostGoal(goal) {
			return "This is a long-running or high-cost task, but the clarification model is unavailable. Please specify the deliverable, experiment target, and success criteria before I dispatch the swarm."
		}
		return ""
	}

	answer := strings.TrimSpace(resp.Content)
	if strings.HasPrefix(strings.ToUpper(answer), "CLEAR") {
		return ""
	}
	if strings.HasPrefix(answer, "QUESTION:") {
		return strings.TrimSpace(strings.TrimPrefix(answer, "QUESTION:"))
	}
	if isHighCostGoal(goal) {
		return "I could not reliably determine whether this long-running task is clear enough. Please add the deliverable, target, and success criteria."
	}
	return ""
}

func isHighCostGoal(goal string) bool {
	lower := strings.ToLower(goal)
	for _, marker := range []string{"paper", "璁烘枃", "experiment", "瀹為獙", "research", "璋冪爺", "pipeline", "report", "鎶ュ憡", "ppt"} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}
