package audit

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Finding struct {
	Layer  string `json:"layer"`
	Status string `json:"status"`
	Risk   string `json:"risk"`
	Detail string `json:"detail"`
}

type Report struct {
	OverallRisk string    `json:"overall_risk"`
	Findings    []Finding `json:"findings"`
}

func RunRepository(root string) Report {
	findings := []Finding{
		checkReceptionist(root),
		checkNotificationTransport(root),
		checkWorkOrderStatusSurface(root),
		checkDAGSession(root),
		checkSessionCheckpoint(root),
		checkWorkerSandbox(root),
		checkWorkerBackendCapability(root),
		checkWorkerFleetObservability(root),
		checkWorkerRosterUpdateSeam(root),
		checkWorkerRosterController(root),
		checkWorkerLifecycleController(root),
		checkWorkerRegistrationController(root),
		checkTestHarnessGate(root),
		checkMCPBoundary(root),
		checkCapabilityMaterialization(root),
		checkMemoryGovernance(root),
		checkArtifactStoreBoundary(root),
		checkNodeRunLedger(root),
	}
	risk := "Low"
	for _, f := range findings {
		if f.Risk == "High" {
			risk = "High"
			break
		}
		if f.Risk == "Medium" {
			risk = "Medium"
		}
	}
	return Report{OverallRisk: risk, Findings: findings}
}

func RenderMarkdown(report Report) string {
	var compliant, risks []Finding
	for _, f := range report.Findings {
		if f.Status == "pass" {
			compliant = append(compliant, f)
		} else {
			risks = append(risks, f)
		}
	}
	sort.Slice(compliant, func(i, j int) bool { return compliant[i].Layer < compliant[j].Layer })
	sort.Slice(risks, func(i, j int) bool { return risks[i].Layer < risks[j].Layer })

	var b strings.Builder
	b.WriteString("# Four-Layer Decoupling Audit\n\n")
	b.WriteString(fmt.Sprintf("## Verdict\n\nRisk: %s.\n\n", report.OverallRisk))
	b.WriteString("## Compliant Boundaries\n\n")
	if len(compliant) == 0 {
		b.WriteString("- None found.\n")
	}
	for _, f := range compliant {
		b.WriteString(fmt.Sprintf("- %s: %s\n", f.Layer, f.Detail))
	}
	b.WriteString("\n## Remaining Boundary Risks\n\n")
	if len(risks) == 0 {
		b.WriteString("- None found.\n")
	}
	for _, f := range risks {
		b.WriteString(fmt.Sprintf("- Risk %s: %s: %s\n", f.Risk, f.Layer, f.Detail))
	}
	b.WriteString("\n## Follow-up Refactor Suggestions\n\n")
	b.WriteString("- Keep receptionist routing policy outside `cmd/hub`.\n")
	b.WriteString("- Keep worker outputs as artifacts/proposals; write memory only through coordinator approval.\n")
	b.WriteString("- Keep the durable SessionStore seam wired through runtime config; replace the local JSON adapter with a cloud adapter without moving state back into workers.\n")
	b.WriteString("- Keep artifact refs behind the worker-layer `StoreBackend` seam so future cloud artifact storage can replace local file refs without changing DAG/session/work-order contracts.\n")
	b.WriteString("- Keep node execution facts in the coordinator-owned `NodeRunRecord` ledger; do not push prompt text, memory contents, or worker transcripts into the run ledger.\n")
	b.WriteString("- Keep notification transports as daemon-owned observation seams; delivery failures must not block work-order execution, and cursors must advance only after successful delivery.\n")
	b.WriteString("- Keep the work-order status file as a read-only observation index with active task and latest event summaries, not a scheduler control path.\n")
	b.WriteString("- Keep tester nodes bound to `TestHarness`; build, vet, and test commands must execute through the worker `CommandRunner` and non-zero exits must fail the node.\n")
	b.WriteString("- Keep explicit execution backends behind declared worker capability checks; backend-blind legacy workers may only handle empty-backend compatibility tasks.\n")
	b.WriteString("- Keep worker-fleet observability as read-only snapshots of pool metrics, worker names, backend support, and in-flight counts; do not expose worker handles through status JSON.\n")
	b.WriteString("- Keep dynamic worker roster updates behind the worker-layer `Pool.UpdateWorkers` seam; service discovery may feed it, but coordinator/orchestrator should not mutate pool internals.\n")
	b.WriteString("- Keep worker roster discovery controllers in the worker layer; cmd/receptionist may start lifecycle only, but must not parse roster files or build worker instances.\n")
	b.WriteString("- Keep worker lifecycle reconcile in the worker layer; retiring workers must be removed from dispatch before drain/destroy, and coordinator/receptionist must not own worker destruction.\n")
	b.WriteString("- Keep worker registration discovery in the worker layer; external worker heartbeats may feed desired worker state, but coordinator/receptionist/cmd must not parse registrations or own expiry.\n")
	b.WriteString("- Add sandbox-required acceptance mode once CubeSandbox is stable.\n")
	b.WriteString("- Keep MCP process launch behind the worker-layer `MCPProcessLauncher` seam so host and sandbox launchers do not leak into coordinator code.\n")
	b.WriteString("- Keep role skill/tool/MCP refs materialized at the worker boundary; required capability failures must fail closed before any harness or sandbox command starts.\n")
	return b.String()
}

func checkReceptionist(root string) Finding {
	cli := readFile(root, "cmd", "hub", "receptionist.go")
	policyExists := fileExists(root, "internal", "receptionist", "policy.go")
	runnerExists := fileExists(root, "internal", "receptionist", "work_order_runner.go")
	daemonExists := fileExists(root, "internal", "receptionist", "work_order_daemon.go")
	supervisorExists := fileExists(root, "internal", "receptionist", "work_order_supervisor.go")
	timelineExists := fileExists(root, "internal", "receptionist", "work_order_timeline.go")
	notificationsExists := fileExists(root, "internal", "receptionist", "work_order_notifications.go")
	outboxExists := fileExists(root, "internal", "receptionist", "work_order_outbox.go")
	statusExists := fileExists(root, "internal", "receptionist", "work_order_status.go")
	store := readFile(root, "internal", "receptionist", "work_order_store.go")
	directExecutionInCLI := containsAny(cli, []string{
		"pipeline.NewEngine",
		".RunDAG(",
		"yaml.Unmarshal",
		"os.ReadFile(pipeline",
	})
	if policyExists && runnerExists && daemonExists && supervisorExists && timelineExists && notificationsExists && outboxExists && statusExists &&
		strings.Contains(store, "Timeline") && strings.Contains(store, "NotificationsSince") &&
		!directExecutionInCLI &&
		!strings.Contains(cli, "func classifyWorkOrder") && !strings.Contains(cli, "func needsApproval") {
		return pass("Receptionist / Coordinator", "natural-language shell delegates policy, work order lifecycle execution, supervised background continuation, recovery, durable timeline, notification cursor, outbox, and status seams to internal receptionist components.")
	}
	return risk("Receptionist / Coordinator", "Medium", "routing, execution, or daemon behavior is still concentrated in the CLI entrypoint.")
}

func checkNotificationTransport(root string) Finding {
	transport := readFile(root, "internal", "receptionist", "work_order_notification_transport.go")
	outbox := readFile(root, "internal", "receptionist", "work_order_outbox.go")
	store := readFile(root, "internal", "receptionist", "work_order_store.go")
	daemonCLI := readFile(root, "cmd", "hub", "receptionist.go")
	mainCLI := readFile(root, "cmd", "hub", "main.go")

	transportOK := strings.Contains(transport, "type WorkOrderNotificationTransport interface") &&
		strings.Contains(transport, "type WorkOrderNotificationDispatcher struct") &&
		strings.Contains(transport, "NewWorkOrderNotificationDispatcher") &&
		strings.Contains(transport, "d.store.NotificationsSince(afterSequence, limit)") &&
		strings.Contains(transport, "d.transport.Deliver(ctx, records)") &&
		strings.Contains(transport, "writeNotificationCursor(d.cursorPath, last.Sequence)") &&
		strings.Contains(transport, "type JSONLNotificationTransport struct") &&
		strings.Contains(transport, "type WebhookNotificationTransport struct") &&
		strings.Contains(transport, "type WorkOrderNotificationWebhookPayload struct") &&
		strings.Contains(transport, "http.MethodPost") &&
		strings.Contains(transport, "resp.StatusCode < 200 || resp.StatusCode >= 300")
	outboxOK := strings.Contains(outbox, "NewWorkOrderNotificationDispatcher") &&
		strings.Contains(outbox, "NewJSONLNotificationTransport(o.outboxPath)")
	storeOK := strings.Contains(store, "NotificationsSince") &&
		strings.Contains(store, "LatestNotifications")
	daemonOK := strings.Contains(daemonCLI, "startNotificationOutbox(ctx, store, opts)") &&
		strings.Contains(daemonCLI, "startNotificationWebhook(ctx, store, opts)") &&
		strings.Contains(daemonCLI, "NewJSONLNotificationTransport(opts.OutboxPath)") &&
		strings.Contains(daemonCLI, "NewWebhookNotificationTransport(opts.WebhookURL, nil)") &&
		strings.Contains(daemonCLI, "flushNotificationDispatcher") &&
		strings.Contains(daemonCLI, "[daemon] %s error") &&
		strings.Contains(daemonCLI, "return")
	flagsOK := strings.Contains(mainCLI, "workOrderWebhook") &&
		strings.Contains(mainCLI, "--work-order-webhook") &&
		strings.Contains(mainCLI, "workOrderWebhookCursor") &&
		strings.Contains(mainCLI, "WebhookURL:") &&
		strings.Contains(mainCLI, "WebhookCursorPath:")
	ownershipLeak := containsAnyInDir(root, filepath.Join("internal", "coordinator"), notificationTransportOwnershipNeedles()) ||
		containsAnyInDir(root, filepath.Join("internal", "worker"), notificationTransportOwnershipNeedles()) ||
		containsAnyInDir(root, filepath.Join("internal", "orchestrator"), notificationTransportOwnershipNeedles())

	if transportOK && outboxOK && storeOK && daemonOK && flagsOK && !ownershipLeak {
		return pass("Notification Transport", "work-order notifications flow through a receptionist-owned dispatcher with JSONL and webhook transports; daemon wiring can push events externally, delivery failure stays observational, and coordinator/worker/orchestrator layers do not own notification transport.")
	}
	return risk("Notification Transport", "Medium", "work-order notification delivery is missing a dispatcher/transport seam, webhook daemon wiring, success-only cursor advancement, or has leaked transport ownership into coordinator/worker/orchestrator code.")
}

func checkWorkOrderStatusSurface(root string) Finding {
	statusSrc := readFile(root, "internal", "receptionist", "work_order_status.go")
	launchStatusSrc := readFile(root, "internal", "receptionist", "work_order_launch_status.go")
	daemonCLI := readFile(root, "cmd", "hub", "receptionist.go")
	launchStatusCLI := readFile(root, "cmd", "hub", "receptionist_launch_status.go")
	mainCLI := readFile(root, "cmd", "hub", "main.go")

	statusOK := strings.Contains(statusSrc, "type WorkOrderStatus struct") &&
		strings.Contains(statusSrc, "LatestEventSequence") &&
		strings.Contains(statusSrc, "ActiveTasks") &&
		strings.Contains(statusSrc, "LatestEvents") &&
		strings.Contains(statusSrc, "WorkerFleet") &&
		strings.Contains(statusSrc, "type WorkOrderStatusTask struct") &&
		strings.Contains(statusSrc, "NodeRunCount") &&
		strings.Contains(statusSrc, "NodeCheckpointCount") &&
		strings.Contains(statusSrc, "LastEventSequence") &&
		strings.Contains(statusSrc, "LastHeartbeat") &&
		strings.Contains(statusSrc, "type WorkOrderStatusEvent struct") &&
		strings.Contains(statusSrc, "type WorkOrderWorkerFleet struct") &&
		strings.Contains(statusSrc, "type WorkOrderWorkerStatus struct") &&
		strings.Contains(statusSrc, "WorkerLaunches") &&
		strings.Contains(launchStatusSrc, "type WorkOrderLaunchStatus struct") &&
		strings.Contains(statusSrc, "func BuildWorkOrderStatus") &&
		strings.Contains(statusSrc, "func BuildWorkOrderStatusWithFleet") &&
		strings.Contains(statusSrc, "func BuildWorkOrderStatusWithObservations") &&
		strings.Contains(statusSrc, "summarizeStatusTask") &&
		strings.Contains(statusSrc, "summarizeStatusEvents") &&
		strings.Contains(statusSrc, "latestStatusEvents(events, 20)") &&
		strings.Contains(statusSrc, "func WriteWorkOrderStatusFile") &&
		strings.Contains(statusSrc, "func WriteWorkOrderStatusFileWithFleet") &&
		strings.Contains(statusSrc, "func WriteWorkOrderStatusFileWithObservations") &&
		strings.Contains(statusSrc, "cloneWorkerFleet(fleet)") &&
		strings.Contains(statusSrc, "cloneWorkerLaunchStatuses(launches)") &&
		strings.Contains(launchStatusSrc, "func cloneWorkerLaunchStatuses")
	daemonOK := strings.Contains(daemonCLI, "startWorkOrderStatusFile(ctx, store, pool, opts)") &&
		strings.Contains(daemonCLI, "writeWorkOrderStatusFile(store, pool, opts.StatusPath)") &&
		strings.Contains(daemonCLI, "receptionistpolicy.WriteWorkOrderStatusFileWithObservations(path, store.Snapshot(), time.Now(), workerFleetStatus(pool), workerLaunchStatusesFromEnv())") &&
		strings.Contains(daemonCLI, "func workerFleetStatus(pool *worker.Pool)") &&
		strings.Contains(daemonCLI, "snapshot := pool.FleetSnapshot()") &&
		strings.Contains(launchStatusCLI, "func workerLaunchStatusesFromEnv()") &&
		strings.Contains(launchStatusCLI, "os.Getenv(\"WORKER_LAUNCH_STATUS_PATH\")") &&
		strings.Contains(launchStatusCLI, "worker.NewWorkerLaunchStatusStore(path).LoadEntries(context.Background())")
	flagsOK := strings.Contains(mainCLI, "workOrderStatus") &&
		strings.Contains(mainCLI, "--work-order-status-file") &&
		strings.Contains(mainCLI, "StatusPath:") &&
		strings.Contains(mainCLI, "StatusPoll:")
	ownershipLeak := containsAnyInDir(root, filepath.Join("internal", "coordinator"), workOrderStatusOwnershipNeedles()) ||
		containsAnyInDir(root, filepath.Join("internal", "worker"), workOrderStatusOwnershipNeedles()) ||
		containsAnyInDir(root, filepath.Join("internal", "orchestrator"), workOrderStatusOwnershipNeedles())

	if statusOK && daemonOK && flagsOK && !ownershipLeak {
		return pass("Work Order Status Surface", "daemon status JSON is a receptionist-owned observation index with queue counts, active task summaries, node run/checkpoint counts, heartbeat refs, bounded latest timeline events, worker-fleet snapshot, and worker-launch lifecycle observations; coordinator/worker/orchestrator layers do not own the status surface.")
	}
	return risk("Work Order Status Surface", "Medium", "work-order daemon status is missing active task, latest event, worker-fleet, or worker-launch summaries, daemon flag/wiring, bounded event output, or ownership leaked outside receptionist observation code.")
}

func checkDAGSession(root string) Finding {
	dagSrc := readFile(root, "internal", "orchestrator", "dag_engine.go")
	pipelineSrc := readFile(root, "internal", "pipeline", "pipeline.go")
	dagSessionOK := strings.Contains(dagSrc, "InputCheckpointID") &&
		strings.Contains(dagSrc, "NewCheckpoint") &&
		strings.Contains(dagSrc, "MemoryProposalPolicy") &&
		strings.Contains(dagSrc, "recordNodeFailure") &&
		strings.Contains(dagSrc, "enforceRequiredSandboxResult") &&
		strings.Contains(dagSrc, "required sandbox result rejected") &&
		strings.Contains(dagSrc, "res.Backend != types.BackendSandbox") &&
		strings.Contains(dagSrc, "res.Degraded") &&
		strings.Contains(dagSrc, "Success:              success") &&
		strings.Contains(dagSrc, "blocked by failed dependency") &&
		strings.Contains(dagSrc, "result.NodeCheckpoints[node.ID] = res.CheckpointID")
	stageRoleDAGOK := strings.Contains(pipelineSrc, "func (e *Engine) buildStageDAG") &&
		strings.Contains(pipelineSrc, "func (e *Engine) agentForRole") &&
		strings.Contains(pipelineSrc, "e.hub.RunDAG(ctx, stageDAG)") &&
		!strings.Contains(pipelineSrc, "e.hub.Run(ctx, stageInput)")
	if dagSessionOK && stageRoleDAGOK {
		return pass("DAG / Pipeline", "DAG nodes bind explicit checkpoints, reject degraded or non-sandbox results when sandbox is required, emit success or failed checkpoints with provenance, block dependents after failed dependencies, carry proposal-only memory policy, and pipeline agent_role stages run as explicit single-node DAGs instead of bypassing DAG/session contracts.")
	}
	if !dagSessionOK && !stageRoleDAGOK {
		return risk("DAG / Pipeline", "High", "DAG execution is missing explicit checkpoint, sandbox-required result enforcement, failed-checkpoint provenance, dependency-blocking, or memory proposal policy wiring, and pipeline stage agent_role can bypass DAG/session contracts.")
	}
	if !dagSessionOK {
		return risk("DAG / Pipeline", "High", "DAG execution is missing explicit checkpoint, sandbox-required result enforcement, failed-checkpoint provenance, dependency-blocking, or memory proposal policy wiring.")
	}
	return risk("DAG / Pipeline", "High", "pipeline stage agent_role is not proven to bind execution through explicit single-node DAGs, or old hub.Run stage execution is still present.")
}

func checkSessionCheckpoint(root string) Finding {
	src := readFile(root, "internal", "session", "checkpoint.go")
	persistence := readFile(root, "internal", "session", "persistence.go")
	query := readFile(root, "internal", "session", "query.go")
	workspaceSnapshot := readFile(root, "internal", "session", "workspace_snapshot_backend.go")
	sessionSrc := readFile(root, "internal", "session", "session.go")
	dagSrc := readFile(root, "internal", "orchestrator", "dag_engine.go")
	wiring := readFile(root, "internal", "worker", "hub_wiring.go")
	configSrc := readFile(root, "config", "config.go")
	if strings.Contains(src, "Artifacts") && strings.Contains(src, "ArtifactRefs") && strings.Contains(src, "MemoryProposals") &&
		strings.Contains(src, "Backend") &&
		strings.Contains(persistence, "type SessionStoreBackend interface") &&
		strings.Contains(persistence, "type FileSessionStoreBackend") &&
		strings.Contains(persistence, "EnablePersistenceBackend") &&
		strings.Contains(persistence, "NewDurableStore") &&
		strings.Contains(persistence, "EnablePersistence") &&
		strings.Contains(persistence, "LastPersistenceError") &&
		strings.Contains(query, "type PersistedState") &&
		strings.Contains(query, "saveToBackend") &&
		strings.Contains(query, "applyPersistedState") &&
		strings.Contains(workspaceSnapshot, "type WorkspaceSnapshotBackend interface") &&
		strings.Contains(workspaceSnapshot, "type FileWorkspaceSnapshotBackend") &&
		strings.Contains(workspaceSnapshot, "Capture") &&
		strings.Contains(workspaceSnapshot, "Restore") &&
		strings.Contains(dagSrc, "SetWorkspaceSnapshotBackend") &&
		strings.Contains(dagSrc, "workspaceSnapshotBackend().Capture") &&
		strings.Contains(dagSrc, "workspaceSnapshotBackend().Restore") &&
		strings.Contains(sessionSrc, "autosave()") &&
		strings.Contains(wiring, "cfg.Session.Path") &&
		strings.Contains(wiring, "session.NewDurableStore") &&
		strings.Contains(configSrc, "SESSION_STORE_PATH") {
		return pass("Session / Checkpoint", "checkpoints carry legacy and structured artifact references, memory proposals, and workspace snapshot backend metadata; the session tree has replaceable SessionStoreBackend and WorkspaceSnapshotBackend seams with local adapters, mutation-time autosave, and runtime config wiring.")
	}
	return risk("Session / Checkpoint", "Medium", "checkpoint metadata, replaceable SessionStore backend seam, replaceable workspace snapshot backend seam, durable autosave, or runtime wiring for session persistence is missing.")
}

func checkWorkerSandbox(root string) Finding {
	src := readFile(root, "internal", "worker", "sandbox.go")
	goroutine := readFile(root, "internal", "worker", "goroutine.go")
	mcpBridge := readFile(root, "internal", "worker", "sandbox_mcp_process.go")
	workerDir := filepath.Join("internal", "worker")
	workspaceIsolationOK := containsInDir(root, workerDir, "find %s -mindepth 1 -delete") &&
		containsInDir(root, workerDir, "tar -xzf")
	noReuseOK := containsInDir(root, workerDir, "h.Destroy()") &&
		containsInDir(root, workerDir, "fillWarmPool()") &&
		containsInDir(root, workerDir, "no sandbox reused across tasks")
	failedHarnessDownloadOK := strings.Contains(src, "downloaded, downloadErr := downloadWorkspace(res)") &&
		strings.Contains(src, "errors.Join(err, downloadErr)")
	commandExitCodeOK := strings.Contains(src, "sandboxExitCodeFromError(err)") &&
		strings.Contains(src, `"exit status "`) &&
		strings.Contains(src, `"exit "`) &&
		strings.Contains(src, "return -1")
	commandWorkDirOK := strings.Contains(src, "func sandboxCommandWorkDir") &&
		strings.Contains(src, "sandboxCommandWorkDir(workDir)") &&
		strings.Contains(src, `"/workspace"`) &&
		strings.Contains(src, `"/workspace/"`) &&
		strings.Contains(src, "escapes sandbox workspace")
	launchTimeoutOK := strings.Contains(src, "context.WithTimeout(ctx, launch.Timeout)") &&
		strings.Contains(src, "defer cancel()")
	noSandboxBrainOK := strings.Contains(src, "sandbox worker harness unavailable") &&
		strings.Contains(src, "no-harness sandbox execution disabled") &&
		!containsAny(src, []string{"w.client.Chat", "extractCodeBlocks", "toExecCommand"})
	noGoroutineBrainOK := strings.Contains(goroutine, "goroutine worker harness unavailable") &&
		strings.Contains(goroutine, "no-harness goroutine execution disabled") &&
		!containsAny(goroutine, []string{"w.client.Chat", "legacyExecute", "types.LLMRequest", "harness.RenderSystemPrompt"})
	if strings.Contains(src, "UploadWorkspace") && strings.Contains(src, "DownloadWorkspace") &&
		strings.Contains(src, "RequireSandbox") && strings.Contains(src, "FallbackReason") &&
		strings.Contains(src, "required sandbox harness unavailable") &&
		strings.Contains(src, "acquireSandboxMCPRuntime") && strings.Contains(src, "sandboxSessionMCPProcessLauncher") &&
		strings.Contains(goroutine, "goroutine harness execution failed") &&
		strings.Contains(goroutine, "SessionID:            spec.InputSessionID") &&
		strings.Contains(goroutine, "WorkspaceSnapshotRef: spec.WorkspaceSnapshotRef") &&
		strings.Contains(goroutine, "attachDiscoveredArtifacts(") &&
		strings.Contains(mcpBridge, "func (h *SandboxHandle) StartStdioMCPProcess") &&
		strings.Contains(mcpBridge, "mkfifo") &&
		workspaceIsolationOK && noReuseOK && failedHarnessDownloadOK && commandExitCodeOK && commandWorkDirOK && launchTimeoutOK && noSandboxBrainOK && noGoroutineBrainOK {
		return pass("Worker / Sandbox", "sandbox worker imports workspace, applies per-node launch timeout, constrains sandbox command working directories to /workspace, clears remote workspace before extract, destroys used sandboxes instead of reusing them, fails closed on missing required harness/runtime, disables no-harness sandbox LLM/code-block execution, disables no-harness goroutine LLM execution, preserves sandbox command exit codes for harness gates, acquires sandbox-local MCP, bridges stdio MCP through sandbox FIFOs, exports workspace even after harness failure, and worker failure paths preserve degraded lineage provenance.")
	}
	return risk("Worker / Sandbox", "High", "worker execution is not proving launch timeout enforcement, sandbox command workDir containment, remote workspace cleanup, no-reuse sandbox lifecycle, sandbox command exit-code preservation, sandbox-local MCP acquisition/stdio bridge, failed-harness workspace export, missing-harness fail-closed behavior, no-harness sandbox LLM/code-block disablement, no-harness goroutine LLM disablement, or degraded failure lineage semantics.")
}

func checkTestHarnessGate(root string) Finding {
	harnessSrc := readFile(root, "internal", "harness", "harness_impls.go")
	registrySrc := readFile(root, "internal", "worker", "registry.go")
	pipelineSrc := readFile(root, "pipelines", "software-watch-feature.yaml")

	harnessOK := strings.Contains(harnessSrc, "type TestHarness struct") &&
		strings.Contains(harnessSrc, "runHarnessCommand(ctx, runner, \"go build ./...\"") &&
		strings.Contains(harnessSrc, "runHarnessCommand(ctx, runner, \"go vet ./...\"") &&
		strings.Contains(harnessSrc, "runHarnessCommand(ctx, runner, \"go test ./...\"") &&
		strings.Contains(harnessSrc, "if buildResult.ExitCode != 0 || vetResult.ExitCode != 0 || testResult.ExitCode != 0") &&
		strings.Contains(harnessSrc, "test harness failed: build=%d vet=%d test=%d") &&
		strings.Contains(harnessSrc, "result, err := runner.Run(ctx, command, workDir)") &&
		strings.Contains(harnessSrc, "result.ExitCode = -1")
	registryOK := strings.Contains(registrySrc, `case "tester":`) &&
		strings.Contains(registrySrc, "return harness.NewTestHarness(client)") &&
		strings.Contains(registrySrc, "return harness.Capabilities{ReadFS: true, ExecuteCommands: true}")
	pipelineOK := strings.Contains(pipelineSrc, `role: "tester"`)

	if harnessOK && registryOK && pipelineOK {
		return pass("Test Harness Gate", "tester roles bind to TestHarness with read/execute capability; build, vet, and test all execute through the worker CommandRunner, command bridge errors become failed exits, and any failing check fails the DAG node instead of only writing a report.")
	}
	return risk("Test Harness Gate", "High", "tester execution is missing real go test coverage, CommandRunner-backed execution, failure propagation, tester role binding, or tester DAG usage.")
}

func checkWorkerBackendCapability(root string) Finding {
	pool := readFile(root, "internal", "worker", "pool.go")
	dag := readFile(root, "internal", "orchestrator", "dag_engine.go")
	poolTest := readFile(root, "internal", "worker", "pool_backend_selection_test.go")
	dagTest := readFile(root, "internal", "orchestrator", "worker_selection_test.go")

	poolGateOK := strings.Contains(pool, "func workerBackendSupport") &&
		strings.Contains(pool, "if backend == \"\"") &&
		strings.Contains(pool, "return true, true") &&
		strings.Contains(pool, "worker.(orchestrator.BackendCapableWorker)") &&
		strings.Contains(pool, "return false, false") &&
		strings.Contains(pool, "selectedSupports && (selectedDeclares || spec.Backend == \"\")") &&
		strings.Contains(pool, "declared && supported")
	dagGateOK := strings.Contains(dag, "if spec.Backend == \"\"") &&
		strings.Contains(dag, "capable, declaresBackend := w.(BackendCapableWorker)") &&
		strings.Contains(dag, "if !declaresBackend") &&
		strings.Contains(dag, "continue") &&
		strings.Contains(dag, "capable.SupportsBackend(spec.Backend)")
	regressionTestsOK := strings.Contains(poolTest, "TestPoolDispatchDoesNotUseBackendBlindWorkerForExplicitBackend") &&
		strings.Contains(poolTest, "backendBlindPoolTestWorker") &&
		strings.Contains(dagTest, "TestDAGEnginePickWorkerDoesNotUseBackendBlindWorkerForExplicitBackend") &&
		strings.Contains(dagTest, "legacyBackendBlindWorker")

	if poolGateOK && dagGateOK && regressionTestsOK {
		return pass("Worker Backend Capability", "explicit execution backends require declared BackendCapableWorker support in both pool and DAG dispatch; backend-blind legacy workers remain compatible only when backend is empty, with regression tests covering both paths.")
	}
	return risk("Worker Backend Capability", "Medium", "explicit backend dispatch can fall back to backend-blind workers, or the worker pool / DAG backend-capability regression tests are missing.")
}

func checkWorkerFleetObservability(root string) Finding {
	fleet := readFile(root, "internal", "worker", "fleet_snapshot.go")
	statusSrc := readFile(root, "internal", "receptionist", "work_order_status.go")
	daemonCLI := readFile(root, "cmd", "hub", "receptionist.go")
	workerTest := readFile(root, "internal", "worker", "fleet_snapshot_test.go")
	statusTest := readFile(root, "internal", "receptionist", "work_order_status_test.go")
	cliTest := readFile(root, "cmd", "hub", "receptionist_test.go")

	workerSnapshotOK := strings.Contains(fleet, "type FleetSnapshot struct") &&
		strings.Contains(fleet, "type WorkerSnapshot struct") &&
		strings.Contains(fleet, "func (p *Pool) FleetSnapshot() FleetSnapshot") &&
		strings.Contains(fleet, "PoolSize") &&
		strings.Contains(fleet, "QueueDepth") &&
		strings.Contains(fleet, "TotalDispatched") &&
		strings.Contains(fleet, "Workers") &&
		strings.Contains(fleet, "BackendBlind") &&
		strings.Contains(fleet, "SupportsSandbox") &&
		strings.Contains(fleet, "SupportsGoroutine") &&
		strings.Contains(fleet, "p.InFlight()") &&
		strings.Contains(fleet, "p.Workers()") &&
		strings.Contains(fleet, "workerSnapshot.Backends")
	statusConsumesDataOK := strings.Contains(statusSrc, "type WorkOrderWorkerFleet struct") &&
		strings.Contains(statusSrc, "type WorkOrderWorkerStatus struct") &&
		strings.Contains(statusSrc, "WorkerFleet") &&
		strings.Contains(statusSrc, "cloneWorkerFleet(fleet)") &&
		!strings.Contains(statusSrc, "internal/worker")
	cliMappingOK := strings.Contains(daemonCLI, "func workerFleetStatus(pool *worker.Pool)") &&
		strings.Contains(daemonCLI, "snapshot := pool.FleetSnapshot()") &&
		strings.Contains(daemonCLI, "WorkOrderWorkerFleet") &&
		strings.Contains(daemonCLI, "WorkOrderWorkerStatus") &&
		strings.Contains(daemonCLI, "string(backend)")
	testsOK := strings.Contains(workerTest, "TestPoolFleetSnapshotReportsWorkerBackendsAndMetrics") &&
		strings.Contains(statusTest, "TestBuildWorkOrderStatusWithFleetIncludesWorkerObservation") &&
		strings.Contains(cliTest, "TestReceptionistStatusFileIncludesWorkerFleetSnapshot")

	if workerSnapshotOK && statusConsumesDataOK && cliMappingOK && testsOK {
		return pass("Worker Fleet Observability", "worker pool exposes read-only fleet snapshots with pool metrics, backend capability, backend-blind compatibility, and in-flight counts; receptionist status consumes only copied data and tests cover worker, status, and CLI wiring.")
	}
	return risk("Worker Fleet Observability", "Medium", "worker fleet metrics, backend support, in-flight counts, status-file mapping, or regression tests are missing, making the hands layer hard to observe from the receptionist.")
}

func checkWorkerRosterUpdateSeam(root string) Finding {
	pool := readFile(root, "internal", "worker", "pool.go")
	poolTest := readFile(root, "internal", "worker", "pool_backend_selection_test.go")
	fleetTest := readFile(root, "internal", "worker", "fleet_snapshot_test.go")
	ownershipLeak := containsAnyInDir(root, filepath.Join("internal", "coordinator"), workerRosterUpdateNeedles()) ||
		containsAnyInDir(root, filepath.Join("internal", "orchestrator"), workerRosterUpdateNeedles()) ||
		containsAnyInDir(root, filepath.Join("cmd", "hub"), []string{"UpdateWorkers("})

	seamOK := strings.Contains(pool, "func (p *Pool) UpdateWorkers(workers []orchestrator.Worker)") &&
		strings.Contains(pool, "workers = normalizeWorkers(workers)") &&
		strings.Contains(pool, "p.mu.Lock()") &&
		strings.Contains(pool, "p.workers = workers") &&
		strings.Contains(pool, "p.lb = newLoadBalancer(p.strategy, workers)") &&
		strings.Contains(pool, "counter.Load() == 0") &&
		strings.Contains(pool, "func normalizeWorkers") &&
		strings.Contains(pool, "seen := make(map[string]struct{}") &&
		strings.Contains(pool, "return append([]orchestrator.Worker(nil), p.workers...)") &&
		strings.Contains(pool, "func (p *Pool) workerInFlightCounter")
	testsOK := strings.Contains(poolTest, "TestPoolUpdateWorkersRebuildsDispatchRoster") &&
		strings.Contains(poolTest, "TestPoolUpdateWorkersNormalizesRosterAndPreservesBusyCounters") &&
		strings.Contains(fleetTest, "TestPoolWorkersReturnsCopy")

	if seamOK && testsOK && !ownershipLeak {
		return pass("Worker Roster Update Seam", "worker roster replacement is isolated behind Pool.UpdateWorkers, rebuilds load balancing, preserves busy in-flight counters for observability, normalizes duplicate/nil workers, and exposes worker lists as copies without coordinator/orchestrator ownership.")
	}
	return risk("Worker Roster Update Seam", "Medium", "dynamic worker roster updates are missing a worker-layer seam, do not rebuild dispatch state safely, drop busy counters, expose mutable worker slices, lack tests, or leak update ownership into coordinator/orchestrator/CLI code.")
}

func checkWorkerRosterController(root string) Finding {
	controller := readFile(root, "internal", "worker", "roster_controller.go")
	wiring := readFile(root, "internal", "worker", "hub_wiring.go")
	configSrc := readFile(root, "config", "config.go")
	controllerTest := readFile(root, "internal", "worker", "roster_controller_test.go")
	wiringTest := readFile(root, "internal", "worker", "hub_wiring_test.go")
	mainCLI := readFile(root, "cmd", "hub", "main.go")

	controllerOK := strings.Contains(controller, "type WorkerRosterController struct") &&
		strings.Contains(controller, "NewFileWorkerRosterController") &&
		strings.Contains(controller, "func (c *WorkerRosterController) Refresh") &&
		strings.Contains(controller, "json.Unmarshal") &&
		strings.Contains(controller, "c.lifecycle.Apply(ctx, doc.Workers)") &&
		strings.Contains(controller, "lastHash") &&
		strings.Contains(controller, "Kind: \"error\"") &&
		strings.Contains(controller, "Kind: \"applied\"") &&
		strings.Contains(controller, "worker_retired")
	wiringOK := strings.Contains(wiring, "RosterController *WorkerRosterController") &&
		strings.Contains(wiring, "StartWorkerRosterController") &&
		strings.Contains(wiring, "NewFileWorkerRosterController") &&
		strings.Contains(wiring, "NewWorkerLifecycleController") &&
		strings.Contains(wiring, "cfg.WorkerRoster")
	configOK := strings.Contains(configSrc, "type WorkerRosterSettings struct") &&
		strings.Contains(configSrc, "WORKER_ROSTER_PATH") &&
		strings.Contains(configSrc, "WORKER_ROSTER_POLL")
	testsOK := strings.Contains(controllerTest, "TestWorkerRosterControllerAppliesFileRoster") &&
		strings.Contains(controllerTest, "TestWorkerRosterControllerRejectsBadRosterWithoutClearingExistingWorkers") &&
		strings.Contains(controllerTest, "TestWorkerRosterControllerDrainsPendingRetirementsForUnchangedRoster") &&
		strings.Contains(wiringTest, "TestWireHubAndPoolCreatesWorkerRosterControllerWhenConfigured")
	cmdLifecycleOnly := strings.Contains(mainCLI, "wired.StartWorkerRosterController(ctx)") &&
		!strings.Contains(mainCLI, "UpdateWorkers(") &&
		!strings.Contains(mainCLI, "json.Unmarshal")
	ownershipLeak := containsAnyInDir(root, filepath.Join("internal", "coordinator"), workerRosterControllerNeedles()) ||
		containsAnyInDir(root, filepath.Join("internal", "orchestrator"), workerRosterControllerNeedles()) ||
		containsAnyInDir(root, filepath.Join("internal", "receptionist"), workerRosterControllerNeedles())

	if controllerOK && wiringOK && configOK && testsOK && cmdLifecycleOnly && !ownershipLeak {
		return pass("Worker Roster Controller", "file-backed worker roster discovery lives in the worker layer, feeds Pool.UpdateWorkers through registry-built workers, ignores unchanged hashes, reports bad rosters without clearing the current pool, is wired from config/env, and cmd only starts controller lifecycle.")
	}
	return risk("Worker Roster Controller", "Medium", "worker roster discovery is missing a worker-layer controller, config/env wiring, bad-roster safety tests, hub lifecycle wiring, or has leaked roster parsing/building ownership into coordinator/orchestrator/receptionist/cmd.")
}

func checkWorkerLifecycleController(root string) Finding {
	lifecycle := readFile(root, "internal", "worker", "lifecycle_controller.go")
	lifecycleTest := readFile(root, "internal", "worker", "lifecycle_controller_test.go")
	roster := readFile(root, "internal", "worker", "roster_controller.go")
	wiring := readFile(root, "internal", "worker", "hub_wiring.go")

	controllerOK := strings.Contains(lifecycle, "type WorkerLifecycleController struct") &&
		strings.Contains(lifecycle, "type WorkerBuilder interface") &&
		strings.Contains(lifecycle, "func (c *WorkerLifecycleController) Apply") &&
		strings.Contains(lifecycle, "c.registry.BuildWorkers(settings)") &&
		strings.Contains(lifecycle, "c.pool.UpdateWorkers(desired)") &&
		strings.Contains(lifecycle, "drainAndDestroy") &&
		strings.Contains(lifecycle, "retire_pending") &&
		strings.Contains(lifecycle, "destroyWorker")
	testsOK := strings.Contains(lifecycleTest, "TestWorkerLifecycleControllerAppliesRosterAndDestroysRetiredWorkers") &&
		strings.Contains(lifecycleTest, "TestWorkerLifecycleControllerBadRosterDoesNotChangePool") &&
		strings.Contains(lifecycleTest, "TestWorkerLifecycleControllerRetirePendingWhenWorkerIsBusy") &&
		strings.Contains(lifecycleTest, "TestWorkerLifecycleControllerRetriesPendingRetirementsOnNextApply") &&
		strings.Contains(lifecycleTest, "TestWorkerLifecycleControllerKeepsActiveWorkerForSameName") &&
		strings.Contains(lifecycleTest, "TestWorkerLifecycleControllerRejectsNameReuseWhileRetirementPending")
	wiringOK := strings.Contains(roster, "c.lifecycle.Apply(ctx, doc.Workers)") &&
		strings.Contains(wiring, "NewWorkerLifecycleController(pool, registry)")
	ownershipLeak := containsAnyInDir(root, filepath.Join("internal", "coordinator"), workerLifecycleNeedles()) ||
		containsAnyInDir(root, filepath.Join("internal", "orchestrator"), workerLifecycleNeedles()) ||
		containsAnyInDir(root, filepath.Join("internal", "receptionist"), workerLifecycleNeedles()) ||
		containsAnyInDir(root, filepath.Join("cmd", "hub"), workerLifecycleNeedles())

	if controllerOK && testsOK && wiringOK && !ownershipLeak {
		return pass("Worker Lifecycle Controller", "worker lifecycle reconcile lives in the worker layer, builds desired workers through a WorkerBuilder seam, removes retired workers from dispatch before drain/destroy, leaves bad desired rosters without changing the pool, preserves busy retired workers as observable pending retirement, and is fed by the roster adapter without coordinator/receptionist ownership.")
	}
	return risk("Worker Lifecycle Controller", "Medium", "worker lifecycle reconcile is missing, does not remove retired workers before drain/destroy, clears the pool on bad desired state, destroys busy workers, lacks tests, or leaks worker destruction ownership outside the worker layer.")
}

func checkWorkerRegistrationController(root string) Finding {
	controller := readFile(root, "internal", "worker", "registration_controller.go")
	controllerTest := readFile(root, "internal", "worker", "registration_controller_test.go")
	wiring := readFile(root, "internal", "worker", "hub_wiring.go")
	wiringTest := readFile(root, "internal", "worker", "hub_wiring_test.go")
	configSrc := readFile(root, "config", "config.go")
	configTest := readFile(root, "config", "config_test.go")
	mainCLI := readFile(root, "cmd", "hub", "main.go")

	controllerOK := strings.Contains(controller, "type WorkerRegistrationController struct") &&
		strings.Contains(controller, "NewFileWorkerRegistrationController") &&
		strings.Contains(controller, "func (c *WorkerRegistrationController) Refresh") &&
		strings.Contains(controller, "json.Unmarshal") &&
		strings.Contains(controller, "registrationIsExpired") &&
		strings.Contains(controller, "time.Parse(time.RFC3339") &&
		strings.Contains(controller, "c.lifecycle.ApplyDiscovered(ctx, desired)") &&
		strings.Contains(controller, "c.lifecycle.DrainRetired(ctx)") &&
		strings.Contains(controller, "lastDesired")
	testsOK := strings.Contains(controllerTest, "TestWorkerRegistrationControllerAppliesLiveRegistrations") &&
		strings.Contains(controllerTest, "TestWorkerRegistrationControllerExpiresStaleRegistrations") &&
		strings.Contains(controllerTest, "TestWorkerRegistrationControllerRejectsBadRegistryWithoutClearingPool")
	wiringOK := strings.Contains(wiring, "RegistrationController *WorkerRegistrationController") &&
		strings.Contains(wiring, "StartWorkerDiscovery") &&
		strings.Contains(wiring, "NewFileWorkerRegistrationController") &&
		strings.Contains(wiring, "cfg.WorkerRegistry") &&
		strings.Contains(wiring, "registrationController != nil") &&
		strings.Contains(wiringTest, "TestWireHubAndPoolPrefersWorkerRegistrationControllerWhenConfigured")
	configOK := strings.Contains(configSrc, "type WorkerRegistrySettings struct") &&
		strings.Contains(configSrc, "WORKER_REGISTRY_PATH") &&
		strings.Contains(configSrc, "WORKER_REGISTRY_POLL") &&
		strings.Contains(configSrc, "WORKER_REGISTRY_TTL") &&
		strings.Contains(configTest, "WORKER_REGISTRY_PATH")
	cmdLifecycleOnly := strings.Contains(mainCLI, "wired.StartWorkerRosterController(ctx)") &&
		!strings.Contains(mainCLI, "WorkerRegistrationController") &&
		!strings.Contains(mainCLI, "WORKER_REGISTRY_PATH") &&
		!strings.Contains(mainCLI, "json.Unmarshal")
	ownershipLeak := containsAnyInDir(root, filepath.Join("internal", "coordinator"), workerRegistrationNeedles()) ||
		containsAnyInDir(root, filepath.Join("internal", "orchestrator"), workerRegistrationNeedles()) ||
		containsAnyInDir(root, filepath.Join("internal", "receptionist"), workerRegistrationNeedles())

	if controllerOK && testsOK && wiringOK && configOK && cmdLifecycleOnly && !ownershipLeak {
		return pass("Worker Registration Controller", "file-backed worker registration discovery lives in the worker layer, turns live heartbeats into desired workers, expires stale registrations by TTL, applies empty desired state for full retirement, prefers registration discovery over static rosters, and keeps cmd/receptionist/coordinator out of registration parsing and expiry.")
	}
	return risk("Worker Registration Controller", "Medium", "worker registration discovery is missing a worker-layer controller, TTL expiry, lifecycle reconcile wiring, stale-registration tests, runtime config, registration-over-roster precedence, or has leaked registration parsing/expiry into coordinator/orchestrator/receptionist/cmd.")
}

func checkMCPBoundary(root string) Finding {
	workerMCP := readFile(root, "internal", "worker", "mcp_manager.go")
	sandbox := readFile(root, "internal", "worker", "sandbox.go")
	stdioBridge := readFile(root, "internal", "worker", "mcp_stdio_client.go")
	processManager := readFile(root, "internal", "worker", "mcp_process_manager.go")
	wiring := readFile(root, "internal", "worker", "hub_wiring.go")
	pool := readFile(root, "internal", "worker", "pool.go")
	prompt := readFile(root, "internal", "harness", "prompt_context.go")
	coordinatorOwnsMCP := containsInDir(root, filepath.Join("internal", "coordinator"), "MCPManager") ||
		containsInDir(root, filepath.Join("cmd", "hub"), "MCPManager")
	if strings.Contains(workerMCP, "type MCPManager interface") &&
		strings.Contains(workerMCP, "UnconfiguredMCPManager") &&
		strings.Contains(workerMCP, "Tools() []tools.Tool") &&
		strings.Contains(workerMCP, "requiredMCPRuntimeError") &&
		strings.Contains(workerMCP, "binding.Required") &&
		strings.Contains(workerMCP, "requiredMCPFailureResult") &&
		strings.Contains(sandbox, "requiredMCPRuntimeError(launch.MCPServers") &&
		strings.Contains(stdioBridge, "tools/list") &&
		strings.Contains(stdioBridge, "tools/call") &&
		strings.Contains(processManager, "type MCPProcessLauncher interface") &&
		strings.Contains(processManager, "type SandboxProcessMCPManager struct") &&
		strings.Contains(wiring, "selectMCPManager") &&
		strings.Contains(wiring, "NewSandboxProcessMCPManager") &&
		strings.Contains(pool, "acquireMCPRuntime") &&
		strings.Contains(pool, "session.Tools()") &&
		strings.Contains(pool, "requiredMCPRuntimeError(spec.MCPServers") &&
		strings.Contains(prompt, "MCP Runtime Context") &&
		strings.Contains(prompt, "never exposes commands") &&
		!coordinatorOwnsMCP {
		return pass("MCP Runtime Boundary", "MCP lifecycle, process launch, required-MCP fail-closed checks, and callable tool mounting stay in the worker layer with redacted runtime context; coordinator/receptionist only declare refs.")
	}
	return risk("MCP Runtime Boundary", "Medium", "MCP lifecycle, required-MCP fail-closed checks, process launch, or tool bridging is missing a worker-layer seam or leaks ownership back into coordinator/receptionist.")
}

func checkCapabilityMaterialization(root string) Finding {
	typesSrc := readFile(root, "internal", "types", "types.go")
	capabilitySrc := readFile(root, "internal", "worker", "capability_materialization.go")
	pool := readFile(root, "internal", "worker", "pool.go")
	coordinatorOwnsCapabilities := containsInDir(root, filepath.Join("internal", "coordinator"), "MaterializedCapabilities") ||
		containsInDir(root, filepath.Join("cmd", "hub"), "MaterializedCapabilities")

	if strings.Contains(typesSrc, "Required bool") &&
		strings.Contains(capabilitySrc, "type MaterializedCapabilities struct") &&
		strings.Contains(capabilitySrc, "func materializeCapabilities") &&
		strings.Contains(capabilitySrc, "resolveSkillContexts") &&
		strings.Contains(capabilitySrc, "ensureDeclaredSkillContexts") &&
		strings.Contains(capabilitySrc, "func requiredSkillError") &&
		strings.Contains(capabilitySrc, "required skill unavailable") &&
		strings.Contains(capabilitySrc, "requiredSkillFailureResult") &&
		strings.Contains(pool, "materializeCapabilities(spec") &&
		strings.Contains(pool, "requiredSkillError(materialized.Skills") &&
		strings.Contains(pool, "requiredSkillFailureResult") &&
		strings.Contains(pool, "bindLaunchContractWithMaterializedCapabilities") &&
		!coordinatorOwnsCapabilities {
		return pass("Capability Materialization", "role skill, local tool, MCP runtime context, and capability flags are materialized at the worker boundary; required skill failures fail closed before harness execution while optional refs remain explicit unavailable context.")
	}
	return risk("Capability Materialization", "Medium", "role capability refs are not proven to materialize at the worker boundary, required skill failures may fail open, or capability materialization ownership leaked into coordinator/receptionist.")
}

func checkMemoryGovernance(root string) Finding {
	workerWrites := containsInDir(root, filepath.Join("internal", "worker"), ".Upsert(")
	orchestratorWrites := containsInDir(root, filepath.Join("internal", "orchestrator"), ".Upsert(")
	reviewer := readFile(root, "internal", "coordinator", "memory_review.go")
	if !workerWrites && !orchestratorWrites && strings.Contains(reviewer, "ReviewMemoryProposals") {
		return pass("Memory Governance", "workers and DAG execution do not write memory; coordinator reviewer is the approval path.")
	}
	return risk("Memory Governance", "High", "memory writes are missing coordinator approval or appear in worker/orchestrator code.")
}

func checkArtifactStoreBoundary(root string) Finding {
	store := readFile(root, "internal", "artifact", "store.go")
	launch := readFile(root, "internal", "worker", "launch_contract.go")
	pool := readFile(root, "internal", "worker", "pool.go")
	workerArtifacts := readFile(root, "internal", "worker", "artifacts.go")
	checkpoint := readFile(root, "internal", "session", "checkpoint.go")
	dag := readFile(root, "internal", "orchestrator", "dag_engine.go")
	orchestrator := readFile(root, "internal", "orchestrator", "orchestrator.go")
	pipeline := readFile(root, "internal", "pipeline", "pipeline.go")
	workOrder := readFile(root, "internal", "receptionist", "work_order_store.go")
	runner := readFile(root, "internal", "receptionist", "work_order_runner.go")

	if strings.Contains(store, "type StoreBackend interface") &&
		strings.Contains(store, "type LocalStoreBackend") &&
		strings.Contains(store, "Discover(rootDir, namespace string)") &&
		strings.Contains(store, "NormalizeLegacyAndRefs") &&
		strings.Contains(launch, "ArtifactStore        artifact.StoreBackend") &&
		strings.Contains(pool, "ArtifactStore   artifact.StoreBackend") &&
		strings.Contains(pool, "artifact.NewLocalStoreBackend()") &&
		strings.Contains(workerArtifacts, "discoverArtifactRefs") &&
		strings.Contains(workerArtifacts, "store.Discover(launch.ArtifactDir, launch.ArtifactNamespace)") &&
		strings.Contains(checkpoint, "ArtifactRefs") &&
		strings.Contains(dag, "NodeArtifactRefs") &&
		strings.Contains(dag, "ArtifactRefs:         artifact.CloneRefs") &&
		strings.Contains(dag, "recordRunArtifacts") &&
		strings.Contains(orchestrator, "NodeArtifactRefs") &&
		strings.Contains(pipeline, "mergeArtifactRefMapStrict") &&
		strings.Contains(pipeline, "mergeNestedArtifactRefMapStrict") &&
		strings.Contains(workOrder, "ArtifactRefs") &&
		strings.Contains(workOrder, "NodeArtifactRefs") &&
		strings.Contains(runner, "task.ArtifactRefs = result.ArtifactRefs") &&
		strings.Contains(runner, "task.NodeArtifactRefs = result.NodeArtifactRefs") {
		return pass("Artifact Store Boundary", "artifact references flow through a replaceable StoreBackend seam with local adapter discovery, legacy path compatibility, strict pipeline namespace merge, checkpoint/run-result propagation, and work-order persistence.")
	}
	return risk("Artifact Store Boundary", "Medium", "artifact refs are not fully behind a replaceable StoreBackend seam or are not propagated through worker, DAG/session, pipeline, and work-order boundaries.")
}

func checkNodeRunLedger(root string) Finding {
	orchestrator := readFile(root, "internal", "orchestrator", "orchestrator.go")
	nodeRun := readFile(root, "internal", "orchestrator", "node_run.go")
	ledger := readFile(root, "internal", "orchestrator", "node_run_ledger.go")
	dag := readFile(root, "internal", "orchestrator", "dag_engine.go")
	hub := readFile(root, "internal", "orchestrator", "hub.go")
	pipeline := readFile(root, "internal", "pipeline", "pipeline.go")
	workOrder := readFile(root, "internal", "receptionist", "work_order_store.go")
	runner := readFile(root, "internal", "receptionist", "work_order_runner.go")
	answers := readFile(root, "internal", "receptionist", "work_order_answers.go")
	mailbox := readFile(root, "internal", "receptionist", "work_order_mailbox.go")
	cliOutput := readFile(root, "cmd", "hub", "output.go")
	configSrc := readFile(root, "config", "config.go")
	wiring := readFile(root, "internal", "worker", "hub_wiring.go")

	if strings.Contains(orchestrator, "RunID") &&
		strings.Contains(orchestrator, "NodeRuns             map[string]NodeRunRecord") &&
		strings.Contains(orchestrator, "type NodeRunRecord struct") &&
		strings.Contains(orchestrator, "RunID                string") &&
		strings.Contains(orchestrator, "WorkerName") &&
		strings.Contains(orchestrator, "InputCheckpointID") &&
		strings.Contains(orchestrator, "OutputCheckpointID") &&
		strings.Contains(orchestrator, "Recovered") &&
		strings.Contains(orchestrator, "Degraded") &&
		strings.Contains(ledger, "type NodeRunLedger interface") &&
		strings.Contains(ledger, "type FileNodeRunLedger") &&
		strings.Contains(ledger, "RecordNodeRun(ctx context.Context") &&
		strings.Contains(ledger, "ListNodeRuns(ctx context.Context") &&
		strings.Contains(nodeRun, "nodeLaunchRunRecord") &&
		strings.Contains(nodeRun, "finishNodeRunRecord") &&
		strings.Contains(nodeRun, "nodeBuildFailureRunRecord") &&
		strings.Contains(nodeRun, "nodeNoWorkerRunRecord") &&
		strings.Contains(dag, "SetNodeRunLedger") &&
		strings.Contains(dag, "RunID:               runCtx.runID") &&
		strings.Contains(dag, "record.RunID = runCtx.runID") &&
		strings.Contains(dag, "e.recordNodeRun(ctx,") &&
		strings.Contains(dag, "NodeRuns:            make(map[string]NodeRunRecord)") &&
		strings.Contains(dag, "nodeBuildFailureRunRecord(node, err)") &&
		strings.Contains(dag, "nodeNoWorkerRunRecord(node, spec)") &&
		strings.Contains(dag, "result.NodeRuns[node.ID] = record") &&
		strings.Contains(dag, "result.NodeRuns[node.ID] = finalRecord") &&
		strings.Contains(hub, "SetNodeRunLedger") &&
		strings.Contains(pipeline, "NodeRuns            map[string]orchestrator.NodeRunRecord") &&
		strings.Contains(pipeline, "RunID") &&
		strings.Contains(pipeline, "mergeNodeRunMapStrict") &&
		strings.Contains(pipeline, "value.NodeID = mergedKey") &&
		strings.Contains(workOrder, "RunID") &&
		strings.Contains(workOrder, "NodeRuns             map[string]orchestrator.NodeRunRecord") &&
		strings.Contains(workOrder, "cloneNodeRuns") &&
		strings.Contains(runner, "task.RunID = result.RunID") &&
		strings.Contains(runner, "task.NodeRuns = result.NodeRuns") &&
		strings.Contains(runner, "RunID:               pipeResult.RunID") &&
		strings.Contains(runner, "NodeRuns:            pipeResult.NodeRuns") &&
		strings.Contains(answers, "run_id: %s") &&
		strings.Contains(answers, "renderNodeRun") &&
		strings.Contains(answers, "sandbox_required=true") &&
		strings.Contains(answers, "recovered=") &&
		strings.Contains(mailbox, "node_runs: %d recorded") &&
		strings.Contains(cliOutput, `"run_id"`) &&
		strings.Contains(cliOutput, `"node_runs"`) &&
		strings.Contains(configSrc, "NodeRunLedgerSettings") &&
		strings.Contains(configSrc, "NODE_RUN_LEDGER_PATH") &&
		strings.Contains(wiring, "cfg.RunLedger.Path") &&
		strings.Contains(wiring, "NewFileNodeRunLedger") &&
		strings.Contains(wiring, "hub.SetNodeRunLedger") {
		return pass("Node Run Ledger", "coordinator-owned node execution facts are recorded at launch/result time, persisted through a replaceable NodeRunLedger seam with a local file adapter and runtime config, stage-namespaced through pipelines, persisted on work orders, rendered to users, and exported as JSON without moving prompts, transcripts, or memory contents into workers.")
	}
	return risk("Node Run Ledger", "Medium", "node execution metadata is missing the replaceable NodeRunLedger seam, local adapter/config wiring, DAG write path, RunID propagation, or full DAG/pipeline/work-order/user/JSON propagation, reducing always-on observability and recovery auditability.")
}

func pass(layer, detail string) Finding {
	return Finding{Layer: layer, Status: "pass", Risk: "Low", Detail: detail}
}

func risk(layer, riskLevel, detail string) Finding {
	return Finding{Layer: layer, Status: "risk", Risk: riskLevel, Detail: detail}
}

func readFile(root string, parts ...string) string {
	path := filepath.Join(append([]string{root}, parts...)...)
	data, _ := os.ReadFile(path)
	return string(data)
}

func fileExists(root string, parts ...string) bool {
	path := filepath.Join(append([]string{root}, parts...)...)
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func containsInDir(root, relDir, needle string) bool {
	dir := filepath.Join(root, relDir)
	found := false
	_ = filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() || found {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr == nil && strings.Contains(string(data), needle) {
			found = true
		}
		return nil
	})
	return found
}

func containsAny(s string, needles []string) bool {
	for _, needle := range needles {
		if strings.Contains(s, needle) {
			return true
		}
	}
	return false
}

func containsAnyInDir(root, relDir string, needles []string) bool {
	dir := filepath.Join(root, relDir)
	found := false
	_ = filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() || found {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr == nil && containsAny(string(data), needles) {
			found = true
		}
		return nil
	})
	return found
}

func notificationTransportOwnershipNeedles() []string {
	return []string{
		"WorkOrderNotificationTransport",
		"WorkOrderNotificationDispatcher",
		"JSONLNotificationTransport",
		"WebhookNotificationTransport",
		"WorkOrderNotificationWebhookPayload",
		"NewWorkOrderNotificationDispatcher",
		"NewJSONLNotificationTransport",
		"NewWebhookNotificationTransport",
	}
}

func workOrderStatusOwnershipNeedles() []string {
	return []string{
		"WorkOrderStatus",
		"WorkOrderStatusTask",
		"WorkOrderStatusEvent",
		"BuildWorkOrderStatus",
		"WriteWorkOrderStatusFile",
	}
}

func workerRosterUpdateNeedles() []string {
	return []string{
		"UpdateWorkers(",
		"normalizeWorkers(",
		"workerInFlightCounter(",
	}
}

func workerRosterControllerNeedles() []string {
	return []string{
		"WorkerRosterController",
		"NewFileWorkerRosterController",
		"WorkerRosterSettings",
		"BuildWorkers(",
		"WORKER_ROSTER_PATH",
	}
}

func workerLifecycleNeedles() []string {
	return []string{
		"WorkerLifecycleController",
		"NewWorkerLifecycleController",
		"drainAndDestroy",
		"destroyWorker",
		"retire_pending",
	}
}

func workerRegistrationNeedles() []string {
	return []string{
		"WorkerRegistrationController",
		"NewFileWorkerRegistrationController",
		"WorkerRegistrySettings",
		"WORKER_REGISTRY_PATH",
		"registrationIsExpired",
	}
}
