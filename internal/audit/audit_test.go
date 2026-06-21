package audit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const pipelineStageDAGFixture = `
func (e *Engine) buildStageDAG(stage Stage, input string) {}
func (e *Engine) agentForRole(role string) {}
func run() { e.hub.RunDAG(ctx, stageDAG) }
RunID
NodeRuns            map[string]orchestrator.NodeRunRecord
func mergeNodeRunMapStrict() { value.NodeID = mergedKey }
func mergeArtifactRefMapStrict() {}
func mergeNestedArtifactRefMapStrict() {}
`

const dagSessionFixture = `
InputCheckpointID
NewCheckpoint
MemoryProposalPolicy
recordNodeFailure
enforceRequiredSandboxResult
required sandbox result rejected
res.Backend != types.BackendSandbox
res.Degraded
Success:              success
blocked by failed dependency
result.NodeCheckpoints[node.ID] = res.CheckpointID
SetNodeRunLedger
RunID:               runCtx.runID
record.RunID = runCtx.runID
e.recordNodeRun(ctx,
NodeRuns:            make(map[string]NodeRunRecord)
nodeBuildFailureRunRecord(node, err)
nodeNoWorkerRunRecord(node, spec)
result.NodeRuns[node.ID] = record
result.NodeRuns[node.ID] = finalRecord
NodeArtifactRefs
ArtifactRefs:         artifact.CloneRefs
recordRunArtifacts
SetWorkspaceSnapshotBackend
workspaceSnapshotBackend().Capture
workspaceSnapshotBackend().Restore
if spec.Backend == ""
capable, declaresBackend := w.(BackendCapableWorker)
if !declaresBackend
continue
capable.SupportsBackend(spec.Backend)
`

const workerSandboxFixture = `
UploadWorkspace
DownloadWorkspace
RequireSandbox
FallbackReason
required sandbox harness unavailable
sandbox worker harness unavailable
no-harness sandbox execution disabled
acquireSandboxMCPRuntime
sandboxSessionMCPProcessLauncher
requiredMCPRuntimeError(launch.MCPServers
downloaded, downloadErr := downloadWorkspace(res)
errors.Join(err, downloadErr)
sandboxExitCodeFromError(err)
"exit status "
"exit "
return -1
func sandboxCommandWorkDir
sandboxCommandWorkDir(workDir)
"/workspace"
"/workspace/"
escapes sandbox workspace
context.WithTimeout(ctx, launch.Timeout)
defer cancel()
find %s -mindepth 1 -delete
tar -xzf
h.Destroy()
fillWarmPool()
no sandbox reused across tasks
`

const workerSandboxMissingFallbackFixture = `
UploadWorkspace
DownloadWorkspace
RequireSandbox
FallbackReason
acquireSandboxMCPRuntime
sandboxSessionMCPProcessLauncher
find %s -mindepth 1 -delete
tar -xzf
h.Destroy()
fillWarmPool()
no sandbox reused across tasks
`

const sessionPersistenceFixture = `
type SessionStoreBackend interface
type FileSessionStoreBackend
EnablePersistenceBackend
NewDurableStore
EnablePersistence
LastPersistenceError
`

const sessionStoreFixture = `
autosave()
`

const sessionQueryFixture = `
type PersistedState
saveToBackend
applyPersistedState
`

const sessionWorkspaceSnapshotFixture = `
type WorkspaceSnapshotBackend interface
type FileWorkspaceSnapshotBackend
Capture
Restore
`

const hubWiringFixture = `
selectMCPManager
NewSandboxProcessMCPManager
RosterController *WorkerRosterController
RegistrationController *WorkerRegistrationController
StartWorkerRosterController
StartWorkerDiscovery
NewFileWorkerRosterController
NewFileWorkerRegistrationController
NewWorkerLifecycleController
NewWorkerLifecycleController(pool, registry)
cfg.WorkerRoster
cfg.WorkerRegistry
registrationController != nil
cfg.Session.Path
session.NewDurableStore
cfg.RunLedger.Path
NewFileNodeRunLedger
hub.SetNodeRunLedger
`

const artifactStoreFixture = `
type StoreBackend interface {
	Discover(rootDir, namespace string)
}
type LocalStoreBackend struct{}
func NormalizeLegacyAndRefs() {}
`

const workerLaunchContractFixture = `
type LaunchContract struct {
	ArtifactStore        artifact.StoreBackend
}
`

const typesFixture = `
type SkillBinding struct {
	Required bool
}
`

const workerCapabilityMaterializationFixture = `
type MaterializedCapabilities struct {}
func materializeCapabilities() {
	resolveSkillContexts()
	ensureDeclaredSkillContexts()
}
func resolveSkillContexts() {}
func ensureDeclaredSkillContexts() {}
func requiredSkillError() {
	fmt.Errorf("required skill unavailable")
}
func requiredSkillFailureResult() {}
`

const workerArtifactsFixture = `
func discoverArtifactRefs() {
	store.Discover(launch.ArtifactDir, launch.ArtifactNamespace)
}
`

const workerGoroutineFixture = `
goroutine harness execution failed
goroutine worker harness unavailable
no-harness goroutine execution disabled
SessionID:            spec.InputSessionID
WorkspaceSnapshotRef: spec.WorkspaceSnapshotRef
attachDiscoveredArtifacts(
`

const workerPoolFixture = `
acquireMCPRuntime
session.Tools()
requiredMCPRuntimeError(spec.MCPServers
ArtifactStore   artifact.StoreBackend
artifact.NewLocalStoreBackend()
materializeCapabilities(spec
requiredSkillError(materialized.Skills
requiredSkillFailureResult
bindLaunchContractWithMaterializedCapabilities
func workerBackendSupport() {
	if backend == "" {
		return true, true
	}
	worker.(orchestrator.BackendCapableWorker)
	return false, false
}
func pickWorker() {
	selectedSupports && (selectedDeclares || spec.Backend == "")
	declared && supported
}
func (p *Pool) UpdateWorkers(workers []orchestrator.Worker) {
	workers = normalizeWorkers(workers)
	p.mu.Lock()
	p.workers = workers
	p.lb = newLoadBalancer(p.strategy, workers)
	if counter.Load() == 0 {}
}
func (p *Pool) Workers() []orchestrator.Worker {
	return append([]orchestrator.Worker(nil), p.workers...)
}
func (p *Pool) workerInFlightCounter() {}
func normalizeWorkers() {
	seen := make(map[string]struct{})
}
`

const workerBackendSelectionTestFixture = `
type backendBlindPoolTestWorker struct{}
func TestPoolDispatchDoesNotUseBackendBlindWorkerForExplicitBackend(t *testing.T) {}
func TestPoolUpdateWorkersRebuildsDispatchRoster(t *testing.T) {}
func TestPoolUpdateWorkersNormalizesRosterAndPreservesBusyCounters(t *testing.T) {}
`

const workerFleetSnapshotFixture = `
type FleetSnapshot struct {
	PoolSize int
	QueueDepth int64
	TotalDispatched int64
	Workers []WorkerSnapshot
}
type WorkerSnapshot struct {
	Backends []string
	BackendBlind bool
	SupportsSandbox bool
	SupportsGoroutine bool
}
func (p *Pool) FleetSnapshot() FleetSnapshot {
	p.InFlight()
	p.Workers()
	workerSnapshot.Backends
}
`

const workerFleetSnapshotTestFixture = `
func TestPoolFleetSnapshotReportsWorkerBackendsAndMetrics(t *testing.T) {}
func TestPoolWorkersReturnsCopy(t *testing.T) {}
`

const workerRosterControllerFixture = `
type WorkerRosterController struct {}
func NewFileWorkerRosterController() {}
func (c *WorkerRosterController) Refresh() {
	json.Unmarshal(data, &doc)
	c.lifecycle.Apply(ctx, doc.Workers)
	lastHash
	Kind: "error"
	Kind: "applied"
	worker_retired
}
`

const workerRosterControllerTestFixture = `
func TestWorkerRosterControllerAppliesFileRoster(t *testing.T) {}
func TestWorkerRosterControllerRejectsBadRosterWithoutClearingExistingWorkers(t *testing.T) {}
func TestWorkerRosterControllerDrainsPendingRetirementsForUnchangedRoster(t *testing.T) {}
`

const workerRegistrationControllerFixture = `
type WorkerRegistrationController struct {}
func NewFileWorkerRegistrationController() {}
func (c *WorkerRegistrationController) Refresh() {
	json.Unmarshal(data, &doc)
	registrationIsExpired()
	time.Parse(time.RFC3339, registration.LastHeartbeat)
	c.lifecycle.ApplyDiscovered(ctx, desired)
	c.lifecycle.DrainRetired(ctx)
	lastDesired
}
`

const workerRegistrationControllerTestFixture = `
func TestWorkerRegistrationControllerAppliesLiveRegistrations(t *testing.T) {}
func TestWorkerRegistrationControllerExpiresStaleRegistrations(t *testing.T) {}
func TestWorkerRegistrationControllerRejectsBadRegistryWithoutClearingPool(t *testing.T) {}
`

const workerLifecycleControllerFixture = `
type WorkerLifecycleController struct {}
type WorkerBuilder interface {
	BuildWorkers(settings []config.WorkerSettings)
}
func NewWorkerLifecycleController() {}
func (c *WorkerLifecycleController) Apply(ctx context.Context, settings []config.WorkerSettings) {
	c.registry.BuildWorkers(settings)
	c.pool.UpdateWorkers(desired)
	drainAndDestroy()
	retire_pending
	destroyWorker()
}
func (c *WorkerLifecycleController) drainAndDestroy() {}
func (c *WorkerLifecycleController) destroyWorker() {}
`

const workerLifecycleControllerTestFixture = `
func TestWorkerLifecycleControllerAppliesRosterAndDestroysRetiredWorkers(t *testing.T) {}
func TestWorkerLifecycleControllerBadRosterDoesNotChangePool(t *testing.T) {}
func TestWorkerLifecycleControllerRetirePendingWhenWorkerIsBusy(t *testing.T) {}
func TestWorkerLifecycleControllerRetriesPendingRetirementsOnNextApply(t *testing.T) {}
func TestWorkerLifecycleControllerKeepsActiveWorkerForSameName(t *testing.T) {}
func TestWorkerLifecycleControllerRejectsNameReuseWhileRetirementPending(t *testing.T) {}
`

const dagWorkerSelectionTestFixture = `
type legacyBackendBlindWorker struct{}
func TestDAGEnginePickWorkerDoesNotUseBackendBlindWorkerForExplicitBackend(t *testing.T) {}
`

const workerMCPManagerFixture = `
type MCPManager interface
UnconfiguredMCPManager
Tools() []tools.Tool
func requiredMCPRuntimeError() {
	binding.Required
}
func requiredMCPFailureResult() {}
`

const testHarnessFixture = `
type TestHarness struct{}
func (h *TestHarness) Run() {
	buildResult := runHarnessCommand(ctx, runner, "go build ./...", env.Workspace)
	vetResult := runHarnessCommand(ctx, runner, "go vet ./...", env.Workspace)
	testResult := runHarnessCommand(ctx, runner, "go test ./...", env.Workspace)
	if buildResult.ExitCode != 0 || vetResult.ExitCode != 0 || testResult.ExitCode != 0 {
		fmt.Errorf("test harness failed: build=%d vet=%d test=%d")
	}
}
func runHarnessCommand() {
	result, err := runner.Run(ctx, command, workDir)
	result.ExitCode = -1
}
`

const workerRegistryTesterFixture = `
func ResolveHarness() {
	case "tester":
		return harness.NewTestHarness(client)
}
func CapabilitiesFor() {
	return harness.Capabilities{ReadFS: true, ExecuteCommands: true}
}
`

const softwareWatchTesterFixture = `
nodes:
  - id: test_watcher
    task:
      agent:
        role: "tester"
`

const orchestratorRunResultFixture = `
RunID
NodeRuns             map[string]NodeRunRecord
NodeArtifactRefs
type NodeRunRecord struct {
	RunID                string
	WorkerName string
	InputCheckpointID string
	OutputCheckpointID string
	Recovered bool
	Degraded bool
}
`

const orchestratorNodeRunFixture = `
func nodeLaunchRunRecord() {}
func finishNodeRunRecord() {}
func nodeBuildFailureRunRecord() {}
func nodeNoWorkerRunRecord() {}
`

const orchestratorNodeRunLedgerFixture = `
type NodeRunLedger interface {
	RecordNodeRun(ctx context.Context, record NodeRunRecord) error
	ListNodeRuns(ctx context.Context, runID string) ([]NodeRunRecord, error)
}
type FileNodeRunLedger struct{}
func (l *FileNodeRunLedger) RecordNodeRun(ctx context.Context, record NodeRunRecord) error { return nil }
func (l *FileNodeRunLedger) ListNodeRuns(ctx context.Context, runID string) ([]NodeRunRecord, error) { return nil, nil }
`

const orchestratorHubFixture = `
func (h *Hub) SetNodeRunLedger(ledger NodeRunLedger) {}
`

const workOrderStoreFixture = `
type WorkOrder struct {
	Timeline []string
	RunID string
	NodeRuns             map[string]orchestrator.NodeRunRecord
	ArtifactRefs string
	NodeArtifactRefs string
}
func NotificationsSince() {}
func LatestNotifications() {}
func cloneNodeRuns() {}
`

const workOrderRunnerFixture = `
task.RunID = result.RunID
task.NodeRuns = result.NodeRuns
RunID:               pipeResult.RunID
NodeRuns:            pipeResult.NodeRuns
task.ArtifactRefs = result.ArtifactRefs
task.NodeArtifactRefs = result.NodeArtifactRefs
`

const workOrderAnswersFixture = `
run_id: %s
func renderNodeRun() {
	print("sandbox_required=true")
	print("recovered=")
}
`

const workOrderMailboxFixture = `
func render() {
	print("node_runs: %d recorded")
}
`

const cliOutputFixture = `
"run_id"
"node_runs"
`

const configFixture = `
SESSION_STORE_PATH
NodeRunLedgerSettings
NODE_RUN_LEDGER_PATH
type WorkerRosterSettings struct {}
WORKER_ROSTER_PATH
WORKER_ROSTER_POLL
type WorkerRegistrySettings struct {}
WORKER_REGISTRY_PATH
WORKER_REGISTRY_POLL
WORKER_REGISTRY_TTL
`

const configTestFixture = `
WORKER_REGISTRY_PATH
`

const receptionistDaemonFixture = `
func runReceptionistDaemon() {
	startNotificationOutbox(ctx, store, opts)
	startNotificationWebhook(ctx, store, opts)
	startWorkOrderStatusFile(ctx, store, pool, opts)
}
func startNotificationOutbox() {
	NewJSONLNotificationTransport(opts.OutboxPath)
}
func startNotificationWebhook() {
	NewWebhookNotificationTransport(opts.WebhookURL, nil)
}
func flushNotificationDispatcher() {
	print("[daemon] %s error")
	return
}
func startWorkOrderStatusFile() {
	writeWorkOrderStatusFile(store, pool, opts.StatusPath)
}
func writeWorkOrderStatusFile() {
	receptionistpolicy.WriteWorkOrderStatusFileWithObservations(path, store.Snapshot(), time.Now(), workerFleetStatus(pool), workerLaunchStatusesFromEnv())
}
func workerFleetStatus(pool *worker.Pool) {
	snapshot := pool.FleetSnapshot()
	WorkOrderWorkerFleet
	WorkOrderWorkerStatus
	string(backend)
}
`

const receptionistLaunchStatusFixture = `
func workerLaunchStatusesFromEnv() {
	os.Getenv("WORKER_LAUNCH_STATUS_PATH")
	worker.NewWorkerLaunchStatusStore(path).LoadEntries(context.Background())
}
`

const mainNotificationFlagsFixture = `
workOrderWebhook
--work-order-webhook
workOrderWebhookCursor
WebhookURL:
WebhookCursorPath:
workOrderStatus
--work-order-status-file
StatusPath:
StatusPoll:
wired.StartWorkerRosterController(ctx)
`

const hubWiringTestFixture = `
func TestWireHubAndPoolCreatesWorkerRosterControllerWhenConfigured(t *testing.T) {}
func TestWireHubAndPoolPrefersWorkerRegistrationControllerWhenConfigured(t *testing.T) {}
`

const workOrderNotificationTransportFixture = `
type WorkOrderNotificationTransport interface{}
type WorkOrderNotificationDispatcher struct{}
func NewWorkOrderNotificationDispatcher() {}
func Flush() {
	d.store.NotificationsSince(afterSequence, limit)
	d.transport.Deliver(ctx, records)
	writeNotificationCursor(d.cursorPath, last.Sequence)
}
type JSONLNotificationTransport struct{}
type WebhookNotificationTransport struct{}
type WorkOrderNotificationWebhookPayload struct{}
func post() {
	http.MethodPost
	resp.StatusCode < 200 || resp.StatusCode >= 300
}
`

const workOrderOutboxFixture = `
func Flush() {
	NewWorkOrderNotificationDispatcher()
	NewJSONLNotificationTransport(o.outboxPath)
}
`

const workOrderStatusFixture = `
type WorkOrderStatus struct {
	LatestEventSequence int64
	ActiveTasks []WorkOrderStatusTask
	LatestEvents []WorkOrderStatusEvent
	WorkerFleet *WorkOrderWorkerFleet
	WorkerLaunches []WorkOrderLaunchStatus
}
type WorkOrderStatusTask struct {
	NodeRunCount int
	NodeCheckpointCount int
	LastEventSequence int64
	LastHeartbeat time.Time
}
type WorkOrderStatusEvent struct {}
type WorkOrderWorkerFleet struct {}
type WorkOrderWorkerStatus struct {}
func BuildWorkOrderStatus() {
	BuildWorkOrderStatusWithFleet()
	BuildWorkOrderStatusWithObservations()
	summarizeStatusTask()
	summarizeStatusEvents()
	latestStatusEvents(events, 20)
	cloneWorkerFleet(fleet)
	cloneWorkerLaunchStatuses(launches)
}
func BuildWorkOrderStatusWithFleet() {}
func BuildWorkOrderStatusWithObservations() {}
func WriteWorkOrderStatusFile() {}
func WriteWorkOrderStatusFileWithFleet() {}
func WriteWorkOrderStatusFileWithObservations() {}
func TestBuildWorkOrderStatusWithFleetIncludesWorkerObservation(t *testing.T) {}
`

const workOrderLaunchStatusFixture = `
type WorkOrderLaunchStatus struct {}
func cloneWorkerLaunchStatuses() {}
`

const receptionistStatusFileTestFixture = `
func TestReceptionistStatusFileIncludesWorkerFleetSnapshot(t *testing.T) {}
`

func TestRunRepositoryReportsPassesForFourLayerBoundaries(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "cmd/hub/receptionist.go", receptionistDaemonFixture)
	writeFixture(t, root, "cmd/hub/receptionist_launch_status.go", receptionistLaunchStatusFixture)
	writeFixture(t, root, "cmd/hub/receptionist_test.go", receptionistStatusFileTestFixture)
	writeFixture(t, root, "cmd/hub/main.go", mainNotificationFlagsFixture)
	writeFixture(t, root, "internal/receptionist/policy.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_runner.go", workOrderRunnerFixture)
	writeFixture(t, root, "internal/receptionist/work_order_daemon.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_supervisor.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_timeline.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_notifications.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_outbox.go", workOrderOutboxFixture)
	writeFixture(t, root, "internal/receptionist/work_order_notification_transport.go", workOrderNotificationTransportFixture)
	writeFixture(t, root, "internal/receptionist/work_order_status.go", workOrderStatusFixture)
	writeFixture(t, root, "internal/receptionist/work_order_launch_status.go", workOrderLaunchStatusFixture)
	writeFixture(t, root, "internal/receptionist/work_order_status_test.go", workOrderStatusFixture)
	writeFixture(t, root, "internal/receptionist/work_order_store.go", workOrderStoreFixture)
	writeFixture(t, root, "internal/receptionist/work_order_answers.go", workOrderAnswersFixture)
	writeFixture(t, root, "internal/receptionist/work_order_mailbox.go", workOrderMailboxFixture)
	writeFixture(t, root, "internal/orchestrator/dag_engine.go", dagSessionFixture)
	writeFixture(t, root, "internal/orchestrator/orchestrator.go", orchestratorRunResultFixture)
	writeFixture(t, root, "internal/orchestrator/node_run.go", orchestratorNodeRunFixture)
	writeFixture(t, root, "internal/orchestrator/node_run_ledger.go", orchestratorNodeRunLedgerFixture)
	writeFixture(t, root, "internal/orchestrator/hub.go", orchestratorHubFixture)
	writeFixture(t, root, "internal/pipeline/pipeline.go", pipelineStageDAGFixture)
	writeFixture(t, root, "internal/session/checkpoint.go", "Artifacts ArtifactRefs MemoryProposals Backend")
	writeFixture(t, root, "internal/session/persistence.go", sessionPersistenceFixture)
	writeFixture(t, root, "internal/session/query.go", sessionQueryFixture)
	writeFixture(t, root, "internal/session/workspace_snapshot_backend.go", sessionWorkspaceSnapshotFixture)
	writeFixture(t, root, "internal/session/session.go", sessionStoreFixture)
	writeFixture(t, root, "internal/types/types.go", typesFixture)
	writeFixture(t, root, "internal/artifact/store.go", artifactStoreFixture)
	writeFixture(t, root, "internal/worker/launch_contract.go", workerLaunchContractFixture)
	writeFixture(t, root, "internal/worker/capability_materialization.go", workerCapabilityMaterializationFixture)
	writeFixture(t, root, "internal/worker/artifacts.go", workerArtifactsFixture)
	writeFixture(t, root, "internal/worker/sandbox.go", workerSandboxFixture)
	writeFixture(t, root, "internal/worker/goroutine.go", workerGoroutineFixture)
	writeFixture(t, root, "internal/worker/sandbox_mcp_process.go", "func (h *SandboxHandle) StartStdioMCPProcess\nmkfifo")
	writeFixture(t, root, "internal/worker/mcp_manager.go", workerMCPManagerFixture)
	writeFixture(t, root, "internal/worker/mcp_stdio_client.go", "tools/list\ntools/call")
	writeFixture(t, root, "internal/worker/mcp_process_manager.go", "type MCPProcessLauncher interface\ntype SandboxProcessMCPManager struct")
	writeFixture(t, root, "internal/worker/registry.go", workerRegistryTesterFixture)
	writeFixture(t, root, "internal/worker/hub_wiring.go", hubWiringFixture)
	writeFixture(t, root, "internal/worker/hub_wiring_test.go", hubWiringTestFixture)
	writeFixture(t, root, "config/config.go", configFixture)
	writeFixture(t, root, "config/config_test.go", configTestFixture)
	writeFixture(t, root, "internal/worker/pool.go", workerPoolFixture)
	writeFixture(t, root, "internal/worker/fleet_snapshot.go", workerFleetSnapshotFixture)
	writeFixture(t, root, "internal/worker/fleet_snapshot_test.go", workerFleetSnapshotTestFixture)
	writeFixture(t, root, "internal/worker/roster_controller.go", workerRosterControllerFixture)
	writeFixture(t, root, "internal/worker/roster_controller_test.go", workerRosterControllerTestFixture)
	writeFixture(t, root, "internal/worker/registration_controller.go", workerRegistrationControllerFixture)
	writeFixture(t, root, "internal/worker/registration_controller_test.go", workerRegistrationControllerTestFixture)
	writeFixture(t, root, "internal/worker/lifecycle_controller.go", workerLifecycleControllerFixture)
	writeFixture(t, root, "internal/worker/lifecycle_controller_test.go", workerLifecycleControllerTestFixture)
	writeFixture(t, root, "internal/worker/pool_backend_selection_test.go", workerBackendSelectionTestFixture)
	writeFixture(t, root, "internal/orchestrator/worker_selection_test.go", dagWorkerSelectionTestFixture)
	writeFixture(t, root, "internal/harness/harness_impls.go", testHarnessFixture)
	writeFixture(t, root, "internal/harness/prompt_context.go", "MCP Runtime Context\nnever exposes commands")
	writeFixture(t, root, "internal/coordinator/memory_review.go", "ReviewMemoryProposals")
	writeFixture(t, root, "cmd/hub/output.go", cliOutputFixture)
	writeFixture(t, root, "pipelines/software-watch-feature.yaml", softwareWatchTesterFixture)

	report := RunRepository(root)
	if report.OverallRisk != "Low" {
		t.Fatalf("expected low risk report, got %#v", report)
	}
	for _, finding := range report.Findings {
		if finding.Status != "pass" {
			t.Fatalf("expected all findings to pass, got %#v", report.Findings)
		}
	}
	md := RenderMarkdown(report)
	if md == "" || !strings.Contains(md, "Four-Layer Decoupling Audit") {
		t.Fatalf("expected rendered markdown audit, got %q", md)
	}
}

func TestRunRepositoryFlagsMissingNodeRunLedgerPropagation(t *testing.T) {
	root := t.TempDir()
	writePassingAuditFixtures(t, root)
	writeFixture(t, root, "internal/receptionist/work_order_runner.go", strings.Replace(workOrderRunnerFixture, "task.NodeRuns = result.NodeRuns\n", "", 1))

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Node Run Ledger" && finding.Status == "risk" && finding.Risk == "Medium" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing node run propagation to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMissingNodeRunLedgerSeam(t *testing.T) {
	root := t.TempDir()
	writePassingAuditFixtures(t, root)
	writeFixture(t, root, "internal/orchestrator/node_run_ledger.go", "package orchestrator\n")

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Node Run Ledger" && finding.Status == "risk" && finding.Risk == "Medium" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing node run ledger seam to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMissingArtifactStoreBoundary(t *testing.T) {
	root := t.TempDir()
	writePassingAuditFixtures(t, root)
	writeFixture(t, root, "internal/artifact/store.go", "package artifact\n")

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Artifact Store Boundary" && finding.Status == "risk" && finding.Risk == "Medium" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing artifact store boundary to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMissingCapabilityMaterialization(t *testing.T) {
	root := t.TempDir()
	writePassingAuditFixtures(t, root)
	writeFixture(t, root, "internal/worker/capability_materialization.go", "package worker\n")

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Capability Materialization" && finding.Status == "risk" && finding.Risk == "Medium" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing capability materialization to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMissingNotificationTransport(t *testing.T) {
	root := t.TempDir()
	writePassingAuditFixtures(t, root)
	writeFixture(t, root, "internal/receptionist/work_order_notification_transport.go", "package receptionist\n")

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Notification Transport" && finding.Status == "risk" && finding.Risk == "Medium" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing notification transport seam to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsNotificationTransportOwnershipLeak(t *testing.T) {
	root := t.TempDir()
	writePassingAuditFixtures(t, root)
	writeFixture(t, root, "internal/worker/notification.go", "package worker\nvar _ WorkOrderNotificationDispatcher\n")

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Notification Transport" && finding.Status == "risk" && finding.Risk == "Medium" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected notification transport ownership leak to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMissingWorkOrderStatusSurface(t *testing.T) {
	root := t.TempDir()
	writePassingAuditFixtures(t, root)
	writeFixture(t, root, "internal/receptionist/work_order_status.go", strings.Replace(workOrderStatusFixture, "ActiveTasks []WorkOrderStatusTask\n", "", 1))

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Work Order Status Surface" && finding.Status == "risk" && finding.Risk == "Medium" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing status surface to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsWorkOrderStatusOwnershipLeak(t *testing.T) {
	root := t.TempDir()
	writePassingAuditFixtures(t, root)
	writeFixture(t, root, "internal/worker/status.go", "package worker\nvar _ WorkOrderStatus\n")

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Work Order Status Surface" && finding.Status == "risk" && finding.Risk == "Medium" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected status surface ownership leak to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMissingWorkerBackendCapabilityGuard(t *testing.T) {
	root := t.TempDir()
	writePassingAuditFixtures(t, root)
	writeFixture(t, root, "internal/worker/pool_backend_selection_test.go", "package worker\n")

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Worker Backend Capability" && finding.Status == "risk" && finding.Risk == "Medium" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing worker backend capability guard to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsBackendBlindDAGFallback(t *testing.T) {
	root := t.TempDir()
	writePassingAuditFixtures(t, root)
	withoutDeclareSkip := strings.Replace(dagSessionFixture, "if !declaresBackend\ncontinue\n", "", 1)
	writeFixture(t, root, "internal/orchestrator/dag_engine.go", withoutDeclareSkip)

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Worker Backend Capability" && finding.Status == "risk" && finding.Risk == "Medium" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected backend-blind DAG fallback to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMissingWorkerFleetObservability(t *testing.T) {
	root := t.TempDir()
	writePassingAuditFixtures(t, root)
	writeFixture(t, root, "internal/worker/fleet_snapshot.go", "package worker\n")

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Worker Fleet Observability" && finding.Status == "risk" && finding.Risk == "Medium" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing worker fleet observability to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMissingWorkerRosterUpdateSeam(t *testing.T) {
	root := t.TempDir()
	writePassingAuditFixtures(t, root)
	writeFixture(t, root, "internal/worker/pool.go", strings.Replace(workerPoolFixture, "func (p *Pool) UpdateWorkers(workers []orchestrator.Worker) {\n", "", 1))

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Worker Roster Update Seam" && finding.Status == "risk" && finding.Risk == "Medium" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing worker roster update seam to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsWorkerRosterUpdateOwnershipLeak(t *testing.T) {
	root := t.TempDir()
	writePassingAuditFixtures(t, root)
	writeFixture(t, root, "internal/coordinator/roster.go", "package coordinator\nfunc leak() { pool.UpdateWorkers(nil) }\n")

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Worker Roster Update Seam" && finding.Status == "risk" && finding.Risk == "Medium" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected worker roster update ownership leak to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMissingWorkerRosterController(t *testing.T) {
	root := t.TempDir()
	writePassingAuditFixtures(t, root)
	writeFixture(t, root, "internal/worker/roster_controller.go", "package worker\n")

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Worker Roster Controller" && finding.Status == "risk" && finding.Risk == "Medium" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing worker roster controller to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMissingWorkerLifecycleController(t *testing.T) {
	root := t.TempDir()
	writePassingAuditFixtures(t, root)
	writeFixture(t, root, "internal/worker/lifecycle_controller.go", "package worker\n")

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Worker Lifecycle Controller" && finding.Status == "risk" && finding.Risk == "Medium" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing worker lifecycle controller to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMissingWorkerRegistrationController(t *testing.T) {
	root := t.TempDir()
	writePassingAuditFixtures(t, root)
	writeFixture(t, root, "internal/worker/registration_controller.go", "package worker\n")

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Worker Registration Controller" && finding.Status == "risk" && finding.Risk == "Medium" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing worker registration controller to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMissingTestHarnessGate(t *testing.T) {
	root := t.TempDir()
	writePassingAuditFixtures(t, root)
	writeFixture(t, root, "internal/harness/harness_impls.go", strings.Replace(testHarnessFixture, `runHarnessCommand(ctx, runner, "go test ./...", env.Workspace)`, "", 1))

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Test Harness Gate" && finding.Status == "risk" && finding.Risk == "High" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing test harness gate to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsWorkerMemoryWrites(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "cmd/hub/receptionist.go", "package main\nfunc main() {}\n")
	writeFixture(t, root, "internal/receptionist/policy.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_runner.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_daemon.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_supervisor.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_timeline.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_notifications.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_outbox.go", workOrderOutboxFixture)
	writeFixture(t, root, "internal/receptionist/work_order_status.go", workOrderStatusFixture)
	writeFixture(t, root, "internal/receptionist/work_order_store.go", "type WorkOrder struct { Timeline []string }\nfunc NotificationsSince() {}\n")
	writeFixture(t, root, "internal/orchestrator/dag_engine.go", dagSessionFixture)
	writeFixture(t, root, "internal/pipeline/pipeline.go", pipelineStageDAGFixture)
	writeFixture(t, root, "internal/session/checkpoint.go", "Artifacts MemoryProposals")
	writeFixture(t, root, "internal/worker/sandbox.go", workerSandboxFixture+"\nstore.Upsert(\"bad\", \"write\")")
	writeFixture(t, root, "internal/worker/goroutine.go", workerGoroutineFixture)
	writeFixture(t, root, "internal/worker/sandbox_mcp_process.go", "func (h *SandboxHandle) StartStdioMCPProcess\nmkfifo")
	writeFixture(t, root, "internal/worker/mcp_manager.go", workerMCPManagerFixture)
	writeFixture(t, root, "internal/worker/mcp_stdio_client.go", "tools/list\ntools/call")
	writeFixture(t, root, "internal/worker/mcp_process_manager.go", "type MCPProcessLauncher interface\ntype SandboxProcessMCPManager struct")
	writeFixture(t, root, "internal/worker/hub_wiring.go", "selectMCPManager\nNewSandboxProcessMCPManager")
	writeFixture(t, root, "internal/worker/pool.go", "acquireMCPRuntime\nsession.Tools()")
	writeFixture(t, root, "internal/harness/prompt_context.go", "MCP Runtime Context\nnever exposes commands")
	writeFixture(t, root, "internal/coordinator/memory_review.go", "ReviewMemoryProposals")

	report := RunRepository(root)
	if report.OverallRisk != "High" {
		t.Fatalf("expected high risk when worker writes memory, got %#v", report)
	}
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Memory Governance" && finding.Status == "risk" && finding.Risk == "High" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected high-risk memory governance finding, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsReceptionistDirectExecution(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "cmd/hub/receptionist.go", "package main\nfunc run() { pipeline.NewEngine(nil, nil, nil) }\n")
	writeFixture(t, root, "internal/receptionist/policy.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_runner.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_daemon.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_supervisor.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_timeline.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_notifications.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_outbox.go", workOrderOutboxFixture)
	writeFixture(t, root, "internal/receptionist/work_order_status.go", workOrderStatusFixture)
	writeFixture(t, root, "internal/receptionist/work_order_status_test.go", workOrderStatusFixture)
	writeFixture(t, root, "internal/receptionist/work_order_store.go", "type WorkOrder struct { Timeline []string }\nfunc NotificationsSince() {}\n")
	writeFixture(t, root, "internal/orchestrator/dag_engine.go", dagSessionFixture)
	writeFixture(t, root, "internal/pipeline/pipeline.go", pipelineStageDAGFixture)
	writeFixture(t, root, "internal/session/checkpoint.go", "Artifacts MemoryProposals")
	writeFixture(t, root, "internal/worker/sandbox.go", workerSandboxFixture)
	writeFixture(t, root, "internal/worker/goroutine.go", workerGoroutineFixture)
	writeFixture(t, root, "internal/worker/sandbox_mcp_process.go", "func (h *SandboxHandle) StartStdioMCPProcess\nmkfifo")
	writeFixture(t, root, "internal/worker/mcp_manager.go", workerMCPManagerFixture)
	writeFixture(t, root, "internal/worker/mcp_stdio_client.go", "tools/list\ntools/call")
	writeFixture(t, root, "internal/worker/mcp_process_manager.go", "type MCPProcessLauncher interface\ntype SandboxProcessMCPManager struct")
	writeFixture(t, root, "internal/worker/hub_wiring.go", "selectMCPManager\nNewSandboxProcessMCPManager")
	writeFixture(t, root, "internal/worker/pool.go", "acquireMCPRuntime\nsession.Tools()")
	writeFixture(t, root, "internal/harness/prompt_context.go", "MCP Runtime Context\nnever exposes commands")
	writeFixture(t, root, "internal/coordinator/memory_review.go", "ReviewMemoryProposals")

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Receptionist / Coordinator" && finding.Status == "risk" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected receptionist direct execution to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMCPBoundaryOwnershipLeak(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "cmd/hub/receptionist.go", "package main\nfunc main() {}\n")
	writeFixture(t, root, "internal/receptionist/policy.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_runner.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_daemon.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_supervisor.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_timeline.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_notifications.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_outbox.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_status.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_store.go", "type WorkOrder struct { Timeline []string }\nfunc NotificationsSince() {}\n")
	writeFixture(t, root, "internal/orchestrator/dag_engine.go", dagSessionFixture)
	writeFixture(t, root, "internal/pipeline/pipeline.go", pipelineStageDAGFixture)
	writeFixture(t, root, "internal/session/checkpoint.go", "Artifacts MemoryProposals")
	writeFixture(t, root, "internal/worker/sandbox.go", workerSandboxFixture)
	writeFixture(t, root, "internal/worker/goroutine.go", workerGoroutineFixture)
	writeFixture(t, root, "internal/worker/sandbox_mcp_process.go", "func (h *SandboxHandle) StartStdioMCPProcess\nmkfifo")
	writeFixture(t, root, "internal/worker/mcp_manager.go", workerMCPManagerFixture)
	writeFixture(t, root, "internal/worker/mcp_stdio_client.go", "tools/list\ntools/call")
	writeFixture(t, root, "internal/worker/mcp_process_manager.go", "type MCPProcessLauncher interface\ntype SandboxProcessMCPManager struct")
	writeFixture(t, root, "internal/worker/hub_wiring.go", "selectMCPManager\nNewSandboxProcessMCPManager")
	writeFixture(t, root, "internal/worker/pool.go", "acquireMCPRuntime\nsession.Tools()")
	writeFixture(t, root, "internal/harness/prompt_context.go", "MCP Runtime Context\nnever exposes commands")
	writeFixture(t, root, "internal/coordinator/memory_review.go", "ReviewMemoryProposals")
	writeFixture(t, root, "internal/coordinator/mcp.go", "package coordinator\nvar _ MCPManager\n")

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "MCP Runtime Boundary" && finding.Status == "risk" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected MCP boundary leak to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMissingRequiredMCPFailClosedGuards(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(t *testing.T, root string)
	}{
		{
			name: "missing helper required check",
			mutate: func(t *testing.T, root string) {
				t.Helper()
				writeFixture(t, root, "internal/worker/mcp_manager.go", strings.Replace(workerMCPManagerFixture, "binding.Required\n", "", 1))
			},
		},
		{
			name: "missing pool path guard",
			mutate: func(t *testing.T, root string) {
				t.Helper()
				writeFixture(t, root, "internal/worker/pool.go", strings.Replace(workerPoolFixture, "requiredMCPRuntimeError(spec.MCPServers\n", "", 1))
			},
		},
		{
			name: "missing sandbox path guard",
			mutate: func(t *testing.T, root string) {
				t.Helper()
				writeFixture(t, root, "internal/worker/sandbox.go", strings.Replace(workerSandboxFixture, "requiredMCPRuntimeError(launch.MCPServers\n", "", 1))
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			writePassingAuditFixtures(t, root)
			tt.mutate(t, root)

			report := RunRepository(root)
			found := false
			for _, finding := range report.Findings {
				if finding.Layer == "MCP Runtime Boundary" && finding.Status == "risk" && finding.Risk == "Medium" {
					found = true
				}
			}
			if !found {
				t.Fatalf("expected missing required MCP guard to be flagged, got %#v", report.Findings)
			}
		})
	}
}

func TestRunRepositoryFlagsMissingWorkerFallbackLineageGuardrails(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "cmd/hub/receptionist.go", "package main\nfunc main() {}\n")
	writeFixture(t, root, "internal/receptionist/policy.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_runner.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_daemon.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_supervisor.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_timeline.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_notifications.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_outbox.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_status.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_store.go", "type WorkOrder struct { Timeline []string }\nfunc NotificationsSince() {}\n")
	writeFixture(t, root, "internal/orchestrator/dag_engine.go", dagSessionFixture)
	writeFixture(t, root, "internal/pipeline/pipeline.go", pipelineStageDAGFixture)
	writeFixture(t, root, "internal/session/checkpoint.go", "Artifacts MemoryProposals")
	writeFixture(t, root, "internal/worker/sandbox.go", workerSandboxMissingFallbackFixture)
	writeFixture(t, root, "internal/worker/goroutine.go", strings.Replace(workerGoroutineFixture, "no-harness goroutine execution disabled\n", "", 1))
	writeFixture(t, root, "internal/worker/sandbox_mcp_process.go", "func (h *SandboxHandle) StartStdioMCPProcess\nmkfifo")
	writeFixture(t, root, "internal/worker/mcp_manager.go", workerMCPManagerFixture)
	writeFixture(t, root, "internal/worker/mcp_stdio_client.go", "tools/list\ntools/call")
	writeFixture(t, root, "internal/worker/mcp_process_manager.go", "type MCPProcessLauncher interface\ntype SandboxProcessMCPManager struct")
	writeFixture(t, root, "internal/worker/hub_wiring.go", "selectMCPManager\nNewSandboxProcessMCPManager")
	writeFixture(t, root, "internal/worker/pool.go", "acquireMCPRuntime\nsession.Tools()")
	writeFixture(t, root, "internal/harness/prompt_context.go", "MCP Runtime Context\nnever exposes commands")
	writeFixture(t, root, "internal/coordinator/memory_review.go", "ReviewMemoryProposals")

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Worker / Sandbox" && finding.Status == "risk" && finding.Risk == "High" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing fallback lineage guardrails to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMissingRemoteWorkspaceCleanup(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "cmd/hub/receptionist.go", "package main\nfunc main() {}\n")
	writeFixture(t, root, "internal/receptionist/policy.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_runner.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_daemon.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_supervisor.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_timeline.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_notifications.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_outbox.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_status.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_store.go", "type WorkOrder struct { Timeline []string }\nfunc NotificationsSince() {}\n")
	writeFixture(t, root, "internal/orchestrator/dag_engine.go", dagSessionFixture)
	writeFixture(t, root, "internal/pipeline/pipeline.go", pipelineStageDAGFixture)
	writeFixture(t, root, "internal/session/checkpoint.go", "Artifacts MemoryProposals")
	writeFixture(t, root, "internal/worker/sandbox.go", strings.Replace(workerSandboxFixture, "find %s -mindepth 1 -delete\n", "", 1))
	writeFixture(t, root, "internal/worker/goroutine.go", workerGoroutineFixture)
	writeFixture(t, root, "internal/worker/sandbox_mcp_process.go", "func (h *SandboxHandle) StartStdioMCPProcess\nmkfifo")
	writeFixture(t, root, "internal/worker/mcp_manager.go", workerMCPManagerFixture)
	writeFixture(t, root, "internal/worker/mcp_stdio_client.go", "tools/list\ntools/call")
	writeFixture(t, root, "internal/worker/mcp_process_manager.go", "type MCPProcessLauncher interface\ntype SandboxProcessMCPManager struct")
	writeFixture(t, root, "internal/worker/hub_wiring.go", "selectMCPManager\nNewSandboxProcessMCPManager")
	writeFixture(t, root, "internal/worker/pool.go", "acquireMCPRuntime\nsession.Tools()")
	writeFixture(t, root, "internal/harness/prompt_context.go", "MCP Runtime Context\nnever exposes commands")
	writeFixture(t, root, "internal/coordinator/memory_review.go", "ReviewMemoryProposals")

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Worker / Sandbox" && finding.Status == "risk" && finding.Risk == "High" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing remote workspace cleanup to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMissingFailedHarnessWorkspaceExport(t *testing.T) {
	root := t.TempDir()
	writePassingAuditFixtures(t, root)
	withoutFailedHarnessDownload := strings.Replace(workerSandboxFixture, "downloaded, downloadErr := downloadWorkspace(res)\n", "", 1)
	withoutFailedHarnessDownload = strings.Replace(withoutFailedHarnessDownload, "errors.Join(err, downloadErr)\n", "", 1)
	writeFixture(t, root, "internal/worker/sandbox.go", withoutFailedHarnessDownload)

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Worker / Sandbox" && finding.Status == "risk" && finding.Risk == "High" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing failed-harness workspace export to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMissingSandboxCommandExitCodePreservation(t *testing.T) {
	root := t.TempDir()
	writePassingAuditFixtures(t, root)
	withoutExitCodePreservation := strings.Replace(workerSandboxFixture, "sandboxExitCodeFromError(err)\n", "", 1)
	writeFixture(t, root, "internal/worker/sandbox.go", withoutExitCodePreservation)

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Worker / Sandbox" && finding.Status == "risk" && finding.Risk == "High" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing sandbox command exit-code preservation to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMissingSandboxCommandWorkDirContainment(t *testing.T) {
	root := t.TempDir()
	writePassingAuditFixtures(t, root)
	withoutWorkDirGuard := strings.Replace(workerSandboxFixture, "func sandboxCommandWorkDir\n", "", 1)
	withoutWorkDirGuard = strings.Replace(withoutWorkDirGuard, "sandboxCommandWorkDir(workDir)\n", "", 1)
	writeFixture(t, root, "internal/worker/sandbox.go", withoutWorkDirGuard)

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Worker / Sandbox" && finding.Status == "risk" && finding.Risk == "High" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing sandbox command workDir containment to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMissingSandboxLaunchTimeout(t *testing.T) {
	root := t.TempDir()
	writePassingAuditFixtures(t, root)
	withoutLaunchTimeout := strings.Replace(workerSandboxFixture, "context.WithTimeout(ctx, launch.Timeout)\n", "", 1)
	withoutLaunchTimeout = strings.Replace(withoutLaunchTimeout, "defer cancel()\n", "", 1)
	writeFixture(t, root, "internal/worker/sandbox.go", withoutLaunchTimeout)

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Worker / Sandbox" && finding.Status == "risk" && finding.Risk == "High" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing sandbox launch timeout enforcement to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMissingNoReuseSandboxLifecycle(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "cmd/hub/receptionist.go", "package main\nfunc main() {}\n")
	writeFixture(t, root, "internal/receptionist/policy.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_runner.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_daemon.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_supervisor.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_timeline.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_notifications.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_outbox.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_status.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_store.go", "type WorkOrder struct { Timeline []string }\nfunc NotificationsSince() {}\n")
	writeFixture(t, root, "internal/orchestrator/dag_engine.go", dagSessionFixture)
	writeFixture(t, root, "internal/pipeline/pipeline.go", pipelineStageDAGFixture)
	writeFixture(t, root, "internal/session/checkpoint.go", "Artifacts MemoryProposals")
	writeFixture(t, root, "internal/worker/sandbox.go", strings.Replace(workerSandboxFixture, "h.Destroy()\n", "", 1))
	writeFixture(t, root, "internal/worker/goroutine.go", workerGoroutineFixture)
	writeFixture(t, root, "internal/worker/sandbox_mcp_process.go", "func (h *SandboxHandle) StartStdioMCPProcess\nmkfifo")
	writeFixture(t, root, "internal/worker/mcp_manager.go", workerMCPManagerFixture)
	writeFixture(t, root, "internal/worker/mcp_stdio_client.go", "tools/list\ntools/call")
	writeFixture(t, root, "internal/worker/mcp_process_manager.go", "type MCPProcessLauncher interface\ntype SandboxProcessMCPManager struct")
	writeFixture(t, root, "internal/worker/hub_wiring.go", "selectMCPManager\nNewSandboxProcessMCPManager")
	writeFixture(t, root, "internal/worker/pool.go", "acquireMCPRuntime\nsession.Tools()")
	writeFixture(t, root, "internal/harness/prompt_context.go", "MCP Runtime Context\nnever exposes commands")
	writeFixture(t, root, "internal/coordinator/memory_review.go", "ReviewMemoryProposals")

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Worker / Sandbox" && finding.Status == "risk" && finding.Risk == "High" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing no-reuse sandbox lifecycle to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMissingDurableSessionStore(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "cmd/hub/receptionist.go", "package main\nfunc main() {}\n")
	writeFixture(t, root, "internal/receptionist/policy.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_runner.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_daemon.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_supervisor.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_timeline.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_notifications.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_outbox.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_status.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_store.go", "type WorkOrder struct { Timeline []string }\nfunc NotificationsSince() {}\n")
	writeFixture(t, root, "internal/orchestrator/dag_engine.go", dagSessionFixture)
	writeFixture(t, root, "internal/pipeline/pipeline.go", pipelineStageDAGFixture)
	writeFixture(t, root, "internal/session/checkpoint.go", "Artifacts MemoryProposals")
	writeFixture(t, root, "internal/session/persistence.go", "")
	writeFixture(t, root, "internal/session/session.go", "")
	writeFixture(t, root, "internal/worker/sandbox.go", workerSandboxFixture)
	writeFixture(t, root, "internal/worker/goroutine.go", workerGoroutineFixture)
	writeFixture(t, root, "internal/worker/sandbox_mcp_process.go", "func (h *SandboxHandle) StartStdioMCPProcess\nmkfifo")
	writeFixture(t, root, "internal/worker/mcp_manager.go", workerMCPManagerFixture)
	writeFixture(t, root, "internal/worker/mcp_stdio_client.go", "tools/list\ntools/call")
	writeFixture(t, root, "internal/worker/mcp_process_manager.go", "type MCPProcessLauncher interface\ntype SandboxProcessMCPManager struct")
	writeFixture(t, root, "internal/worker/hub_wiring.go", hubWiringFixture)
	writeFixture(t, root, "config/config.go", configFixture)
	writeFixture(t, root, "internal/worker/pool.go", "acquireMCPRuntime\nsession.Tools()")
	writeFixture(t, root, "internal/harness/prompt_context.go", "MCP Runtime Context\nnever exposes commands")
	writeFixture(t, root, "internal/coordinator/memory_review.go", "ReviewMemoryProposals")

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "Session / Checkpoint" && finding.Status == "risk" && finding.Risk == "Medium" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing durable SessionStore seam to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsPipelineStageRoleBypassingDAG(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "cmd/hub/receptionist.go", "package main\nfunc main() {}\n")
	writeFixture(t, root, "internal/receptionist/policy.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_runner.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_daemon.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_supervisor.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_timeline.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_notifications.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_outbox.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_status.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_store.go", "type WorkOrder struct { Timeline []string }\nfunc NotificationsSince() {}\n")
	writeFixture(t, root, "internal/orchestrator/dag_engine.go", dagSessionFixture)
	writeFixture(t, root, "internal/pipeline/pipeline.go", "func run() { e.hub.Run(ctx, stageInput) }\n")
	writeFixture(t, root, "internal/session/checkpoint.go", "Artifacts MemoryProposals")
	writeFixture(t, root, "internal/worker/sandbox.go", workerSandboxFixture)
	writeFixture(t, root, "internal/worker/goroutine.go", workerGoroutineFixture)
	writeFixture(t, root, "internal/worker/sandbox_mcp_process.go", "func (h *SandboxHandle) StartStdioMCPProcess\nmkfifo")
	writeFixture(t, root, "internal/worker/mcp_manager.go", workerMCPManagerFixture)
	writeFixture(t, root, "internal/worker/mcp_stdio_client.go", "tools/list\ntools/call")
	writeFixture(t, root, "internal/worker/mcp_process_manager.go", "type MCPProcessLauncher interface\ntype SandboxProcessMCPManager struct")
	writeFixture(t, root, "internal/worker/hub_wiring.go", "selectMCPManager\nNewSandboxProcessMCPManager")
	writeFixture(t, root, "internal/worker/pool.go", "acquireMCPRuntime\nsession.Tools()")
	writeFixture(t, root, "internal/harness/prompt_context.go", "MCP Runtime Context\nnever exposes commands")
	writeFixture(t, root, "internal/coordinator/memory_review.go", "ReviewMemoryProposals")

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "DAG / Pipeline" && finding.Status == "risk" && finding.Risk == "High" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected pipeline stage role bypass to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMissingFailedCheckpointProvenance(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "cmd/hub/receptionist.go", "package main\nfunc main() {}\n")
	writeFixture(t, root, "internal/receptionist/policy.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_runner.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_daemon.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_supervisor.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_timeline.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_notifications.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_outbox.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_status.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_store.go", "type WorkOrder struct { Timeline []string }\nfunc NotificationsSince() {}\n")
	writeFixture(t, root, "internal/orchestrator/dag_engine.go", "InputCheckpointID NewCheckpoint MemoryProposalPolicy")
	writeFixture(t, root, "internal/pipeline/pipeline.go", pipelineStageDAGFixture)
	writeFixture(t, root, "internal/session/checkpoint.go", "Artifacts MemoryProposals")
	writeFixture(t, root, "internal/worker/sandbox.go", workerSandboxFixture)
	writeFixture(t, root, "internal/worker/goroutine.go", workerGoroutineFixture)
	writeFixture(t, root, "internal/worker/sandbox_mcp_process.go", "func (h *SandboxHandle) StartStdioMCPProcess\nmkfifo")
	writeFixture(t, root, "internal/worker/mcp_manager.go", workerMCPManagerFixture)
	writeFixture(t, root, "internal/worker/mcp_stdio_client.go", "tools/list\ntools/call")
	writeFixture(t, root, "internal/worker/mcp_process_manager.go", "type MCPProcessLauncher interface\ntype SandboxProcessMCPManager struct")
	writeFixture(t, root, "internal/worker/hub_wiring.go", "selectMCPManager\nNewSandboxProcessMCPManager")
	writeFixture(t, root, "internal/worker/pool.go", "acquireMCPRuntime\nsession.Tools()")
	writeFixture(t, root, "internal/harness/prompt_context.go", "MCP Runtime Context\nnever exposes commands")
	writeFixture(t, root, "internal/coordinator/memory_review.go", "ReviewMemoryProposals")

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "DAG / Pipeline" && finding.Status == "risk" && finding.Risk == "High" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing failed-checkpoint provenance to be flagged, got %#v", report.Findings)
	}
}

func TestRunRepositoryFlagsMissingRequiredSandboxResultEnforcement(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "cmd/hub/receptionist.go", "package main\nfunc main() {}\n")
	writeFixture(t, root, "internal/receptionist/policy.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_runner.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_daemon.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_supervisor.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_timeline.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_notifications.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_outbox.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_status.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_store.go", "type WorkOrder struct { Timeline []string }\nfunc NotificationsSince() {}\n")
	writeFixture(t, root, "internal/orchestrator/dag_engine.go", "InputCheckpointID NewCheckpoint MemoryProposalPolicy recordNodeFailure Success:              success blocked by failed dependency result.NodeCheckpoints[node.ID] = res.CheckpointID")
	writeFixture(t, root, "internal/pipeline/pipeline.go", pipelineStageDAGFixture)
	writeFixture(t, root, "internal/session/checkpoint.go", "Artifacts MemoryProposals")
	writeFixture(t, root, "internal/worker/sandbox.go", workerSandboxFixture)
	writeFixture(t, root, "internal/worker/goroutine.go", workerGoroutineFixture)
	writeFixture(t, root, "internal/worker/sandbox_mcp_process.go", "func (h *SandboxHandle) StartStdioMCPProcess\nmkfifo")
	writeFixture(t, root, "internal/worker/mcp_manager.go", workerMCPManagerFixture)
	writeFixture(t, root, "internal/worker/mcp_stdio_client.go", "tools/list\ntools/call")
	writeFixture(t, root, "internal/worker/mcp_process_manager.go", "type MCPProcessLauncher interface\ntype SandboxProcessMCPManager struct")
	writeFixture(t, root, "internal/worker/hub_wiring.go", "selectMCPManager\nNewSandboxProcessMCPManager")
	writeFixture(t, root, "internal/worker/pool.go", "acquireMCPRuntime\nsession.Tools()")
	writeFixture(t, root, "internal/harness/prompt_context.go", "MCP Runtime Context\nnever exposes commands")
	writeFixture(t, root, "internal/coordinator/memory_review.go", "ReviewMemoryProposals")

	report := RunRepository(root)
	found := false
	for _, finding := range report.Findings {
		if finding.Layer == "DAG / Pipeline" && finding.Status == "risk" && finding.Risk == "High" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected missing sandbox-required result enforcement to be flagged, got %#v", report.Findings)
	}
}

func writePassingAuditFixtures(t *testing.T, root string) {
	t.Helper()
	writeFixture(t, root, "cmd/hub/receptionist.go", receptionistDaemonFixture)
	writeFixture(t, root, "cmd/hub/receptionist_launch_status.go", receptionistLaunchStatusFixture)
	writeFixture(t, root, "cmd/hub/receptionist_test.go", receptionistStatusFileTestFixture)
	writeFixture(t, root, "cmd/hub/main.go", mainNotificationFlagsFixture)
	writeFixture(t, root, "internal/receptionist/policy.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_runner.go", workOrderRunnerFixture)
	writeFixture(t, root, "internal/receptionist/work_order_daemon.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_supervisor.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_timeline.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_notifications.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_outbox.go", "package receptionist\n")
	writeFixture(t, root, "internal/receptionist/work_order_notification_transport.go", workOrderNotificationTransportFixture)
	writeFixture(t, root, "internal/receptionist/work_order_status.go", workOrderStatusFixture)
	writeFixture(t, root, "internal/receptionist/work_order_launch_status.go", workOrderLaunchStatusFixture)
	writeFixture(t, root, "internal/receptionist/work_order_store.go", workOrderStoreFixture)
	writeFixture(t, root, "internal/receptionist/work_order_answers.go", workOrderAnswersFixture)
	writeFixture(t, root, "internal/receptionist/work_order_mailbox.go", workOrderMailboxFixture)
	writeFixture(t, root, "internal/orchestrator/dag_engine.go", dagSessionFixture)
	writeFixture(t, root, "internal/orchestrator/orchestrator.go", orchestratorRunResultFixture)
	writeFixture(t, root, "internal/orchestrator/node_run.go", orchestratorNodeRunFixture)
	writeFixture(t, root, "internal/orchestrator/node_run_ledger.go", orchestratorNodeRunLedgerFixture)
	writeFixture(t, root, "internal/orchestrator/hub.go", orchestratorHubFixture)
	writeFixture(t, root, "internal/pipeline/pipeline.go", pipelineStageDAGFixture)
	writeFixture(t, root, "internal/session/checkpoint.go", "Artifacts ArtifactRefs MemoryProposals Backend")
	writeFixture(t, root, "internal/session/persistence.go", sessionPersistenceFixture)
	writeFixture(t, root, "internal/session/query.go", sessionQueryFixture)
	writeFixture(t, root, "internal/session/workspace_snapshot_backend.go", sessionWorkspaceSnapshotFixture)
	writeFixture(t, root, "internal/session/session.go", sessionStoreFixture)
	writeFixture(t, root, "internal/types/types.go", typesFixture)
	writeFixture(t, root, "internal/artifact/store.go", artifactStoreFixture)
	writeFixture(t, root, "internal/worker/launch_contract.go", workerLaunchContractFixture)
	writeFixture(t, root, "internal/worker/capability_materialization.go", workerCapabilityMaterializationFixture)
	writeFixture(t, root, "internal/worker/artifacts.go", workerArtifactsFixture)
	writeFixture(t, root, "internal/worker/sandbox.go", workerSandboxFixture)
	writeFixture(t, root, "internal/worker/goroutine.go", workerGoroutineFixture)
	writeFixture(t, root, "internal/worker/sandbox_mcp_process.go", "func (h *SandboxHandle) StartStdioMCPProcess\nmkfifo")
	writeFixture(t, root, "internal/worker/mcp_manager.go", workerMCPManagerFixture)
	writeFixture(t, root, "internal/worker/mcp_stdio_client.go", "tools/list\ntools/call")
	writeFixture(t, root, "internal/worker/mcp_process_manager.go", "type MCPProcessLauncher interface\ntype SandboxProcessMCPManager struct")
	writeFixture(t, root, "internal/worker/registry.go", workerRegistryTesterFixture)
	writeFixture(t, root, "internal/worker/hub_wiring.go", hubWiringFixture)
	writeFixture(t, root, "internal/worker/hub_wiring_test.go", hubWiringTestFixture)
	writeFixture(t, root, "config/config.go", configFixture)
	writeFixture(t, root, "config/config_test.go", configTestFixture)
	writeFixture(t, root, "internal/worker/pool.go", workerPoolFixture)
	writeFixture(t, root, "internal/worker/fleet_snapshot.go", workerFleetSnapshotFixture)
	writeFixture(t, root, "internal/worker/fleet_snapshot_test.go", workerFleetSnapshotTestFixture)
	writeFixture(t, root, "internal/worker/roster_controller.go", workerRosterControllerFixture)
	writeFixture(t, root, "internal/worker/roster_controller_test.go", workerRosterControllerTestFixture)
	writeFixture(t, root, "internal/worker/registration_controller.go", workerRegistrationControllerFixture)
	writeFixture(t, root, "internal/worker/registration_controller_test.go", workerRegistrationControllerTestFixture)
	writeFixture(t, root, "internal/worker/lifecycle_controller.go", workerLifecycleControllerFixture)
	writeFixture(t, root, "internal/worker/lifecycle_controller_test.go", workerLifecycleControllerTestFixture)
	writeFixture(t, root, "internal/worker/pool_backend_selection_test.go", workerBackendSelectionTestFixture)
	writeFixture(t, root, "internal/orchestrator/worker_selection_test.go", dagWorkerSelectionTestFixture)
	writeFixture(t, root, "internal/harness/harness_impls.go", testHarnessFixture)
	writeFixture(t, root, "internal/harness/prompt_context.go", "MCP Runtime Context\nnever exposes commands")
	writeFixture(t, root, "internal/coordinator/memory_review.go", "ReviewMemoryProposals")
	writeFixture(t, root, "cmd/hub/output.go", cliOutputFixture)
	writeFixture(t, root, "pipelines/software-watch-feature.yaml", softwareWatchTesterFixture)
}

func writeFixture(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}
