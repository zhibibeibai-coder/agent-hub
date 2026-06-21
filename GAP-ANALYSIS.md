# Agent Hub Gap Analysis

## Goal

Target system: a real multi-agent swarm OS, not just a CLI that can call multiple roles.

Desired architecture:

1. `Receptionist / Front Desk`
   User talks to one persistent entrypoint that understands intent, picks the right workflow, tracks progress, and reports results.
2. `Coordinator / Orchestrator`
   A non-working commander that decomposes goals, assigns DAG nodes, chooses models/tools/sandboxes, and decides retry / rollback / fork / merge.
3. `Session Tree + Session Store`
   Agent identity is stable, but task state lives in sessions. Sessions support fork, clone, rollback, and checkpoint selection.
4. `Stateless Sandboxed Workers`
   Every DAG node executes in an isolated writable sandbox restored from an explicit input checkpoint and always emits a new output checkpoint.
5. `Cloud SessionStore`
   Workers stay disposable and memoryless because checkpoints, artifacts, memories, and histories are stored centrally.

## One-line Verdict

`agent-hub` now has the language and skeleton of the target architecture, especially around receptionist work orders, DAG execution, checkpoint-aware sessions, coordinator-approved memory writes, and a supervised background work-order daemon. It is still not a true swarm OS. It is best described as a `local swarm prototype with partial session-aware worker semantics and early always-on seams`.

## Progress Snapshot

If measured against the user's intended swarm architecture, the current project progress is roughly:

- `Coordinator / DAG / session spine`: medium progress
- `Session-aware sandbox worker runtime`: early partial progress, now with worker-layer `MaterializedCapabilities`, role skill refs materialized into read-only prompt context, required skill fail-closed semantics, tested remote workspace cleanup, no-reuse sandbox lifecycle guardrails, a worker-layer MCP lifecycle/process-launch seam with redacted runtime context, required MCP fail-closed semantics, opt-in allowlisted local stdio process launch, a sandbox process-launch manager seam, minimal tools/list + tools/call bridging, envd command execution fallback, a passing live CubeSandbox stdio MCP smoke, a coordinator-owned node execution ledger for observability/recovery auditing, worker-fleet status snapshots, a local dynamic worker roster update seam through `Pool.UpdateWorkers`, a file-backed roster controller via `WORKER_ROSTER_PATH`, a file-backed worker heartbeat registration controller via `WORKER_REGISTRY_PATH`, and worker-layer lifecycle reconcile for desired workers, retired-worker drain, destroy/close, and pending-retirement retry
- `Cloud SessionStore`: replaceable metadata, workspace snapshot, artifact-store, and node-run-ledger backend seams exist with local adapters, cloud adapters still missing
- `Receptionist / front desk`: early working prototype

The receptionist point is no longer zero: there is now a persistent shell, natural-language work order creation, safe restart recovery, task hall rendering, natural-language task controls, task-specific Q&A, a result mailbox, foreground priority, a persistent task timeline, a cursor-based event polling seam, optional daemon JSONL and webhook notification transports, a daemon status JSON heartbeat, a `WorkOrderRunner` seam, a supervised `--work-order-daemon`, opt-in Windows Scheduled Task wrapper scripts, and node-level traceability for execution ledgers, checkpoints, legacy artifact paths, structured artifact refs, memory proposals, and memory reviews. It is still not the final front desk experience because deep LLM-backed history reasoning, production-grade OS/service supervision, production external push/OS notification delivery, distributed run-ledger aggregation beyond the local `FileNodeRunLedger`, and richer progress reasoning remain incomplete.

## What Is Already Implemented

### 1. Session-aware DAG execution exists in the core engine

Implemented in:

- [internal/orchestrator/dag_engine.go](E:/claude%20skill/agent-hub/internal/orchestrator/dag_engine.go)
- [internal/orchestrator/node_run_ledger.go](E:/claude%20skill/agent-hub/internal/orchestrator/node_run_ledger.go)
- [internal/orchestrator/phase1_execution.go](E:/claude%20skill/agent-hub/internal/orchestrator/phase1_execution.go)
- [internal/types/types.go](E:/claude%20skill/agent-hub/internal/types/types.go)

What is working at the architecture level:

- Every DAG node is built from an explicit `ExecutionSpec`
- Every node gets an explicit input checkpoint set
- DAG edges are the primary inheritance path
- Root nodes start from a baseline checkpoint
- Multi-parent nodes merge upstream checkpoint inputs
- Merge is strict namespaced merge, conflict = error
- Each node restores a private workspace from a workspace snapshot
- Each node emits a new checkpoint after execution
- `sandbox_required` is enforced at the DAG control-plane result boundary: degraded or non-sandbox worker results are rejected even if the worker returned no error
- Failed worker results also emit `Success=false`, degraded checkpoints with parent checkpoint refs, artifacts, history, and fallback reason
- Worker results normalize both legacy artifact paths and structured `ArtifactRef` records before checkpoints are written
- Downstream nodes are blocked after failed dependencies instead of hanging while waiting for a missing upstream checkpoint
- Each node captures a new output workspace snapshot when the worker does not provide one
- Worker harnesses receive merged checkpoint/history/memory input, not only the raw task input
- Non-DAG pipeline stages compile `agent_role` into explicit single-node DAG execution, so stage roles bind to roster agents/harnesses instead of bypassing DAG/session contracts
- Explicit worker backend requests now require declared `BackendCapableWorker` support in both DAG and pool dispatch; backend-blind legacy workers are only eligible when backend is empty
- `NodeRunRecord` is recorded per DAG node as coordinator-owned execution metadata, including `RunID`, worker/backend, required sandbox state, input/output checkpoints, recovery source, degraded fallback state, artifact count, memory proposal count, errors, model/tokens, and duration
- `NodeRunLedger` is now a replaceable control-plane persistence seam; the current `FileNodeRunLedger` upserts local JSON records by `run_id` and `node_id`, and `NODE_RUN_LEDGER_PATH` / `cfg.RunLedger.Path` wires it into the hub
- Pipeline aggregation carries `NodeRuns` through strict stage/node namespaces and reports conflicts instead of overwriting mismatched execution records
- Role-level skill and MCP capability refs flow from `AgentSpec` into `ExecutionSpec`, `LaunchContract`, and worker harness env
- Enabled role skills are materialized by the worker-side local resolver into read-only `SkillContext` prompt context
- Role skill/tool/MCP refs are now gathered into worker-layer `MaterializedCapabilities`; optional missing skills become explicit unavailable context, while skills marked `required: true` fail closed before harness execution with degraded provenance
- MCP refs are declared by coordinator roles, while worker-layer `MCPManager` owns per-node acquire/release and exposes only redacted runtime context; optional refs may be unavailable without failing the node, refs marked `required: true` fail closed before harness execution, the default adapter launches nothing, the opt-in local process adapter starts allowlisted stdio processes, and MCP process launch is now behind `MCPProcessLauncher` so host and sandbox launchers can be swapped at the worker boundary
- Hub wiring selects `SandboxProcessMCPManager` for sandbox primary backends, preventing host-local MCP process launch from leaking into sandbox-backed nodes when no sandbox launcher exists
- Result, history, context, legacy artifact paths, structured artifact refs, backend provenance, and degraded fallback metadata are written back to the session tree
- Work orders persist and render `RunID` plus node run ledgers so users can inspect which worker ran a node, which checkpoint it consumed/emitted, whether it was sandbox-required, whether it degraded, and whether recovery was used

This is the strongest part of the current implementation.

### 2. Session tree and checkpoint objects are first-class

Implemented in:

- [internal/session/session.go](E:/claude%20skill/agent-hub/internal/session/session.go)
- [internal/session/checkpoint.go](E:/claude%20skill/agent-hub/internal/session/checkpoint.go)
- [internal/session/query.go](E:/claude%20skill/agent-hub/internal/session/query.go)

What is working:

- Session nodes exist
- Checkpoints are separate first-class objects
- Checkpoints can have multiple parents
- Workspace snapshots are tracked separately
- Session tree supports `NewSession`, `Fork`, `Rollback`, `Clone`, `Snapshot`
- Smartest-checkpoint lookup exists
- Checkpoints record degraded fallback state and backend used

This means the repository already moved beyond a plain chat-history memory model.

### 3. Coordinator + roster + DAG decomposition already exist

Implemented in:

- [internal/coordinator/coordinator.go](E:/claude%20skill/agent-hub/internal/coordinator/coordinator.go)
- [internal/coordinator/roster.go](E:/claude%20skill/agent-hub/internal/coordinator/roster.go)
- [internal/orchestrator/hub.go](E:/claude%20skill/agent-hub/internal/orchestrator/hub.go)

What is working:

- There is a coordinator role
- There is a role roster
- The role roster can declare tool, skill, and MCP capability refs
- Goals can be decomposed into DAGs
- DAGs can execute in dependency order with parallel branches

But this is still a prototype coordinator, not yet the full runtime commander described in the target system.

### 4. Middleware and reliability skeletons exist

Implemented in:

- [internal/middleware/middleware.go](E:/claude%20skill/agent-hub/internal/middleware/middleware.go)
- [internal/circuitbreaker/circuitbreaker.go](E:/claude%20skill/agent-hub/internal/circuitbreaker/circuitbreaker.go)

What is working:

- Onion-style worker middleware chain
- Timeout / retry / cost guard middleware
- Three-tier breaker model: model / agent / instance
- Degraded fallback metadata support

This maps well to the CloudWeGo-inspired control-plane direction, even though runtime policy is still simple.

### 5. Receptionist work order shell exists

Implemented in:

- [cmd/hub/receptionist.go](E:/claude%20skill/agent-hub/cmd/hub/receptionist.go)
- [internal/receptionist/policy.go](E:/claude%20skill/agent-hub/internal/receptionist/policy.go)
- [internal/receptionist/work_order_store.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_store.go)
- [cmd/hub/receptionist_test.go](E:/claude%20skill/agent-hub/cmd/hub/receptionist_test.go)
- [internal/receptionist/policy_test.go](E:/claude%20skill/agent-hub/internal/receptionist/policy_test.go)
- [internal/receptionist/work_order_store_test.go](E:/claude%20skill/agent-hub/internal/receptionist/work_order_store_test.go)

What is working:

- `--receptionist` opens a persistent swarm shell
- natural-language goals become tracked work orders
- broad task classes are routed to known DAG or pipeline paths
- safe `queued/running` tasks auto-resume after shell restart
- `waiting` tasks do not auto-resume
- task hall and task detail views show session/checkpoint/artifact references
- task detail, artifact answers, checkpoint answers, and mailbox summaries now show node-level legacy artifact paths, structured artifact refs, memory proposal counts, and coordinator memory review decisions
- task detail and mailbox summaries now surface the latest persisted work-order timeline events
- `/events [seq:N]`, `WorkOrderStore.NotificationsSince()`, and `LatestNotifications()` expose timeline events as a cursor-based polling stream for later notification consumers
- `--work-order-daemon --work-order-outbox <path>` can append work-order notification events to JSONL and persist a cursor file for external consumers
- `--work-order-daemon --work-order-webhook <url>` can POST notification batches to an external endpoint with a separate success-only cursor
- `scripts/register-work-order-daemon-task.ps1` can opt in to a current-user Windows Scheduled Task wrapper for unattended daemon startup
- `--work-order-status-file <path>` can write a lightweight observation index with queue counts, active task summaries, node run/checkpoint counts, heartbeat refs, foreground task, event cursor, bounded latest timeline events, and worker-fleet pool/backend/in-flight snapshots for external monitors
- users can ask in natural language to show the task hall, expand a task, approve, reject, or rerun a task
- users can ask rule-based follow-up questions such as `why did task 7 stop`, `show artifacts for task 7`, `show checkpoints for task 7`, and `show failed branch for task 7`
- result mailbox summaries exist for completed, failed, waiting, running, and queued work orders
- a bounded persistent work-order timeline records create, claim, auto-resume, status, waiting, summary, and error changes without heartbeat spam
- inspecting or asking about a task focuses it as the foreground task and raises its dispatch priority
- queued work-order daemon dispatch now prefers higher-priority queued tasks
- work order JSON persistence, snapshots, updates, foreground tracking, and auto-resume rules live behind `WorkOrderStore`
- running work orders emit heartbeats while executing
- fresh running work orders are left active on load; stale running work orders are reset to queued for recovery

What remains weak:

- task control is still mostly rule-based, not full LLM conversational state handling
- background execution now has a supervised `--work-order-daemon`, daemon status JSON observation index with worker-fleet visibility, and opt-in current-user Windows Scheduled Task wrapper scripts, but it is still not a production-grade service supervisor or distributed runtime
- the receptionist can answer basic task-state Q&A, but cannot yet reason deeply over full histories, competing branches, or best checkpoint choices
- result mailbox, persistent task timeline, cursor-based event polling, JSONL notification outbox, and webhook notification transport exist, but production push/OS notification delivery is still missing

### 6. Coordinator memory approval loop exists

Implemented in:

- [internal/coordinator/memory_review.go](E:/claude%20skill/agent-hub/internal/coordinator/memory_review.go)
- [internal/session/checkpoint.go](E:/claude%20skill/agent-hub/internal/session/checkpoint.go)
- [internal/orchestrator/hub.go](E:/claude%20skill/agent-hub/internal/orchestrator/hub.go)

What is working:

- workers and DAG execution produce `MemoryProposal` / `MemoryProposalRecord`
- proposals are pending until reviewed
- the coordinator reviewer calls an LLM for each proposal
- approved proposals are written to a memory store
- rejected proposals do not fail the task
- approval/rejection reason and memory refs are written back onto checkpoint metadata
- approved memory content is hydrated into downstream node input and context under strict checkpoint-scoped namespaces
- non-coordinator memory write paths have been removed from scheduler code

What remains weak:

- approved memory hydration is now present, but selection/scoring is still simple and lineage-based
- memory-store persistence is local filesystem, not a cloud SessionStore
- review policy is intentionally simple and needs richer sensitive-data and utility checks

## What Is Only Partially Implemented

### 1. Sandbox-first worker architecture is not yet the true main path

Relevant files:

- [internal/worker/pool.go](E:/claude%20skill/agent-hub/internal/worker/pool.go)
- [internal/worker/sandbox.go](E:/claude%20skill/agent-hub/internal/worker/sandbox.go)
- [internal/worker/sandbox_handle.go](E:/claude%20skill/agent-hub/internal/worker/sandbox_handle.go)

Current state:

- The DAG engine now produces checkpoint-aware execution specs
- Private host-side workspaces are restored per node
- `SandboxWorker` exists and is a real backend type
- Worker selection now fails closed for explicit sandbox/goroutine backends unless the selected worker declares backend support, preventing load-balancer order or legacy backend-blind workers from silently taking sandbox-intended tasks
- `SandboxWorker` consumes `LaunchContract` fields for checkpoint/session/workspace/backend/tool policy
- `SandboxWorker` and `GoroutineWorker` harness envs receive role skill/MCP refs through the launch contract
- Default coordinator roster roles now resolve to formal harnesses, including `writer -> WritingHarness`, so official roles no longer rely on any no-harness execution path
- Default roster now includes `Tester`, and software-watch test nodes load as `role: "tester"` so test execution uses `TestHarness` rather than the coder execution path
- `TestHarness` now runs `go build ./...`, `go vet ./...`, and `go test ./...` through the worker `CommandRunner`; command bridge errors or any non-zero exit fail the node instead of only writing a report
- Enabled skills are resolved from local `SKILL.md` files into read-only `SkillContext` prompt guidance through worker-layer `MaterializedCapabilities`; optional missing skills are marked unavailable, and required missing skills fail closed before harness execution instead of fail-open
- Real sandbox execution uploads the workspace, runs harness commands/tools inside `/workspace`, downloads the workspace, and refreshes artifact refs afterward
- Real sandbox harness failures still attempt to download `/workspace` and refresh artifact refs before returning the harness error, so failed sandbox nodes can keep logs, partial outputs, and diagnostics attached to the session/checkpoint path
- Sandbox `CommandRunner` preserves real non-zero command exit codes parsed from CubeSandbox/envd errors, using `-1` only for command bridge or unknown execution failures, so tester gates can distinguish test failures from sandbox transport failures
- Sandbox `CommandRunner` constrains harness command working directories to `/workspace` or descendants, defaults empty or `.` to `/workspace`, and rejects workspace escapes before invoking sandbox execution
- `SandboxWorker` now applies `LaunchContract.Timeout` as a per-node execution deadline, so sandbox acquire/upload/MCP/harness/command/download work all inherit the DAG node timeout instead of running unbounded
- Remote `/workspace` is cleared before each uploaded node workspace is extracted, preventing stale sandbox files from polluting later node execution
- Used sandboxes are destroyed on release and warm pools are refilled with fresh handles, so warm pooling does not mean reusing a dirty sandbox task
- `sandbox_first` permits explicit degraded fallback, while `sandbox_required` fails closed when sandbox acquire/upload/download is unavailable
- `SandboxWorker` fails before sandbox acquisition when no role harness is bound, so missing harness cannot masquerade as sandbox-native execution or fall through to direct LLM/code-block execution
- Degraded sandbox fallback uses the host private node workspace and is marked `Degraded=true`
- The no-harness sandbox LLM/code-block path is disabled entirely; optional sandbox execution without a harness returns a degraded failure with session/checkpoint/workspace/artifact provenance instead of calling an LLM or running model-emitted code
- Degraded sandbox fallback errors preserve fallback reason plus session/checkpoint/workspace refs for later recovery and diagnosis
- Goroutine harness failures and missing-harness fail-closed results are explicitly degraded and preserve session/checkpoint refs, workspace snapshot refs, artifact refs, and fallback reasons so host execution does not sever session-tree lineage
- Required-sandbox early failures for missing runtime, acquire failure, and workspace upload failure preserve session/checkpoint/workspace refs plus discovered artifact refs, so fail-closed nodes remain diagnosable in the session tree
- Role MCP refs can now be marked `required: true`; required MCP acquire/materialization failures fail closed before the task harness runs on both pool-managed goroutine workers and sandbox-delayed MCP acquisition, while optional MCP refs still become explicit unavailable runtime context
- For sandbox workers, Pool now defers MCP acquisition until `SandboxWorker` has a sandbox handle; `SandboxWorker` then injects a same-sandbox MCP launcher and mounts runtime MCP tools into the harness env
- `SandboxHandle` now implements `StartStdioMCPProcess` using sandbox-side FIFOs plus local pipe forwarding, giving CubeSandbox a concrete stdio MCP process-launch path
- `SandboxHandle.Execute()` now falls back from missing CubeAPI `/sandboxes/{id}/commands` to CubeSandbox envd over the path proxy `/sandbox/{id}/49983/process.Process/Start`
- The envd fallback sends and reads Connect envelope frames, decodes base64 stdout/stderr events, runs as `root` by default for workspace preparation, and supports `CUBE_ENVD_USER` as a template-specific override
- The opt-in live CubeSandbox stdio MCP smoke test passed against the local VM/API and confirmed sandbox create, `/workspace` preparation, sandbox-local Python MCP launch, FIFO bridge IO, tool call, and synchronous sandbox destruction
- The former optional no-harness compatibility path no longer behaves like `LLM in-process -> detect code block -> optionally run code in sandbox`; sandbox workers now require a formal harness and otherwise fail with provenance.

What is missing for the target architecture:

- More complete node lifecycle inside sandbox for all harness modes
- Fuller MCP protocol coverage and more hardening around process cleanup/error recovery
- Skill packaging is still prompt-context guidance only, not a capability grant or runtime tool mount; required skill materialization now fails closed, but skills are not yet full executable capability packs
- The `one DAG node = one isolated sandbox task` lifecycle is now guarded by tests and audit, but sandbox-native execution is still not complete across all harness modes
- Guaranteed 鈥渙ne DAG node = one isolated sandbox task鈥?
So the system has `sandbox support`, but not yet `sandbox-native node execution`.

### 2. Session is now execution-aware, but not yet the full scheduling kernel

Relevant files:

- [internal/session/query.go](E:/claude%20skill/agent-hub/internal/session/query.go)
- [internal/orchestrator/recovery.go](E:/claude%20skill/agent-hub/internal/orchestrator/recovery.go)

Current state:

- Recovery can retry from a 鈥渟martest鈥?checkpoint
- Checkpoints can be restored into new workspaces
- Degraded checkpoints are marked and can be skipped

What is missing:

- Checkpoint fitness scoring beyond crude token-heavy heuristics
- Policy-based fork / rollback / clone as normal orchestration actions
- Session selection by task type
- Automated branch competition and merge
- Session policy attached to role definitions

Today, the session system is useful and real, but the coordinator still underuses it.

### 3. Memory governance is implemented as proposal-only, but memory mounting is still partial

Relevant files:

- [internal/types/types.go](E:/claude%20skill/agent-hub/internal/types/types.go)
- [internal/session/checkpoint.go](E:/claude%20skill/agent-hub/internal/session/checkpoint.go)
- [internal/coordinator/memory_review.go](E:/claude%20skill/agent-hub/internal/coordinator/memory_review.go)
- [internal/orchestrator/hub.go](E:/claude%20skill/agent-hub/internal/orchestrator/hub.go)

Aligned requirements now reflected:

- No role may auto-write memory
- Memory should be proposal-based
- Rejection should not fail the task
- Coordinator should explicitly approve memory writes
- Each proposal should have a review reason
- Approved memory refs should be hung back onto checkpoint lineage

What is still missing:

- Future session memory mounting exists, but retrieval/scoring is still simple and lineage-based
- Review policy is not yet backed by a structured sensitive-data scanner
- There is no cloud memory store

So the governance path is real, and the first approved-memory content delivery path exists, but retrieval policy and cloud durability remain partial.

## What Is Not Implemented Yet

### 1. Receptionist / persistent front desk follow-up intelligence

Status: `early working prototype`

Implemented baseline:

- persistent shell entrypoint via `--receptionist`
- natural-language work order creation
- intent classification for broad task classes
- workflow routing to DAG/pipeline templates
- async background work order execution inside the shell process
- state persistence and safe restart recovery
- task hall / task detail views
- natural-language task hall controls
- rule-based task Q&A for failure state, artifact refs, checkpoint refs, and recorded errors
- result mailbox summary for completed / failed / waiting / running / queued work orders
- foreground priority promotion plus priority-aware queued dispatch

What is still missing:

- Production push/OS notification delivery layer on top of the persisted notification cursor plus JSONL/webhook transport seams
- LLM-backed natural-language Q&A over full task history, branch tradeoffs, and checkpoint choice
- Production-grade OS/service supervision beyond the current opt-in Scheduled Task wrapper scripts
- priority scheduling beyond foreground marking and queued dispatch order
- a richer progress tracking API for external UI / monitor surfaces
- distributed/cloud run-ledger aggregation beyond the local `FileNodeRunLedger` adapter

This is no longer a missing layer, but it is still shallow compared with the desired receptionist.

### 2. Cloud SessionStore

Current store is still local JSON and local filesystem snapshots, but it is no longer only a manual end-of-run export or a hardcoded file path. `session.Store` now has a replaceable `SessionStoreBackend` seam, a local JSON adapter, mutation-time autosave, and runtime wiring through `SESSION_STORE_PATH` / `cfg.Session.Path`. Workspace snapshot bytes also go through a replaceable `WorkspaceSnapshotBackend` seam with a default local directory-copy adapter. Node execution facts also go through a replaceable `NodeRunLedger` seam with a local `FileNodeRunLedger` adapter wired by `NODE_RUN_LEDGER_PATH`.

Relevant local persistence:

- [memory-stores](E:/claude%20skill/agent-hub/memory-stores)
- [internal/session/persistence.go](E:/claude%20skill/agent-hub/internal/session/persistence.go)
- [internal/session/query.go](E:/claude%20skill/agent-hub/internal/session/query.go)
- [internal/session/workspace_snapshot_backend.go](E:/claude%20skill/agent-hub/internal/session/workspace_snapshot_backend.go)
- [internal/orchestrator/node_run_ledger.go](E:/claude%20skill/agent-hub/internal/orchestrator/node_run_ledger.go)
- [config/config.go](E:/claude%20skill/agent-hub/config/config.go)
- [.env.example](E:/claude%20skill/agent-hub/.env.example)

What is working:

- Session tree, checkpoint records, workspace snapshot refs, and memory review refs can autosave to a local JSON SessionStore file
- `SessionStoreBackend` abstracts `Load` / `Save` so a cloud adapter can replace the local JSON adapter without moving persistence back into workers, the coordinator, or DAG execution
- `WorkspaceSnapshotBackend` abstracts workspace snapshot `Capture` / `Restore`; DAG baseline capture, node restore, recovery restore, and output snapshot capture now use this adapter instead of hardcoding local snapshot copies in DAG logic
- tests prove `session.Store` can persist and reload through a fake backend adapter, not only through a filesystem path
- tests prove DAG execution can restore and capture workspaces through a fake workspace snapshot backend
- Hub wiring loads and autosaves through the configured `cfg.Session.Path`
- `SESSION_STORE_PATH` can redirect CLI session viewing/forking to another local SessionStore file
- SessionStore writes are serialized to avoid parallel DAG node autosave interleaving
- Local run results and work orders now carry `RunID` plus `NodeRunRecord` execution ledgers that can be correlated with checkpoint refs and artifacts
- `NodeRunLedger` abstracts `RecordNodeRun` / `ListNodeRuns`; `FileNodeRunLedger` provides a local JSON adapter that persists node execution facts outside `RunResult` and work orders without giving workers ownership of ledger writes
- `NODE_RUN_LEDGER_PATH` can redirect the local durable node-run ledger file

What is missing:

- Remote metadata store
- Cloud artifact/workspace snapshot store adapter
- Checkpoint registry
- Shared session recovery across machines
- Truly stateless workers across hosts
- Cloud-backed execution ledger storage, aggregation, and query APIs beyond the local `FileNodeRunLedger`

### 3. Service discovery / dynamic worker fleet / event-driven runtime

CloudWeGo comparison gaps remain large:

- No real agent discovery protocol
- No real distributed worker registration controller yet
- No event-driven session runtime
- No per-node worker launch scheduler
- No real cluster-level worker lifecycle control yet

Current runtime is still much closer to a bounded local worker pool than a swarm fabric. It now has a worker-layer `Pool.UpdateWorkers` seam that can replace the local dispatch roster at runtime, rebuild load balancing, normalize nil/duplicate workers, preserve busy in-flight counters, and expose read-only fleet snapshots. A file-backed `WorkerRosterController` can watch `WORKER_ROSTER_PATH` and feed desired settings to `WorkerLifecycleController`. A file-backed `WorkerRegistrationController` can watch `WORKER_REGISTRY_PATH`, treat live external heartbeats as desired worker state, expire stale registrations by TTL, apply empty live sets to retire all active registered workers, and prefer registration discovery over static rosters. `WorkerLifecycleController` builds workers before mutating the pool, removes retired workers from dispatch before teardown, treats worker names as stable identities rather than hot-swap slots, destroys or closes drained workers, and retries busy pending retirements on later ticks. That is a useful local service-discovery, heartbeat-registration, and lifecycle-reconcile bridge, but not yet real Docker/CubeSandbox provisioning or distributed scheduling.

### 4. MCP lifecycle and suite-style capability packaging

Current tools are mostly local registry-style tools, not full role-bound MCP/service capability packs. Role-level skill/MCP references now exist and flow through the execution contract, and worker-layer `MaterializedCapabilities` now gathers skill bindings, read-only skill contexts, local tools, MCP runtime context, and role capability flags before harness execution. Optional missing skills become unavailable context, while skills marked `required: true` fail closed before harness execution. A worker-layer `MCPManager` seam performs per-node acquire/release with redacted runtime context. Optional MCP failures become unavailable runtime context, while MCP refs marked `required: true` fail closed before harness execution. The default adapter launches nothing. An opt-in `LocalProcessMCPManager` can start allowlisted stdio MCP server processes per node, run a minimal `initialize` / `tools/list` / `tools/call` bridge, and mount namespaced MCP tools into harness execution. MCP process launch is now abstracted behind `MCPProcessLauncher`, and `SandboxProcessMCPManager` can run the same stdio MCP protocol through a sandbox-capable launcher. Wiring now chooses the sandbox manager for sandbox primary backends, so sandbox-backed nodes do not silently start host MCP processes. Pool defers MCP acquisition to `SandboxWorker` for sandbox workers, so the worker can mount MCP after the sandbox handle exists. `SandboxHandle` now provides a concrete FIFO-backed stdio bridge for CubeSandbox command execution, and the opt-in live CubeSandbox smoke passes through the envd path-proxy execution fallback.

Missing:

- Fuller MCP protocol coverage beyond the current minimal stdio tool bridge
- Skill / tool / MCP bundle packaging beyond declarative refs
- Process/runtime mounts beyond current local tool + MCP tool materialization
- Richer role-scoped visibility and policy enforcement at the worker boundary

## CloudWeGo Pattern-by-pattern Comparison

### Middleware onion chain

Status: `implemented baseline`

Evidence:

- [internal/middleware/middleware.go](E:/claude%20skill/agent-hub/internal/middleware/middleware.go)
- [internal/orchestrator/dag_engine.go](E:/claude%20skill/agent-hub/internal/orchestrator/dag_engine.go)

Assessment:

- Good direction
- Basic chain exists
- Not yet rich enough to be the full control-plane policy lattice

### Service discovery + load balancing

Status: `partial`

Evidence:

- [internal/worker/loadbalancer.go](E:/claude%20skill/agent-hub/internal/worker/loadbalancer.go)
- [internal/worker/pool.go](E:/claude%20skill/agent-hub/internal/worker/pool.go)

Assessment:

- There is local balancing
- There is now a local dynamic roster replacement seam behind `Pool.UpdateWorkers`
- There is now a file-backed local roster feed via `WORKER_ROSTER_PATH`
- There is now a file-backed local heartbeat registration feed via `WORKER_REGISTRY_PATH`
- There is now a local worker-layer lifecycle reconcile seam for desired worker builds, retired-worker drain/destroy, and pending-retirement retry
- There is still no distributed routing, remote registration protocol, or Docker/CubeSandbox container lifecycle controller

### Multi-layer circuit breaking

Status: `partial to strong skeleton`

Evidence:

- [internal/circuitbreaker/circuitbreaker.go](E:/claude%20skill/agent-hub/internal/circuitbreaker/circuitbreaker.go)

Assessment:

- The abstraction is good
- Runtime integration and policy sophistication still need work

### Event-driven runtime

Status: `mostly not implemented`

Assessment:

- Current orchestration is concurrent and dependency-aware
- It is not yet an event-loop-driven swarm runtime

### Zero-copy / JIT / high-performance messaging path

Status: `partial`

Assessment:

- No special work yet in this area
- Not urgent for Phase 1

### Suite capability packaging

Status: `not implemented`

Assessment:

- Role specs exist
- Worker-layer capability materialization exists for skills, local tools, MCP runtime context, and role capability flags
- Full suite-style capability packs do not

## Real Runtime Validation Notes

### Important bug fixed in this session

Fixed file:

- [internal/orchestrator/hub.go](E:/claude%20skill/agent-hub/internal/orchestrator/hub.go)

Fix:

- `NewHub()` now injects the session store into `DAGEngine` immediately

Reason:

- Latest source could panic during real DAG execution because `e.sessions` in `DAGEngine` was nil

### Validation status after the fix

Validation now uses the local Go binary directly:

```powershell
$env:GOCACHE='E:\claude skill\agent-hub\.gocache'
$env:GOMODCACHE='E:\claude skill\agent-hub\.gomodcache'
& 'E:\go\bin\go.exe' test ./...
```

Latest full verification: `go test -count=1 ./...` passed after the worker capability materialization / required skill fail-closed slice.

## Best Next Step

The next meaningful implementation step is:

### Phase 3: deepen the receptionist runtime and worker hand layer

Priority tasks:

1. Deepen sandbox-native node execution so sandbox is the real hand layer for all harness modes, not a host-orchestrated fallback
2. Harden external notification delivery for completed, blocked, and failed tasks by adding OS notifications and production retry/auth semantics on top of the persisted notification cursor plus JSONL/webhook transport seams
3. Productionize the current Scheduled Task wrapper into OS/service-level supervision with stronger health checks and restart observability
4. Extend Q&A from rule-based task refs into LLM-backed history, branch, checkpoint, and node-run-ledger reasoning
5. Introduce cloud SessionStore / artifact store / run-ledger adapters

Parallel execution-layer tasks remain important:

1. Keep improving `SandboxWorker` until sandbox is the default real hand layer, not a degraded fallback
2. Introduce cloud SessionStore / artifact store / execution-ledger adapters
3. Move from local worker pool semantics toward dynamic worker fleet scheduling

Acceptance criteria:

- each DAG node launches with an explicit input checkpoint
- node workspace is private and restored from snapshot
- sandbox upload clears remote `/workspace` before extraction, and used sandboxes are destroyed rather than reused
- sandbox backend can execute a full node, not just code snippets
- node emits a new checkpoint and workspace snapshot
- host workspace remains untouched during execution

## Bottom Line

Current `agent-hub` status:

- `DAG + checkpoint + session-tree direction`: strong; required-sandbox results are validated by the DAG control plane, failed worker results produce degraded failed checkpoints, failed dependencies block downstream nodes, and pipeline `agent_role` stages execute through explicit single-node DAGs with audit coverage against direct `Hub.Run()` bypass
- `observability / recovery auditability`: improved locally; `NodeRunRecord` now tracks per-node worker/backend/checkpoint/sandbox/degraded/recovery facts, persists through the local replaceable `FileNodeRunLedger`, and propagates through DAG, pipeline, work order rendering, and JSON export, but this is not yet a distributed control-plane log
- `sandbox as the true hand layer`: not finished, but explicit backend capability gating, per-node remote workspace cleanup, and no-reuse sandbox lifecycle are now guarded by tests and audit
- `dynamic worker fleet`: local roster replacement, file-backed roster feed, file-backed heartbeat registration feed, lifecycle reconcile/drain/destroy, pending-retirement retry, and fleet observability now exist behind worker-layer seams, but real distributed service discovery, remote worker registration, and Docker/CubeSandbox container lifecycle control remain missing
- `coordinator as runtime commander`: partial but improving
- `role capability refs`: worker-layer `MaterializedCapabilities` now resolves skills, local tools, MCP runtime context, and role capability flags; skills materialize as read-only prompt context with required skill fail-closed semantics; MCP refs reach a worker-layer lifecycle/process-launch seam with required fail-closed semantics; opt-in local stdio process launch plus minimal tool bridge exists; SandboxHandle has a FIFO-backed stdio launcher, envd execution fallback, and a passing opt-in live CubeSandbox smoke; fuller MCP protocol coverage and real capability-pack semantics are still missing
- `receptionist`: early working prototype with supervised daemon, status heartbeat, Scheduled Task wrapper scripts, persistent timeline, cursor event polling, JSONL/webhook notification transports, mailbox, Q&A, and priority seams, not final
- `cloud state + distributed worker swarm`: largely missing

The repository is now a serious local swarm prototype with the right architecture spine, a supervised background work-order daemon, daemon status heartbeat, opt-in Windows Scheduled Task wrapper scripts, persistent task timeline, cursor event polling, JSONL/webhook notification transports, task mailbox/Q&A, foreground priority, and a local node execution ledger. It is still not yet the fully decoupled, cloud-backed, always-on swarm system originally intended.
