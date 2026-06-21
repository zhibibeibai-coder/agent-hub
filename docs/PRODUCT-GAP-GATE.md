# Product Gap Gate

This gate tracks the gap between the current local showcase and the intended
agent swarm product. Passing tests, status fields, skipped smoke tests, and
local fake harness evidence do not by themselves satisfy this gate.

## Target

The product target is a receptionist-led agent swarm where one user approval can
dispatch a DAG to real isolated workers, preserve task memory outside workers,
and prove cancellation, release, checkpoint reuse, credential boundaries, and
delivery quality with runnable evidence.

## Current Hard Gaps

1. Real Docker/CubeSandbox worker fleet is not productionized.
   Evidence today: local pool, registry/heartbeat seams, launch request/status
   files, worker process contract/admission gates, file-backed worker process
   queue/daemon CLI, fake runtime tests, and opt-in live CubeSandbox smokes.
   Missing proof: long-running isolated worker processes/containers with health,
   discovery, execution, retirement, and failure recovery.

2. Automatic provisioning controller is incomplete.
   Evidence today: `WorkerLaunchController`, backend routing, registry heartbeat
   writer, sandbox provision probe, launch lifecycle status, and a worker-process
   launcher that turns a launch request into a v1 registry heartbeat, daemon
   status, and a file-queued worker-process task with session/checkpoint/workspace
   refs. `WireHubAndPool` can now route configured goroutine launch requests
   into that worker-process queue via `WORKER_PROCESS_QUEUE_PATH` while keeping
   sandbox launch requests on the CubeSandbox provision-gated path.
   Worker-process registry entries are lifecycle/status evidence for the queued
   daemon path and are not admitted into the local Pool, so one queued task does
   not also become a directly dispatched Pool worker.
   Code-level dispatch-triggered sandbox provisioning now proves:
   missing sandbox worker -> launch request -> provisioning-gated registry
   heartbeat -> pool admission -> node execution -> TTL retirement -> destroy
   hook -> retired launch status. A small authenticated HTTP pull/complete
   exchange, remote loop, registry heartbeat/drain skeleton, discovery
   snapshot, local supervisor report, and receptionist status JSON visibility
   now prove a
   worker can claim over an HTTP boundary, execute through the worker-process
   contract, complete with the existing claim-attempt/result validation, report
   healthy/unhealthy v1 worker-process heartbeats, skip new claims while
   draining, retire on context cancellation, classify registry entries as
   ready/draining/retired/expired/invalid, and surface ready/expired/invalid
   transitions to a local supervision report visible in the work-order status
   file. When `WORKER_LAUNCH_STATUS_PATH` is configured, that local report can
   also sync worker-process ready/draining/expired/retired/invalid states into
   launch lifecycle records. Missing proof: the same
   lifecycle with a long-running remote worker process/container, strong worker
   identity, distributed discovery, production health checks, production
   supervision, and recovery beyond the local control-plane slice.

3. Live CubeSandbox cancellation/release, two-worker concurrency, and launch
   provisioning now have a current local VM/API proof bundle.
   Evidence today: `docs/CUBESANDBOX-LIVE-PROOF-20260610.md` records PASS
   transcripts for live parallel, live cancellation/release, and live launch
   provisioning.
   Missing proof: production-grade worker fleet behavior beyond the local VM/API
   gates, including long-running worker/container health, discovery, and recovery.

4. SessionStore has local file and HTTP backend seams, but is not
   cloud-managed.
   Evidence today: `SessionStoreBackend`, `FileSessionStoreBackend`, and
   `HTTPSessionStoreBackend`; focused tests prove HTTP save/reload across store
   instances, bearer-token authorization, ETag conflict detection, environment
   overrides, and runtime wiring through `SESSION_STORE_URL` /
   `SESSION_STORE_TOKEN`.
   Missing proof: a real managed cloud SessionStore deployment with durability
   guarantees, operational recovery, access controls, and SLA-backed
   concurrent mutation behavior.

5. Smartest state is now a local semantic scorer, not cloud/global smartest.
   Evidence today: `selection_scope: local_semantic_scorer_v1`, with scoring
   based on success, feedback, duration, goal-to-output fit, task result
   evidence, artifact refs, approved memory proposals, memory refs, checkpoint
   lineage, degradation, and token count as a weaker tie-break signal.
   Missing proof: external quality signals, cross-run semantic evaluation,
   cloud SessionStore integration, and production feedback loops.

6. Vault has scoped remote adapter and MCP runtime injection seams, but is not
   cloud Vault.
   Evidence today: redacted process/MCP env ref inventory, refs-only worker
   process contract checks, worker-process queue/result persistence redaction
   that keeps `vault://...` refs but removes obvious raw secret values,
   `vault://<scope>/<name>` parsing, HTTP resolve and revoke calls, bearer-token
   authorization, fail-closed cross-scope rejection, audit event emission for
   allowed/denied resolve and revoke attempts, and MCP runtime env
   materialization that resolves `vault://` refs immediately before local or
   sandbox MCP process launch. Missing Vault backend or cross-scope refs fail
   closed before launching the MCP process.
   Missing proof: a real cloud Vault backend, scoped secret injection into live
   long-running workers beyond the MCP runtime seam, revocation propagation
   across running workers, durable audit storage, and no-secret-log guarantees
   across real worker execution.

7. Production coding/review/test quality is only partially proven.
   Evidence today: test-local software DAGs, fake harnesses, worktree isolation,
   verification-gated merge tests, a worker-layer real Go repository slice, and
   a task-hall `/approve -> dag:software-watch` real Go slice where a coding
   harness fixes source in an isolated worktree, `go test ./...` gates
   auto-merge, and a tester node runs real `go build ./...`, `go vet ./...`,
   and `go test ./...` through the worker `CommandRunner`.
   Missing proof: real agent coding/review/test run on a non-fixture repository
   with model/tool execution, review artifacts, acceptance criteria, and final
   delivery quality evidence.

## P0 Iteration Order

1. Live CubeSandbox proof bundle.
   Current local VM/API transcripts are preserved in
   `docs/CUBESANDBOX-LIVE-PROOF-20260610.md` for:
   - `AGENT_HUB_RUN_CUBESANDBOX_PARALLEL_SMOKE=1`
   - `AGENT_HUB_RUN_CUBESANDBOX_CANCEL_SMOKE=1`
   - `AGENT_HUB_RUN_CUBESANDBOX_PROVISION_SMOKE=1`
   Any future claim refresh must include env gate, command, PASS line, sandbox IDs,
   create/destroy/release stats, and no leaked secrets.

2. Provisioning vertical slice.
   Current code-level slice covers a missing sandbox worker causing:
   `Pool.Dispatch` -> launch request -> provisioning-gated registry heartbeat ->
   pool admission -> node execution -> TTL retirement -> destroy hook -> retired
   launch status. It also has a fail-closed provisioning failure path. Next
   proof must move this from local control-plane/test workers to a real
   long-running remote worker process/container lifecycle.

3. Worker fleet contract.
   Define a small worker process/container contract: heartbeat schema, accepted
   task schema, health/readiness, drain/retire, logs/artifacts, and secret
   injection boundaries. Current code also fails closed for registry workers
   that declare `agent-hub-worker-process-v1` without `health=healthy` and
   `readiness=ready`, and has a Pool-dispatchable worker process envelope
   adapter plus file-backed worker process queue that rejects missing task refs,
   artifact refs, or worker log refs and records claim/result state. The local
   queue now has opt-in claim lease timeout/reclaim, claim attempt tracking, and
   stale completion rejection, so a task claimed by a dead worker can return to
   pending and be completed by a healthy worker without the older claim
   overwriting the result. A local `--worker-process-daemon --worker-process-once`
   CLI path can now consume one file-queued task, write registry/status JSON,
   and persist result/log artifact refs through the same contract; the CLI also
   exposes `--worker-process-claim-timeout` for expired-claim reclaim.
   `WORKER_PROCESS_AUTO_DAEMON=1` / `worker_process.auto_daemon` can opt the
   launch controller into an in-process local worker-process runner that consumes
   its queued launch task immediately after enqueue and persists result/log
   artifact refs while keeping `type=worker-process` registry entries out of
   Pool admission.
   `WorkerProcessLauncher` connects the launch controller to this local
   transport by enqueueing a contract-valid task and writing ready v1 worker
   metadata for lifecycle/status tracking, and runtime wiring can select it for
   configured goroutine launch provisioning. Those `type=worker-process`
   registry entries stay out of Pool admission; execution belongs to the
   file-queue daemon path.
   The file queue now redacts obvious raw secret values from persisted specs and
   results while preserving `vault://...` refs, and the local worker-process
   artifact path redacts secret-looking output before writing `result.txt`.
   The long-running CLI daemon loop now stays alive across recoverable local
   queue errors, writes unhealthy status while the queue is corrupt, and resumes
   execution after the queue is repaired. This is local daemon recovery evidence,
   not remote process supervision. Keep implementation files focused and under
   300 lines where possible; `scripts/check-code-size.ps1` enforces this for new
   non-legacy Go/script files.

4. Semantic smartest scorer.
   Keep improving the local `local_semantic_scorer_v1` beyond token count:
   incorporate stronger quality signals, role/task fit, and cross-run feedback.
   Current tests prove failed high-token checkpoints do not win, positive or
   negative feedback can change the selected candidate, goal-fit and structured
   task-result evidence can beat token-heavy empty output, and artifact refs plus
   approved memory proposals improve checkpoint selection.

5. Remote SessionStore adapter.
   Keep the HTTP backend conservative: test restart/reload behavior, bearer
   tokens, ETag conflict handling, and runtime config wiring. Do not call it a
   cloud-managed SessionStore until a real managed service, credentials model,
   durability target, and recovery procedure are proven.

6. Real quality demo.
   Pick one small repository task and run the full software DAG with real
   harness/model/tool execution, worktree isolation, review/test artifacts, and
   acceptance evidence. Current worker-layer and task-hall real-Go slices prove
   real command execution and verification-gated merge on tiny fixture repos,
   but do not yet prove a full product demo with real agent reasoning/review.
   Do not use fake harness evidence for this claim.

## Claim Rules

- Do not claim production fleet until a worker process/container can be created,
  discovered, run a real task, and retire with evidence.
- Do not claim worker process contract completion from DTO validation alone;
  unsupported contract versions must stay rejected or invalid, Pool-admitted
  sandbox/goroutine v1 workers must stay `healthy` and `ready`, and task/result
  envelope validation must remain on the dispatch path for contract workers.
  Worker-process lifecycle registrations may report `ready`, `draining`, or
  `retired` because they are status-only and not Pool-admitted. File-backed task queues prove only the
  local transport state machine, including opt-in expired-claim recovery and
  stale completion rejection. The local worker-process daemon CLI and opt-in
  in-process auto-daemon path prove runnable local file-queued task execution,
  not production distributed worker transport or a Docker/CubeSandbox fleet. The
  authenticated HTTP exchange, remote loop, registry heartbeat/drain skeleton,
  discovery snapshot, local supervisor report, and work-order status visibility
  prove pull/complete DTOs can cross an HTTP boundary
  while preserving stale-completion, invalid-result, canceled-completion,
  bearer-token access, healthy/unhealthy heartbeat, draining, retired-state, and
  expired-state visibility; they do not prove strong worker identity,
  distributed discovery, production leasing, or production remote process
  supervision. Worker-process supervision-to-launch-status sync proves local
  lifecycle/status bookkeeping for ready, draining, expired, retired, and
  invalid registrations; it does not prove remote process termination, restart,
  or production supervision. The worker-process launcher and runtime wiring
  prove controller-to-local-queue provisioning wiring and launch lifecycle/status
  tracking. Worker-process registrations may report `draining` or `retired`
  readiness for lifecycle/status tracking because they are not Pool-admitted;
  sandbox/goroutine Pool workers that declare the v1 contract still fail closed
  unless they are `healthy` and `ready`. The local daemon loop recovery test
  proves the process can survive a repaired file-queue error, but it still does
  not prove local Pool execution or remote process supervision.
- Do not claim live CubeSandbox concurrency, cancellation/release, or
  provisioning without current PASS transcripts.
- Do not claim cloud SessionStore or cloud Vault from adapter seams alone. The
  HTTP SessionStore backend and HTTP Vault backend are remote adapter surfaces,
  not proof of a managed cloud service.
- Do not claim cloud/global semantic smartest while the selector is the local
  `local_semantic_scorer_v1`; it is a local evidence scorer, not a completed
  managed SessionStore intelligence layer.
- Do not claim production-grade coding/review/test quality from fake harnesses,
  fixture-only DAGs, or the tiny real-Go task-hall slices alone.
