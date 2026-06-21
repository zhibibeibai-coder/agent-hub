# Handoff: Continue Toward Always-on Session-aware Swarm

## Project

Workspace: [agent-hub](E:/claude%20skill/agent-hub)

Primary goal for the next agent:

Move `agent-hub` from a single-process swarm prototype toward the user's target architecture: one natural-language receptionist, a coordinator that only plans/approves/dispatches, session-aware checkpointed DAG execution, stateless sandbox workers, and eventually a cloud SessionStore.

## Current Reality

The repo is no longer just a CLI prototype. It now has:

- persistent receptionist shell via `--receptionist`
- natural-language work order creation
- broad task classification and workflow routing
- tracked work orders with session, checkpoint, backend, legacy artifact paths, structured artifact refs, heartbeat, priority, resume, timeline, and notification sequence fields
- `WorkOrderStore` behind `internal/receptionist` for JSON persistence, snapshots, updates, foreground tracking, and load recovery
- `WorkOrderRunner` behind `internal/receptionist` so the shell no longer owns DAG/pipeline execution internals
- `WorkOrderDaemon` via supervised `--work-order-daemon` for safe queued/stale work order continuation outside the interactive shell
- opt-in Windows current-user Scheduled Task wrapper scripts for unattended `--work-order-daemon` startup
- safe auto-resume for queued and stale-running tasks after shell restart
- fresh running work orders are preserved as active based on heartbeat TTL
- natural-language task controls such as 鈥滅湅鐪嬩换鍔″ぇ鍘呪€? 鈥滃睍寮€浠诲姟 7鈥? 鈥滄壒鍑?3鈥? 鈥滈噸璺?5鈥?- rule-based natural-language task Q&A such as `why did task 7 stop`, `show artifacts for task 7`, and `show checkpoints for task 7`
- result mailbox summaries via `show result mailbox` / `what needs approval`, including latest persisted task events
- cursor-based work-order event polling via `/events [seq:N]`, natural-language update checks, `WorkOrderStore.NotificationsSince`, optional daemon JSONL outbox export, and optional daemon webhook delivery
- daemon status JSON observation index for queue counts, active task summaries, node run/checkpoint counts, heartbeats, foreground task, bounded latest timeline events, and worker-fleet pool/backend/in-flight snapshots
- worker pool roster replacement through `Pool.UpdateWorkers`, with load-balancer rebuild, nil/duplicate worker normalization, read-only worker list snapshots, and preserved busy in-flight counters for observability
- file-backed worker roster controller via `WORKER_ROSTER_PATH`, which watches a local JSON roster and feeds worker-layer lifecycle reconcile without letting receptionist/coordinator parse rosters or mutate pool internals
- file-backed worker registration controller via `WORKER_REGISTRY_PATH`, which turns external worker heartbeats into desired worker state, expires stale registrations by TTL, and reuses the same worker-layer lifecycle reconcile seam; when configured, registration discovery takes precedence over the static roster controller
- worker-layer `WorkerLifecycleController`, which builds desired workers through a `WorkerBuilder` seam, removes retired workers from dispatch before drain/destroy, preserves busy retired workers as observable pending retirement, retries pending retirements on later roster ticks, and leaves the active pool intact when a bad desired roster is published
- foreground priority promotion when the user inspects or asks about a task, with daemon dispatch preferring higher-priority queued work
- session-aware DAG execution with explicit checkpoint input and output checkpoints per node
- explicit execution backend dispatch requires declared worker backend capability; backend-blind legacy workers may only handle empty-backend compatibility tasks
- coordinator-owned `NodeRunRecord` execution ledger for each DAG node, carrying worker/backend/checkpoint/sandbox/degraded/recovery/artifact/memory-proposal facts without storing prompts, transcripts, or memory contents
- replaceable local `NodeRunLedger` control-plane seam with `FileNodeRunLedger`, configured through `NODE_RUN_LEDGER_PATH`, so node execution facts can persist outside `RunResult` and work orders before a cloud adapter exists
- role-level skill and MCP capability refs flowing from coordinator roster through `ExecutionSpec` / `LaunchContract` into worker harness env
- worker-layer `MaterializedCapabilities` as the single per-node fact set for role skills, local tools, MCP runtime context, and role capability flags
- enabled role skills materialized by the worker-side local resolver into read-only `SkillContext` prompt context; missing optional skills surface as unavailable context, while skills marked `required: true` fail closed before harness execution
- worker-layer MCP lifecycle seam with redacted per-node runtime context, safe unconfigured fallback, and an opt-in allowlisted local stdio process adapter with minimal tools/list + tools/call bridging
- strict pipeline stage/node traceability for node outputs, checkpoints, sessions, backends, legacy artifacts, structured artifact refs, memory proposals, and memory reviews
- strict pipeline stage/node traceability for node execution ledgers via `NodeRuns`, including namespace-conflict detection
- non-DAG pipeline stages now bind `agent_role` by compiling each stage into an explicit single-node DAG and running it through `Hub.RunDAG`
- work orders persist and display node-level artifacts, structured artifact refs, memory proposals, coordinator memory review results, and recent timeline events
- work orders persist and display node run ledgers in task detail, checkpoint answers, result mailbox summaries, and JSON export
- proposal-only memory governance with coordinator LLM review before any memory write
- paper artifact acceptance path that generates and executes `run_experiment.py`
- four-layer audit helper and tests
- four-layer audit now includes `Node Run Ledger`, `Notification Transport`, `Work Order Status Surface`, `Worker Fleet Observability`, `Worker Roster Update Seam`, `Worker Roster Controller`, `Worker Registration Controller`, `Worker Lifecycle Controller`, `Capability Materialization`, and `Worker Backend Capability` boundary checks

It is still not the final swarm OS. The biggest missing pieces are:

- production-grade OS/service supervision beyond the current opt-in Windows Scheduled Task wrapper scripts
- production OS notification delivery and hardened external retry/auth semantics on top of the persisted notification cursor plus JSONL/webhook transport seams
- richer LLM-backed Q&A over deep task history, competing branches, and best-checkpoint decisions
- cloud/distributed run-ledger adapter and aggregation; `NodeRunRecord` is now persisted locally through the replaceable `NodeRunLedger` seam, but not yet through a distributed control-plane log
- sandbox as the true default hand layer rather than degraded/fallback-prone execution
- richer MCP protocol coverage and more sandbox-native node execution beyond the now-verified live CubeSandbox stdio MCP, two-worker DAG sibling, and cancellation/release smokes
- richer memory selection/scoring beyond simple approved-memory hydration
- cloud SessionStore / artifact store adapters; replaceable `SessionStoreBackend`, `WorkspaceSnapshotBackend`, and `artifact.StoreBackend` seams with local adapters now exist, but no cloud adapters are implemented yet
- real distributed service discovery, container lifecycle, and event-driven worker registration; the worker pool now has a local file-backed roster feed, a local file-backed heartbeat registration feed, and worker-layer lifecycle reconcile/drain/destroy semantics, but no Docker/CubeSandbox lifecycle controller or distributed discovery protocol drives it yet

## Latest Implementation Slice

### Execution workspace and DAG state hardening

Changed files:

- [internal/orchestrator/hub.go](E:/claude%20skill/agent-hub/internal/orchestrator/hub.go)
- [internal/orchestrator/phase1_execution.go](E:/claude%20skill/agent-hub/internal/orchestrator/phase1_execution.go)
- [internal/orchestrator/dag_engine.go](E:/claude%20skill/agent-hub/internal/orchestrator/dag_engine.go)
- [internal/session/checkpoint.go](E:/claude%20skill/agent-hub/internal/session/checkpoint.go)
- [internal/worker/sandbox_handle.go](E:/claude%20skill/agent-hub/internal/worker/sandbox_handle.go)
- [internal/receptionist/work_order_runner.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_runner.go)
- [config/config.go](E:/claude%20skill/agent-hub/config/config.go)
- [cmd/hub/receptionist.go](E:/claude%20skill/agent-hub/cmd/hub/receptionist.go)
- [internal/watchrunner/runner.go](E:/claude%20skill/agent-hub/internal/watchrunner/runner.go)

What was added:

- `Hub.RunDAGWithOptions` and `Hub.RunWithOptions` allow callers to pass explicit host/run workspace roots while keeping existing `RunDAG` / `Run` compatibility.
- `WorkOrderRunner` now passes the persisted work-order workspace into normal hub runs, DAG routes, and pipeline routes.
- Fake and live sandbox DAG sibling smokes now use explicit tiny workspaces instead of `chdir`-based implicit `cwd`.
- Workspace snapshot copy and sandbox upload archive share default ignore rules for local runtime/state files: `.git`, `.gocache`, `.gomodcache`, `.tmp`, `tmp`, `node_modules`, `memory-stores`, `outputs`, `_snapshots`, and `agent-hub.exe`.
- DAG execution validates empty/duplicate node IDs, unknown dependencies, and cycles before dispatch.
- DAG execution tracks explicit node states, so successful empty-output nodes complete correctly and node ID substrings no longer suppress blocked-dependency errors.
- Watch runner exits when the watcher channel closes instead of treating the zero-value event as a real change.
- Default state paths are now portable under `memory-stores`, with `MEMORY_STORE_DIR`, `SESSION_STORE_PATH`, `NODE_RUN_LEDGER_PATH`, and `RECEPTIONIST_STATE_PATH` overrides.

Verification:

- `E:\go\bin\go.exe test -count=1 ./...` passed after this slice.
- The real two-worker CubeSandbox DAG sibling smoke passed on June 9, 2026 after clearing stale cubelet runtime tasks/containers that existed even though CubeAPI reported `sandboxes:0`.
- Passing smoke command:
  `AGENT_HUB_RUN_CUBESANDBOX_PARALLEL_SMOKE=1 CUBE_API_URL=http://192.168.104.129:3000 CUBE_API_KEY=dummy CUBE_TEMPLATE_ID=tpl-2e952e0e8f7d4668bf6961fe go test -count=1 ./internal/worker -run TestCubeSandboxDAGSiblingsRunOnTwoLiveSandboxWorkersConcurrently -v`
- Passing evidence included two distinct sandbox IDs (`bce5f399494a40fd8cb16b907264f26c`, `5d3e00afea5c492582a0cfc7e1ccdb1a`), overlapping sibling node execution, sandbox backend/run records, checkpoints, and final per-worker stats of `created:1 destroyed:1 active:0`.
- The real CubeSandbox cancellation/release smoke passed on June 9, 2026.
- Passing smoke command:
  `AGENT_HUB_RUN_CUBESANDBOX_CANCEL_SMOKE=1 CUBE_API_URL=http://192.168.104.129:3000 CUBE_API_KEY=dummy CUBE_TEMPLATE_ID=tpl-2e952e0e8f7d4668bf6961fe go test -count=1 ./internal/worker -run TestWorkOrderRunnerCancelReleasesLiveCubeSandboxWorker -v`
- Passing evidence included a real acquired sandbox ID (`b44eb806bf2d473a83edee4e0cbefe34`), `WorkOrderRunner -> Hub -> DAG -> Pool -> SandboxWorker` cancellation returning `context.Canceled`, interrupted work-order state, and final factory stats of `created:1 destroyed:1 active:0`.
- `scripts/cleanup-cubesandbox-stale-runtime.sh` is now available as a VM-side dry-run-first helper for the stale runtime case.

### Worker roster update seam

Changed files:

- [internal/worker/pool.go](E:/claude%20skill/agent-hub/internal/worker/pool.go)
- [internal/worker/pool_backend_selection_test.go](E:/claude%20skill/agent-hub/internal/worker/pool_backend_selection_test.go)
- [internal/worker/fleet_snapshot_test.go](E:/claude%20skill/agent-hub/internal/worker/fleet_snapshot_test.go)
- [internal/audit/audit.go](E:/claude%20skill/agent-hub/internal/audit/audit.go)
- [internal/audit/audit_test.go](E:/claude%20skill/agent-hub/internal/audit/audit_test.go)

What was added:

- `Pool.UpdateWorkers()` replaces the dispatch roster at runtime while staying inside the worker layer.
- Roster updates rebuild the load balancer from the original pool strategy.
- Nil workers, unnamed workers, and duplicate worker names are normalized out before dispatch.
- Busy counters for removed workers remain visible until they drain, so status snapshots do not lose active work during replacement.
- Idle counters for removed workers are cleaned up.
- `Pool.Workers()` now returns a copy, so receptionist status and other observation paths cannot mutate the live roster.
- Regression tests cover dispatch after roster replacement, normalization plus busy-counter preservation, and worker-list copy semantics.
- The four-layer audit now has a `Worker Roster Update Seam` check that flags missing update seam, missing tests, mutable worker-list exposure, and ownership leaks into coordinator/orchestrator/CLI code.

Important boundary:

- This is a local worker-pool seam only. Service discovery, external worker registration, container launch/retirement, and distributed scheduling are still not implemented. Future discovery code should feed `Pool.UpdateWorkers()` without giving coordinator/orchestrator direct access to pool internals.

### File-backed worker roster controller

Changed files:

- [config/config.go](E:/claude%20skill/agent-hub/config/config.go)
- [internal/worker/roster_controller.go](E:/claude%20skill/agent-hub/internal/worker/roster_controller.go)
- [internal/worker/registry.go](E:/claude%20skill/agent-hub/internal/worker/registry.go)
- [internal/worker/hub_wiring.go](E:/claude%20skill/agent-hub/internal/worker/hub_wiring.go)
- [cmd/hub/main.go](E:/claude%20skill/agent-hub/cmd/hub/main.go)
- [internal/audit/audit.go](E:/claude%20skill/agent-hub/internal/audit/audit.go)
- [docs/RECEPTIONIST-DAEMON.md](E:/claude%20skill/agent-hub/docs/RECEPTIONIST-DAEMON.md)

What was added:

- `WORKER_ROSTER_PATH` and `WORKER_ROSTER_POLL` configure a local JSON worker roster source.
- `WorkerRosterController` lives in `internal/worker`, reads the roster file, hashes content to avoid duplicate applies, and hands desired settings to `WorkerLifecycleController`.
- Supported roster shape is `{"workers":[{"name":"coder-a","type":"goroutine"}]}`. Current worker types are `goroutine` and `sandbox`.
- Bad JSON, unknown worker types, empty rosters, sandbox workers without sandbox settings, or entries that violate `--no-sandbox` / `sandbox_required` policy emit an error event and keep the existing pool unchanged.
- Unchanged roster ticks call `WorkerLifecycleController.DrainRetired(ctx)` so busy retired workers can be destroyed after they drain without rebuilding the active desired workers.
- `WiringResult.StartWorkerRosterController(ctx)` is the lifecycle seam used by CLI modes; `cmd/hub` starts/stops the controller but does not parse roster files, build workers, or call `UpdateWorkers()`.
- Audit now includes `Worker Roster Controller`, checking worker-layer ownership, config/env wiring, tests, and that command/receptionist/coordinator/orchestrator layers do not own roster parsing/building.

Important boundary:

- This is a local service-discovery bridge, not a real discovery fabric. The next step is a controller that watches Docker/CubeSandbox/remote worker registration and writes or feeds this same worker-layer seam.

### File-backed worker registration controller

Changed files:

- [config/config.go](E:/claude%20skill/agent-hub/config/config.go)
- [config/config_test.go](E:/claude%20skill/agent-hub/config/config_test.go)
- [internal/worker/registration_controller.go](E:/claude%20skill/agent-hub/internal/worker/registration_controller.go)
- [internal/worker/registration_controller_test.go](E:/claude%20skill/agent-hub/internal/worker/registration_controller_test.go)
- [internal/worker/lifecycle_controller.go](E:/claude%20skill/agent-hub/internal/worker/lifecycle_controller.go)
- [internal/worker/hub_wiring.go](E:/claude%20skill/agent-hub/internal/worker/hub_wiring.go)
- [internal/worker/hub_wiring_test.go](E:/claude%20skill/agent-hub/internal/worker/hub_wiring_test.go)
- [internal/audit/audit.go](E:/claude%20skill/agent-hub/internal/audit/audit.go)
- [internal/audit/audit_test.go](E:/claude%20skill/agent-hub/internal/audit/audit_test.go)
- [docs/RECEPTIONIST-DAEMON.md](E:/claude%20skill/agent-hub/docs/RECEPTIONIST-DAEMON.md)

What was added:

- `WORKER_REGISTRY_PATH`, `WORKER_REGISTRY_POLL`, and `WORKER_REGISTRY_TTL` configure a local heartbeat registration source.
- Supported registry shape is `{"workers":[{"name":"remote-a","type":"goroutine","last_heartbeat":"2026-06-09T12:00:00Z"}]}`. Current worker types remain `goroutine`, `sandbox`, and `auto`.
- `WorkerRegistrationController` lives in `internal/worker`, parses registrations, drops duplicate/unnamed entries, filters stale heartbeats by TTL, sorts desired workers for stable reconcile, and calls `WorkerLifecycleController.ApplyDiscovered()`.
- Empty live registration sets are valid for discovery and retire all active workers through lifecycle reconcile; static roster files still reject empty desired rosters as bad config.
- Unchanged live desired sets call `DrainRetired(ctx)`, so stale retiring workers can finish teardown without rebuilding active workers.
- Bad JSON or unsupported worker types emit error events and leave the current pool intact.
- When `WORKER_REGISTRY_PATH` is configured, hub wiring prefers registration discovery and disables the static `WORKER_ROSTER_PATH` controller to avoid two desired-state sources fighting over the same pool.
- Audit now includes `Worker Registration Controller`, checking worker-layer ownership, TTL expiry, config/env wiring, stale-registration tests, registration-over-roster precedence, and that command/receptionist/coordinator/orchestrator layers do not parse registrations or own expiry.

Important boundary:

- This is still a local registration adapter, not the Docker/CubeSandbox controller itself. A future container controller should launch real workers and update this registration source or implement the same discovery seam; receptionist, coordinator, DAG, and pipeline code must still not own worker registration parsing, heartbeat expiry, construction, or destruction.

### Worker lifecycle controller

Changed files:

- [internal/worker/lifecycle_controller.go](E:/claude%20skill/agent-hub/internal/worker/lifecycle_controller.go)
- [internal/worker/lifecycle_controller_test.go](E:/claude%20skill/agent-hub/internal/worker/lifecycle_controller_test.go)
- [internal/worker/roster_controller.go](E:/claude%20skill/agent-hub/internal/worker/roster_controller.go)
- [internal/worker/roster_controller_test.go](E:/claude%20skill/agent-hub/internal/worker/roster_controller_test.go)
- [internal/worker/hub_wiring.go](E:/claude%20skill/agent-hub/internal/worker/hub_wiring.go)
- [internal/audit/audit.go](E:/claude%20skill/agent-hub/internal/audit/audit.go)
- [internal/audit/audit_test.go](E:/claude%20skill/agent-hub/internal/audit/audit_test.go)

What was added:

- `WorkerLifecycleController.Apply(ctx, settings)` is now the worker-layer reconcile point for desired worker state.
- Desired workers are built through `WorkerBuilder` before the live pool is touched, so bad desired rosters do not clear or mutate the active dispatch pool.
- Removed workers are taken out of dispatch via `Pool.UpdateWorkers(desired)` before lifecycle teardown begins.
- Worker names are stable identities, not hot-swap slots. A same-name desired worker keeps the current active worker instance; reusing a name while an old same-name worker is still pending retirement fails until the old worker drains.
- Idle retired workers are destroyed or closed through `Destroy()`, `Close()`, or the injected destroy function.
- Busy retired workers emit `retire_pending`, stay visible in `Pool.InFlight()`, and are not destroyed prematurely.
- Pending retirements are retried on later `Apply()` calls and through `DrainRetired(ctx)` on unchanged roster ticks.
- `WorkerRosterController` now reports lifecycle events as roster events, including `worker_retired`, `worker_retire_pending`, and `worker_retire_failed`.
- The four-layer audit now includes `Worker Lifecycle Controller`, checking worker-layer ownership, bad-roster safety, dispatch-before-destroy behavior, pending-retirement coverage, and ownership leaks.

Important boundary:

- This is lifecycle reconcile for local worker objects, not real Docker/CubeSandbox provisioning. The future container/VM/service-discovery controller should feed desired worker settings or a richer worker builder into this worker-layer seam; receptionist, coordinator, DAG, and pipeline code must still not own worker construction or destruction.

### Worker capability materialization contract

Changed files:

- [internal/types/types.go](E:/claude%20skill/agent-hub/internal/types/types.go)
- [internal/worker/capability_materialization.go](E:/claude%20skill/agent-hub/internal/worker/capability_materialization.go)
- [internal/worker/pool.go](E:/claude%20skill/agent-hub/internal/worker/pool.go)
- [internal/worker/backend_policy_test.go](E:/claude%20skill/agent-hub/internal/worker/backend_policy_test.go)
- [internal/audit/audit.go](E:/claude%20skill/agent-hub/internal/audit/audit.go)
- [internal/audit/audit_test.go](E:/claude%20skill/agent-hub/internal/audit/audit_test.go)

What was added:

- `SkillBinding.required` can now mark a declared skill as mandatory for a node.
- `MaterializedCapabilities` is now the worker-layer per-node contract for role skill bindings, resolved read-only skill context, declared MCP refs, redacted MCP runtime context, callable tools, and role capability flags.
- `Pool.Dispatch()` materializes capabilities before entering the harness. If a required skill is unavailable, the node fails closed with degraded provenance and does not call the harness.
- Optional missing skills still reach the harness as explicit unavailable `SkillContext`, preserving flexible prompt guidance without pretending the skill exists.
- Required-skill failure results preserve task/session/checkpoint/workspace refs and discovered artifact refs so DAG failure checkpoints stay diagnosable.
- The four-layer audit now includes `Capability Materialization`, checking that role capability refs are resolved at the worker boundary and do not leak into coordinator/receptionist ownership.

Important boundary:

- Skills are still read-only prompt context. `required: true` only means the worker must prove the skill context was materialized before execution; it does not grant tools, memory writes, or hidden runtime permissions.

### Receptionist notification transport seam

Changed files:

- [internal/receptionist/work_order_notification_transport.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_notification_transport.go)
- [internal/receptionist/work_order_notification_transport_test.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_notification_transport_test.go)
- [internal/receptionist/work_order_outbox.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_outbox.go)
- [cmd/hub/main.go](E:/claude%20skill/agent-hub/cmd/hub/main.go)
- [cmd/hub/receptionist.go](E:/claude%20skill/agent-hub/cmd/hub/receptionist.go)
- [internal/audit/audit.go](E:/claude%20skill/agent-hub/internal/audit/audit.go)
- [internal/audit/audit_test.go](E:/claude%20skill/agent-hub/internal/audit/audit_test.go)
- [docs/RECEPTIONIST-DAEMON.md](E:/claude%20skill/agent-hub/docs/RECEPTIONIST-DAEMON.md)

What was added:

- `WorkOrderNotificationTransport` is now the external notification transport seam.
- `WorkOrderNotificationDispatcher` reads `WorkOrderStore.NotificationsSince(cursor)`, delivers batches, and advances the cursor only after successful delivery.
- `JSONLNotificationTransport` preserves the existing daemon outbox behavior.
- `WebhookNotificationTransport` POSTs `work_order_notifications` batches to `--work-order-webhook`.
- `--work-order-webhook-cursor` keeps webhook delivery independent from JSONL outbox cursor state.
- Delivery failures are logged by the daemon and do not block work-order execution.
- The four-layer audit now includes `Notification Transport`, checking the receptionist-owned dispatcher/transport seam, JSONL and webhook transports, daemon wiring, success-only cursor advancement, and that coordinator/worker/orchestrator code does not own notification transport.

Important boundary:

- Notification transport is observation only. It must not schedule work, approve memory, mutate sessions, or become a coordinator decision path.

### Phase 2 worker/session deepening

Changed files:

- [internal/worker/sandbox.go](E:/claude%20skill/agent-hub/internal/worker/sandbox.go)
- [internal/worker/sandbox_worker_test.go](E:/claude%20skill/agent-hub/internal/worker/sandbox_worker_test.go)
- [internal/worker/execution_task.go](E:/claude%20skill/agent-hub/internal/worker/execution_task.go)
- [internal/worker/execution_task_test.go](E:/claude%20skill/agent-hub/internal/worker/execution_task_test.go)
- [internal/types/types.go](E:/claude%20skill/agent-hub/internal/types/types.go)
- [internal/harness/harness.go](E:/claude%20skill/agent-hub/internal/harness/harness.go)
- [internal/coordinator/roster.go](E:/claude%20skill/agent-hub/internal/coordinator/roster.go)
- [internal/worker/launch_contract.go](E:/claude%20skill/agent-hub/internal/worker/launch_contract.go)
- [internal/worker/pool.go](E:/claude%20skill/agent-hub/internal/worker/pool.go)
- [internal/worker/registry.go](E:/claude%20skill/agent-hub/internal/worker/registry.go)
- [internal/worker/backend_policy_test.go](E:/claude%20skill/agent-hub/internal/worker/backend_policy_test.go)
- [internal/worker/hub_wiring.go](E:/claude%20skill/agent-hub/internal/worker/hub_wiring.go)
- [internal/worker/sandbox_handle.go](E:/claude%20skill/agent-hub/internal/worker/sandbox_handle.go)
- [internal/worker/sandbox_handle_test.go](E:/claude%20skill/agent-hub/internal/worker/sandbox_handle_test.go)
- [internal/worker/sandbox_mcp_process.go](E:/claude%20skill/agent-hub/internal/worker/sandbox_mcp_process.go)
- [internal/worker/sandbox_mcp_process_smoke_test.go](E:/claude%20skill/agent-hub/internal/worker/sandbox_mcp_process_smoke_test.go)
- [internal/orchestrator/dag_engine.go](E:/claude%20skill/agent-hub/internal/orchestrator/dag_engine.go)
- [internal/orchestrator/memory_review_test.go](E:/claude%20skill/agent-hub/internal/orchestrator/memory_review_test.go)
- [internal/orchestrator/checkpoint_workspace_test.go](E:/claude%20skill/agent-hub/internal/orchestrator/checkpoint_workspace_test.go)
- [internal/session/persistence.go](E:/claude%20skill/agent-hub/internal/session/persistence.go)
- [internal/session/persistence_test.go](E:/claude%20skill/agent-hub/internal/session/persistence_test.go)
- [config/config.go](E:/claude%20skill/agent-hub/config/config.go)
- [cmd/hub/handlers.go](E:/claude%20skill/agent-hub/cmd/hub/handlers.go)

What was added:

- `sandbox_first` and `sandbox_required` now have separate semantics.
- `sandbox_first` may fall back, but fallback is explicit `Degraded=true`.
- `sandbox_required` / forced sandbox fail closed if a sandbox factory, sandbox acquire, upload, or download is unavailable.
- Sandbox workers now fail before sandbox acquisition when no role harness is bound; missing harness can no longer fall through to any direct LLM/code-block path.
- DAG execution now also enforces `sandbox_required` at the control-plane result boundary: degraded or non-sandbox worker results are rejected as failed checkpoints even if the worker returned no error.
- Sandbox degraded fallback now runs against the host node workspace instead of pretending `/workspace` exists without a sandbox handle.
- The no-harness sandbox LLM/code-block path is disabled entirely. Optional sandbox execution without a harness returns a degraded failure with session/checkpoint/workspace/artifact provenance instead of calling an LLM or running model-emitted code.
- Sandbox degraded fallback errors now preserve `Degraded`, `FallbackReason`, session/checkpoint refs, and workspace snapshot refs so failed nodes remain diagnosable in the session tree.
- `sandbox_required` early failures for missing runtime, acquire failure, and workspace upload failure now also preserve session/checkpoint refs, workspace snapshot refs, and discovered artifact refs instead of returning a bare error.
- Goroutine harness failures and missing-harness fail-closed results now preserve session/checkpoint refs, workspace snapshot refs, artifact refs, degraded state, and fallback reason so host execution does not sever session-tree lineage.
- Real sandbox harness failures now still attempt to download `/workspace` and refresh artifact refs before returning the harness error, so failed sandbox nodes keep their logs, partial outputs, and diagnostics attached to the result/checkpoint path.
- DAG worker failures now record `Success=false`, `Degraded=true` failed checkpoints with parent checkpoint refs, artifacts, history, and fallback reason before marking the node failed.
- Downstream DAG nodes are explicitly blocked after a failed dependency instead of hanging while waiting for a missing upstream checkpoint.
- Sandbox `CommandRunner` now preserves real non-zero command exit codes parsed from CubeSandbox/envd errors, using `-1` only for command bridge or unknown execution failures, so tester gates can distinguish `go test` failure from sandbox transport failure.
- `SandboxWorker` now applies `LaunchContract.Timeout` as a per-node execution deadline, so sandbox acquire/upload/MCP/harness/command/download work all inherit the DAG node timeout instead of running unbounded.
- Sandbox `CommandRunner` now constrains every harness command working directory to `/workspace` or a child path, defaults empty or `.` to `/workspace`, and rejects `/tmp`, `/workspace2`, parent traversal, Windows drive paths, and other escapes without invoking sandbox execution.
- Real sandbox execution now mounts sandbox-aware `read_file`, `write_file`, and `git_diff` tools that execute through the sandbox handle inside `/workspace`.
- Sandbox runtime is now behind a thin `sandboxRuntime` / `sandboxSession` seam so tests can prove lifecycle order without a real CubeSandbox.
- `SandboxHandle.UploadWorkspace()` clears the remote `/workspace` contents before extracting each node workspace, so stale files from an earlier sandbox task cannot pollute a DAG node.
- `SandboxFactory.Release()` destroys the used sandbox and refills the warm pool with a fresh handle instead of returning the same sandbox to the pool, preserving per-task isolation even when warm pool is enabled.
- Worker harness paths now receive the merged `ExecutionSpec.Input` and `MergedContext`, not the raw `Task.Input`, so checkpoint/history/approved-memory context reaches the execution hand.
- Default coordinator roster roles now resolve to formal worker harnesses, including `writer -> WritingHarness`, so official roles do not depend on any no-harness execution path.
- Default roster now includes a formal `Tester` role mapped to `TestHarness` with read/execute command capability, and the software-watch DAG test nodes use `role: "tester"` instead of pretending test execution is a coder task.
- `TestHarness` now runs `go build ./...`, `go vet ./...`, and `go test ./...` through the worker `CommandRunner`; command bridge errors or any non-zero exit fail the node, making tester nodes a real DAG gate instead of a report-only stage.
- Approved coordinator memory is hydrated from `MemoryStore` into downstream DAG checkpoint merge context and input text under strict `upstream.<checkpoint>.memory.<store>.<path>` namespaces.
- Missing approved memory stores or paths now fail checkpoint merge instead of silently losing state.
- Node checkpoint recording captures a new output workspace snapshot when a worker only returns the input workspace ref, preserving per-node rollback state.
- `session.Store` now has a replaceable `SessionStoreBackend` seam via `EnablePersistenceBackend()`, plus a local JSON adapter through `NewDurableStore()` / `EnablePersistence()`, with mutation-time autosave for sessions, checkpoints, workspace snapshot refs, and memory review refs.
- Workspace snapshot bytes now go through the replaceable `WorkspaceSnapshotBackend` seam. The default `FileWorkspaceSnapshotBackend` preserves the existing local directory-copy behavior, while DAG baseline capture, node workspace restore, recovery restore, and output snapshot capture call the adapter instead of hardcoding local snapshot paths in DAG logic.
- Hub wiring loads and autosaves the session tree through `cfg.Session.Path`; `SESSION_STORE_PATH` can override the default local JSON path for CLI session viewing/forking.
- SessionStore JSON writes are serialized so parallel DAG node completions cannot interleave autosave writes to the same local file.
- `types.ArtifactRef` is now the structured artifact pointer model. It carries backend, ref, namespace, relative path, local path, size, SHA256, and created-at metadata while keeping legacy `map[string]string` artifact paths for compatibility.
- `internal/artifact.StoreBackend` is the replaceable artifact-store seam. The current `LocalStoreBackend` discovers files from an artifact root, computes SHA256/size metadata, and can normalize old path maps into structured refs.
- `ExecutionSpec.ArtifactNamespace`, `LaunchContract.ArtifactNamespace`, and `LaunchContract.ArtifactStore` now make artifact discovery explicit per DAG node.
- Worker artifact discovery now flows through the artifact store backend; sandbox-required early failures, sandbox downloads, and goroutine harness or fail-closed results all normalize into both legacy path maps and structured refs.
- DAG execution writes structured artifact refs into checkpoints, `RunResult.NodeArtifactRefs`, and `RunResult.ArtifactRefs`.
- Pipeline aggregation carries structured refs through strict stage/node namespaces and reports conflicts instead of overwriting mismatched refs.
- Work orders persist and render top-level and node-level structured artifact refs alongside legacy artifact paths.
- Paper artifact bundles return structured file refs for every required artifact (`paper.md`, raw CSV, summary JSON, Mermaid diagram, score report, architecture audit, and experiment script).
- Four-layer audit now has an `Artifact Store Boundary` check that flags missing artifact backend seams or missing propagation through worker, DAG/session, pipeline, and work-order layers.
- `orchestrator.NodeRunRecord` is now the coordinator-owned per-node execution ledger. It carries `RunID` plus launch/result metadata such as worker name, role, backend, required sandbox flag, input/output checkpoints, workspace snapshot ref, degraded fallback, recovery source/checkpoint, artifact count, memory proposal count, error, model, token count, and duration.
- DAG execution writes `NodeRunRecord` entries for build-spec failures, no-worker failures, normal success/failure, and recovered runs, and attaches the DAG `RunID` to every record.
- `orchestrator.NodeRunLedger` is the replaceable control-plane persistence seam for those records. The current `FileNodeRunLedger` stores records in a local JSON file keyed by `run_id` then `node_id`; `NODE_RUN_LEDGER_PATH` / `cfg.RunLedger.Path` selects the local path.
- Pipeline aggregation carries `NodeRuns` through strict stage namespaces and reports conflicts instead of silently overwriting mismatched node execution records.
- Work orders persist `RunID` plus `NodeRuns`, clone them defensively, render them through task detail/checkpoint answers/mailbox summaries, and expose them in CLI JSON export.
- Four-layer audit now has a `Node Run Ledger` check that flags missing `RunID` propagation, missing replaceable ledger seam, missing local config/wiring, or missing propagation through DAG, pipeline, work-order persistence, user rendering, and JSON export.
- Sandbox artifact refs are refreshed after workspace download so files produced inside the sandbox can be attached to the result/checkpoint.
- `AgentSpec` now has first-class `Skills` and `MCPServers` refs; default roster roles declare initial skill/MCP capability refs.
- `ExecutionSpec`, `LaunchContract`, and `harness.Env` now carry role skill/MCP refs so the coordinator roster can reach the execution hand layer.
- Enabled skills now materialize into read-only `harness.SkillContext` entries from local `SKILL.md` files via `LocalSkillResolver`.
- Missing skills are rendered unavailable with a reason instead of failing open.
- Harness and legacy LLM prompts include read-only skill context and declared MCP refs; MCP commands/env/secrets are not injected into prompts.
- `Pool.Dispatch()` now acquires a per-node MCP runtime session before worker execution and releases it after execution.
- `MCPManager` / `MCPRuntimeSession` provide the worker-layer lifecycle seam; `UnconfiguredMCPManager` safely marks enabled refs unavailable without launching processes.
- `MCPServerBinding.required` can now mark a role MCP ref as mandatory for a node; optional MCP failures still surface as unavailable runtime context, but required MCP failures fail closed before the task harness runs.
- `LocalProcessMCPManager` can be wired by `mcp.enable_local_process` / `MCP_ENABLE_LOCAL_PROCESS` to start and stop allowlisted stdio MCP server processes per node.
- Local MCP process launch is opt-in and command allowlisted; it performs a minimal stdio JSON-RPC bridge for `initialize`, `tools/list`, and `tools/call`.
- MCP stdio process launch is now behind the worker-layer `MCPProcessLauncher` seam; `LocalProcessMCPManager` uses a host launcher, and `SandboxProcessMCPManager` can use a sandbox-capable launcher without coordinator ownership.
- Hub wiring now selects `SandboxProcessMCPManager` when the primary backend is sandbox, so enabled MCP refs do not silently launch host processes for sandbox-backed nodes; without a real sandbox launcher they are marked unavailable.
- Pool now defers MCP runtime acquisition to `SandboxWorker` for sandbox workers; `SandboxWorker` acquires MCP after the sandbox handle is ready and injects a same-sandbox launcher before running the harness.
- `SandboxHandle` now implements `StartStdioMCPProcess` using sandbox-side FIFOs plus local pipe forwarding, so stdio MCP can run inside the CubeSandbox command-execution boundary.
- `SandboxHandle.Execute()` now falls back from missing CubeAPI `/sandboxes/{id}/commands` to envd via `/sandbox/{id}/49983/process.Process/Start`, using Connect envelope frames and base64 stdout/stderr decoding.
- The sandbox MCP launcher now starts the server through a detached `nohup setsid sh -c ...` wrapper so envd does not wait on the long-running background MCP process.
- The opt-in real CubeSandbox stdio MCP smoke passed against the local VM/API; it verified sandbox creation, `/workspace` preparation, sandbox-local Python MCP launch, FIFO bridge IO, `tools/call`, and synchronous sandbox destruction.
- Runtime MCP tools are exposed to harnesses as namespaced tool names such as `mcp__server__tool`, while command, args, and env remain redacted from prompts.
- MCP resources/prompts/subscriptions and broader process-bridge hardening are still missing.
- Harness and legacy LLM prompts include redacted `MCPContext` runtime state; command, args, and env are never rendered.
- `Pool.bindLaunchContract()` deep-copies skill/MCP refs and redacted MCP runtime contexts into both launch contract and harness env for goroutine and sandbox workers.
- Tests cover required-sandbox fail-closed behavior, DAG-level rejection of degraded or non-sandbox required-sandbox results, failed worker result checkpoint recording, dependency blocking after failed checkpoints, required-sandbox early-failure provenance for missing harness/runtime/acquire/upload failure, optional no-harness sandbox failure before lifecycle/LLM/code-block execution, default roster harness coverage including `writer` and `tester`, software-watch test nodes loading as `tester`, TestHarness build/vet/test execution through `CommandRunner`, TestHarness failure propagation on command errors/non-zero exits, the architecture audit `Test Harness Gate`, fake sandbox lifecycle order (`acquire -> upload -> harness(/workspace) -> execute -> download -> release`), failed sandbox harness workspace download/artifact attachment, sandbox command exit-code preservation for harness gates, sandbox command workDir containment inside `/workspace`, sandbox launch timeout propagation across lifecycle calls, remote `/workspace` cleanup before upload extraction, release-time sandbox destruction with fresh warm-pool refill, local durable SessionStore autosave/reload, fake backend persistence through `SessionStoreBackend`, fake restore/capture through `WorkspaceSnapshotBackend`, Hub wiring into configured session persistence, sandbox artifact download refs, same-sandbox MCP acquire/mount/close lifecycle, required MCP fail-closed behavior for both goroutine/pool and sandbox-delayed MCP acquisition paths, SandboxHandle FIFO stdio bridge behavior, envd execution fallback framing/parsing, a passing opt-in real CubeSandbox MCP smoke test, merged input delivery to goroutine/sandbox harnesses, approved memory hydration, output workspace snapshot capture, role skill/MCP propagation, minimal local stdio MCP tool mounting/calling, sandbox MCP process-launch seam behavior through a fake launcher, DAG node run ledger recording for failed workers, `FileNodeRunLedger` upsert/reload behavior keyed by run/node, configured DAG ledger persistence, pipeline `RunID` and `NodeRuns` namespace merge/conflict detection, receptionist `RunID` and `NodeRuns` persistence/clone isolation, checkpoint-answer rendering of run ID plus worker/sandbox/degraded/recovery facts, and architecture audit coverage for missing node-run propagation.
- Tests also cover explicit backend dispatch rejecting backend-blind workers in both `DAGEngine` and worker `Pool`, plus daemon status JSON active task summaries, node run/checkpoint counts, heartbeat refs, bounded latest timeline events, worker-fleet pool/backend/in-flight snapshots, and audit coverage for status-surface/fleet-observability ownership leaks.
- Pipeline `agent_role` is now execution-binding for non-DAG stages: `buildStageDAG()` selects the roster role, applies stage prompt/retry overrides, and sends the node through `Hub.RunDAG()` instead of the old coordinator `Run()` path.
- Four-layer audit now flags missing worker sandbox isolation, backend-blind fallback for explicit execution backends, daemon status surface regressions, missing replaceable SessionStore backend seam/autosave/runtime wiring, missing replaceable workspace snapshot backend seam, missing replaceable artifact store seam/structured ref propagation, missing node-run ledger propagation, MCP required fail-closed guard regressions, and worker lineage guardrails, including missing launch timeout enforcement, missing sandbox command workDir containment, missing remote workspace cleanup, missing failed-harness workspace export, missing sandbox command exit-code preservation, missing no-reuse sandbox lifecycle, missing no-harness sandbox fail-closed behavior, missing no-harness goroutine fail-closed behavior, missing required-sandbox result enforcement, missing failed-checkpoint provenance, and missing dependency blocking. It also flags pipeline stage-role bypass if non-DAG stages regress to `e.hub.Run(ctx, stageInput)`.

Important boundary:

- MCP refs are declared by coordinator roles, and worker runtime now owns the acquire/release seam. Optional refs may be unavailable without failing the task; refs marked `required: true` fail closed before harness execution if the worker cannot materialize them. The default adapter still does not launch processes. The opt-in local process adapter can start allowlisted stdio servers and mount listed tools. A sandbox process-launch seam, SandboxHandle FIFO bridge, envd execution fallback, and passing opt-in live smoke test exist, but full MCP protocol coverage remains to be completed.

### Natural-language receptionist task controls

Changed files:

- [internal/receptionist/policy.go](E:/claude%20skill/agent-hub/internal/receptionist/policy.go)
- [internal/receptionist/policy_test.go](E:/claude%20skill/agent-hub/internal/receptionist/policy_test.go)
- [cmd/hub/receptionist.go](E:/claude%20skill/agent-hub/cmd/hub/receptionist.go)
- [cmd/hub/receptionist_test.go](E:/claude%20skill/agent-hub/cmd/hub/receptionist_test.go)
- [internal/receptionist/work_order_store.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_store.go)
- [internal/receptionist/work_order_store_test.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_store_test.go)
- [internal/receptionist/work_order_runner.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_runner.go)
- [internal/receptionist/work_order_runner_test.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_runner_test.go)
- [internal/receptionist/work_order_daemon.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_daemon.go)
- [internal/receptionist/work_order_daemon_test.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_daemon_test.go)
- [internal/receptionist/work_order_supervisor.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_supervisor.go)
- [internal/receptionist/work_order_supervisor_test.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_supervisor_test.go)
- [internal/receptionist/work_order_answers.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_answers.go)
- [internal/receptionist/work_order_answers_test.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_answers_test.go)
- [internal/receptionist/work_order_mailbox.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_mailbox.go)
- [internal/receptionist/work_order_mailbox_test.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_mailbox_test.go)
- [internal/receptionist/work_order_timeline.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_timeline.go)
- [internal/receptionist/work_order_notifications.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_notifications.go)
- [internal/receptionist/work_order_notifications_test.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_notifications_test.go)
- [internal/receptionist/work_order_outbox.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_outbox.go)
- [internal/receptionist/work_order_outbox_test.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_outbox_test.go)
- [internal/receptionist/work_order_status.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_status.go)
- [internal/receptionist/work_order_status_test.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_status_test.go)
- [internal/receptionist/question_actions_test.go](E:/claude%20skill/agent-hub/internal/receptionist/question_actions_test.go)
- [scripts/run-work-order-daemon.ps1](E:/claude%20skill/agent-hub/scripts/run-work-order-daemon.ps1)
- [scripts/register-work-order-daemon-task.ps1](E:/claude%20skill/agent-hub/scripts/register-work-order-daemon-task.ps1)
- [scripts/unregister-work-order-daemon-task.ps1](E:/claude%20skill/agent-hub/scripts/unregister-work-order-daemon-task.ps1)
- [docs/RECEPTIONIST-DAEMON.md](E:/claude%20skill/agent-hub/docs/RECEPTIONIST-DAEMON.md)

What was added:

- `ParseDeskAction()` parses natural-language task hall and task-specific controls.
- `handleDeskAction()` lets the receptionist shell handle these controls without requiring slash commands.
- Tests prove ordinary new work orders like 鈥渂uild a status dashboard鈥?are not stolen by task-control parsing.
- Shell tests prove natural-language task hall/detail controls render persisted work order state.
- `WorkOrderStore` now owns persisted task state, JSON compatibility, snapshots, updates, foreground tracking, and load recovery.
- `WorkOrderStore` now appends a bounded persistent timeline for create, claim, auto-resume, status, waiting, summary, and error changes; heartbeat-only updates do not spam events.
- Timeline events now carry durable global notification sequences; legacy persisted events receive sequences during load.
- `WorkOrderStore.NotificationsSince()` and `LatestNotifications()` provide the polling seam for external notification consumers.
- `/events [seq:N]` and natural-language update checks render recent or cursor-based work-order events with a `next_cursor`.
- `WorkOrderNotificationOutbox` appends notification events to JSONL and persists its cursor so daemon-managed consumers do not need to scrape CLI output.
- `--work-order-daemon --work-order-outbox <path>` starts a low-side-effect outbox poller alongside the supervised work-order daemon.
- `--work-order-daemon --work-order-webhook <url>` starts a low-side-effect webhook poller alongside the supervised work-order daemon.
- `scripts/run-work-order-daemon.ps1` provides a reusable daemon runner with logs, outbox, and cursor defaults under `memory-stores`.
- `--work-order-status-file <path>` and `WorkOrderStatus` provide a JSON heartbeat/status file for external monitors.
- `scripts/register-work-order-daemon-task.ps1` and `scripts/unregister-work-order-daemon-task.ps1` provide an opt-in current-user Windows Scheduled Task wrapper.
- `WorkOrderRunner` emits periodic heartbeat updates while a task is running.
- load recovery now distinguishes fresh active running tasks from stale running tasks that should be re-queued.
- `WorkOrderRunner` owns heartbeat, execution routing, result persistence, session/checkpoint refs, artifact refs, and failure marking.
- `WorkOrderDaemon` scans safe queued work orders and dispatches them through the same runner without requiring the interactive shell to remain open.
- `WorkOrderSupervisor` wraps the daemon with restart/backoff behavior for daemon-level errors or panics.
- `WorkOrderDaemon` now recovers a single work order panic, marks that task failed, emits a panic event, and keeps the background process alive.
- `ClaimForRun()` atomically moves a queued task to running so shell and daemon do not double-run the same work order.
- `RenderWorkOrderAnswer()` answers task-specific questions about failure state, artifacts, checkpoints, and recorded errors.
- `RenderWorkOrderAnswer()` also surfaces node-level artifacts, memory proposal counts, and coordinator memory review decisions.
- `RenderWorkOrderMailbox()` groups completed, failed, waiting, running, and queued work orders into a concise mailbox and surfaces the latest timeline event.
- `WorkOrder.Priority` plus `WorkOrderStore.Focus()` make the currently discussed task foreground and higher-priority.
- `WorkOrderDaemon.DispatchQueued()` sorts queued work by priority before dispatching.

### Latest continuation slice: stage-namespaced pipeline/work-order traceability

Changed files:

- [internal/pipeline/pipeline.go](E:/claude%20skill/agent-hub/internal/pipeline/pipeline.go)
- [internal/pipeline/paper_artifacts_test.go](E:/claude%20skill/agent-hub/internal/pipeline/paper_artifacts_test.go)
- [internal/receptionist/work_order_store.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_store.go)
- [internal/receptionist/work_order_runner.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_runner.go)
- [internal/receptionist/work_order_answers.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_answers.go)
- [internal/receptionist/work_order_mailbox.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_mailbox.go)
- [cmd/hub/receptionist.go](E:/claude%20skill/agent-hub/cmd/hub/receptionist.go)

What was added:

- `PipelineResult` now aggregates node output, checkpoints, sessions, backends, node artifacts, memory proposals, and memory reviews.
- Pipeline stage DAG runs are merged under strict `stage/node` namespaces.
- Namespace conflict during pipeline aggregation now fails instead of overwriting.
- Pipeline-routed work orders no longer drop node-level lineage when converting `PipelineResult` back to `RunResult`.
- `WorkOrder` now persists `NodeArtifacts`, `NodeMemoryProposals`, and `MemoryReviews`.
- `/task <id>`, natural-language checkpoint/artifact questions, and result mailbox output now surface these node-level refs.
- Tests cover strict pipeline namespace aggregation and work-order persistence/display of node artifacts, memory proposals, and memory reviews.

Supported examples:

- `鐪嬬湅浠诲姟澶у巺`
- `show tasks`
- `灞曞紑浠诲姟 7`
- `show progress for task 8`
- `鎵瑰噯 3 鏀捐`
- `reject work order 4`
- `閲嶈窇绗?5 涓换鍔
- `why did task 7 stop`
- `show artifacts for task 7`
- `show checkpoints for task 7`
- `show failed branch for task 7`
- `show result mailbox`
- `what needs approval`
- `any updates`
- `/events`
- `/events seq:12`

Important guardrail:

- Ambiguous references without a task ID should still clarify instead of guessing. Do not weaken this.

## Phase 2 State To Preserve

These user-aligned decisions are already reflected in code and tests:

1. Every DAG node must bind an explicit input checkpoint.
2. If no recoverable checkpoint exists, root nodes start from a blank/baseline session.
3. DAG edges are primary inheritance; agent history is fallback only.
4. Multi-upstream nodes do strict namespaced checkpoint merge.
5. Merge conflict must error.
6. Each node restores a private writable workspace.
7. Snapshot granularity is full workspace copy first, not delta.
8. Each node emits a new output checkpoint.
9. Checkpoint is a first-class object, separate from the session node.
10. Session stays a tree; checkpoints may have multiple parents.
11. Baseline checkpoint is created per DAG run.
12. Host workspace must remain untouched during execution.
13. Workers may produce memory proposals only.
14. No role may auto-write memory.
15. Coordinator must explicitly approve memory writes.
16. Memory rejection must not fail the task.
17. Approved memory refs are hung back onto checkpoint metadata.
18. Approved memory content is hydrated into later node input/context only after coordinator approval.
19. Sandbox-first remains the desired backend policy.
20. Explicit backend requests must be handled only by workers that declare `BackendCapableWorker` support for that backend; backend-blind legacy workers are allowed only when backend is empty.
21. Goroutine backend is host harness execution only; missing harness must fail closed.
22. `sandbox_required` must fail closed when real sandbox execution is unavailable.
23. Fallback checkpoints are allowed but must be marked degraded.
24. Worker harnesses must consume merged execution input, not stale raw task input.
25. Each node emits a new output checkpoint and output workspace snapshot.
26. Real sandbox execution must mount sandbox-aware tools; degraded fallback may use host private node workspaces.
27. Enabled skills are read-only prompt guidance; they do not grant tools, memory writes, or hidden permissions.
28. Skill refs are materialized at the worker boundary through `MaterializedCapabilities`; optional missing skills become unavailable context, while refs marked `required: true` must fail closed before harness execution when unavailable.
29. MCP refs are declared by coordinator roles, but per-node acquire/release belongs to the worker-layer `MCPManager` seam; local process launch is opt-in and allowlisted, and refs marked `required: true` must fail closed before harness execution when unavailable.
30. Pipeline stage results must use strict namespaces; conflicts must error.
31. A sandbox worker without a bound harness is not sandbox-native execution: `sandbox_required` must fail closed, and optional legacy LLM/code-block execution must be marked degraded.
32. Official coordinator roster roles must resolve to formal harnesses; no-harness execution is not a compatibility path.
33. Goroutine missing-harness failures must preserve session/checkpoint/workspace/artifact lineage.
34. Software testing nodes must use the `tester` role and `TestHarness`; coding and testing roles should not be collapsed into a single coder execution path.
35. Pipeline `agent_role` must be execution-binding by compiling non-DAG stages into explicit single-node DAGs; it must not bypass DAG/session contracts via direct `Hub.Run()`.
36. Failed worker results must still be hung back onto the session tree as `Success=false`, degraded checkpoints; failed dependencies must block downstream nodes instead of hanging or fabricating success.
37. `sandbox_required` must be enforced by DAG control-plane result validation, not only by worker implementation; degraded or non-sandbox success results must be rejected and recorded as failed checkpoints.
38. Node execution facts belong in the coordinator-owned `NodeRunRecord` ledger, must persist through the replaceable `NodeRunLedger` seam, and must propagate through DAG, pipeline, work order persistence, user rendering, and JSON export without embedding prompt text, tool transcripts, or memory contents.
39. Dynamic worker roster replacement belongs behind the worker-layer `Pool.UpdateWorkers` seam; service discovery may feed it, but coordinator/orchestrator/CLI code must not mutate pool internals or own roster normalization.
40. Worker roster discovery belongs in the worker layer. `cmd/hub` may start controller lifecycle, but roster file parsing, worker construction, bad-roster handling, and `Pool.UpdateWorkers` calls must stay in `internal/worker`.
41. Worker lifecycle reconcile belongs in the worker layer. Retired workers must leave dispatch before drain/destroy, busy retirements must stay observable and retry later, worker names must behave as stable identities rather than hot-swap slots, and coordinator/receptionist must not own worker destruction.
42. Worker registration discovery belongs in the worker layer. External heartbeats may feed desired worker state, but heartbeat TTL expiry, registration parsing, registration-over-roster precedence, and empty-discovery retirement must not leak into receptionist/coordinator/cmd/DAG code.

## Key Files To Read First

Receptionist:

- [cmd/hub/receptionist.go](E:/claude%20skill/agent-hub/cmd/hub/receptionist.go)
- [internal/receptionist/policy.go](E:/claude%20skill/agent-hub/internal/receptionist/policy.go)
- [RECEPTIONIST-SPEC.md](E:/claude%20skill/agent-hub/RECEPTIONIST-SPEC.md)

Coordinator / orchestration:

- [internal/orchestrator/hub.go](E:/claude%20skill/agent-hub/internal/orchestrator/hub.go)
- [internal/orchestrator/dag_engine.go](E:/claude%20skill/agent-hub/internal/orchestrator/dag_engine.go)
- [internal/orchestrator/node_run.go](E:/claude%20skill/agent-hub/internal/orchestrator/node_run.go)
- [internal/orchestrator/phase1_execution.go](E:/claude%20skill/agent-hub/internal/orchestrator/phase1_execution.go)
- [internal/orchestrator/recovery.go](E:/claude%20skill/agent-hub/internal/orchestrator/recovery.go)
- [internal/types/types.go](E:/claude%20skill/agent-hub/internal/types/types.go)

Session / memory:

- [internal/session/session.go](E:/claude%20skill/agent-hub/internal/session/session.go)
- [internal/session/checkpoint.go](E:/claude%20skill/agent-hub/internal/session/checkpoint.go)
- [internal/session/memory_manager.go](E:/claude%20skill/agent-hub/internal/session/memory_manager.go)
- [internal/coordinator/memory_review.go](E:/claude%20skill/agent-hub/internal/coordinator/memory_review.go)

Worker layer:

- [internal/worker/pool.go](E:/claude%20skill/agent-hub/internal/worker/pool.go)
- [internal/worker/capability_materialization.go](E:/claude%20skill/agent-hub/internal/worker/capability_materialization.go)
- [internal/worker/launch_contract.go](E:/claude%20skill/agent-hub/internal/worker/launch_contract.go)
- [internal/worker/goroutine.go](E:/claude%20skill/agent-hub/internal/worker/goroutine.go)
- [internal/worker/sandbox.go](E:/claude%20skill/agent-hub/internal/worker/sandbox.go)
- [internal/worker/sandbox_handle.go](E:/claude%20skill/agent-hub/internal/worker/sandbox_handle.go)

Validation / acceptance:

- [internal/pipeline/paper_artifacts.go](E:/claude%20skill/agent-hub/internal/pipeline/paper_artifacts.go)
- [internal/audit/audit.go](E:/claude%20skill/agent-hub/internal/audit/audit.go)
- [GAP-ANALYSIS.md](E:/claude%20skill/agent-hub/GAP-ANALYSIS.md)

## Verification Command

Use the local Go binary directly because `go` may not be on `PATH`:

```powershell
$env:GOCACHE='E:\claude skill\agent-hub\.gocache'
$env:GOMODCACHE='E:\claude skill\agent-hub\.gomodcache'
& 'E:\go\bin\go.exe' test ./...
```

Latest verification in this thread: `go test -count=1 ./...` passed after the worker lifecycle reconcile / pending retirement drain slice.

## Recommended Next Slice

### Completed Phase 3A/3B/3C slice: durable work orders, runner, supervised daemon, Q&A, mailbox, and priority

The receptionist shell no longer owns all work order state, execution, or summary mechanics directly. The following parts are now behind `internal/receptionist`:

1. JSON persistence and backward-compatible state shape.
2. Work order creation and foreground tracking.
3. Snapshot and get/update APIs.
4. Auto-resume selection for queued and stale-running tasks.
5. Fresh-running protection using `LastHeartbeat` and a heartbeat TTL.
6. Atomic task claiming via `ClaimForRun()`.
7. Work order lifecycle execution via `WorkOrderRunner`.
8. Background queued-task dispatch via `WorkOrderDaemon`, `WorkOrderSupervisor`, and `--work-order-daemon`.
9. Task-specific Q&A via `RenderWorkOrderAnswer()`.
10. Result mailbox grouping via `RenderWorkOrderMailbox()`.
11. Foreground priority via `WorkOrder.Priority` and `WorkOrderStore.Focus()`.
12. Persistent task timeline via `WorkOrder.Timeline` and `RenderWorkOrderTimeline()`.
13. Cursor-based notification polling via `WorkOrderStore.NotificationsSince()`, `LatestNotifications()`, and `/events [seq:N]`.
14. Optional daemon JSONL notification outbox via `WorkOrderNotificationOutbox` and `--work-order-outbox`.
15. Optional daemon webhook notification delivery via `WorkOrderNotificationDispatcher`, `WebhookNotificationTransport`, and `--work-order-webhook`.
16. Opt-in Windows current-user Scheduled Task wrapper scripts for unattended daemon startup.
17. Daemon status JSON heartbeat via `--work-order-status-file`.

Remaining high-leverage next move:

Deepen sandbox-native node execution. The receptionist and session-aware execution spine now have enough scaffolding to make the real sandbox hand layer the next major bottleneck.

### Phase 3B: Sandbox runtime deepening

In parallel or next:

1. Reduce reliance on 鈥淟LM emits code block, then sandbox runs it鈥?
2. Deepen MCP from the current minimal stdio tool bridge into fuller protocol coverage and harden bridge cleanup/error handling.
3. Preserve degraded fallback marking when sandbox is unavailable.
4. Push more harness execution paths into the sandbox-native command/tool layer instead of host-orchestrated degraded execution.

## Cautions

1. Do not trust the checked-in `agent-hub.exe` as source truth.
2. Do not revert the checkpoint/session refactor.
3. Do not reintroduce automatic memory writes outside coordinator approval.
4. Do not weaken strict namespaced merge.
5. Do not silently fall back to goroutine backend without degraded metadata when sandbox is required.
6. Do not let natural-language task controls guess ambiguous task references without a concrete task ID.

## Short Summary

The repo now has a real early receptionist plus a session-aware orchestration spine. The next agent should deepen it from:

`local receptionist + supervised work-order daemon + checkpoint-aware DAG runner`

to:

`always-on receptionist runtime + sandbox-backed session-aware worker swarm`
