# Receptionist Daemon

This document describes the low-side-effect unattended runner for receptionist work orders.

## Manual Daemon

Run the supervised work-order daemon directly:

```powershell
.\agent-hub.exe --work-order-daemon `
  --work-order-outbox .\memory-stores\work-order-events.jsonl `
  --work-order-webhook http://127.0.0.1:8787/work-order-events `
  --work-order-status-file .\memory-stores\work-order-daemon-status.json
```

The daemon claims safe queued work orders, resumes stale running work orders, writes notification events to JSONL when `--work-order-outbox` is provided, POSTs notification batches when `--work-order-webhook` is provided, and writes queue/health summary JSON when `--work-order-status-file` is provided.

The status JSON is intentionally a lightweight observation index. It includes queue counts, `next_event_sequence`, active task summaries (`queued`, `running`, `waiting`, `failed`, and `interrupted`), node run/checkpoint counts, last heartbeat, the latest bounded timeline events, and a `worker_fleet` snapshot with pool metrics, worker names, backend support, backend-blind compatibility, and in-flight counts. It is suitable for dashboards or monitors that need to answer 鈥渨hat is still moving?鈥?without loading the full work-order store.

## Local Worker Roster

Set `WORKER_ROSTER_PATH` to let the worker layer watch a local JSON roster and update the dispatch pool without restarting the daemon:

```json
{
  "workers": [
    {"name": "coder-a", "type": "goroutine"},
    {"name": "sandbox-a", "type": "sandbox"}
  ]
}
```

`WORKER_ROSTER_POLL` controls the polling interval, defaulting to `5s`. The controller lives in `internal/worker` and hands desired worker settings to `WorkerLifecycleController`. The lifecycle controller builds desired workers through the worker registry before touching the live pool, removes retired workers from dispatch through `Pool.UpdateWorkers()`, then drains and destroys or closes retired workers. Worker names are treated as stable identities: a same-name desired worker keeps the current active worker instance, and reusing a name while an old same-name worker is still pending retirement fails until the old worker drains. Busy retired workers are reported as `worker_retire_pending`, remain visible in the worker-fleet in-flight snapshot, and are retried on later unchanged roster ticks until they can be destroyed safely. Bad JSON, unknown worker types, empty rosters, unavailable sandbox settings, or roster entries that violate `--no-sandbox` / `sandbox_required` policy are reported and the existing worker pool is left intact.

This is a local service-discovery and lifecycle-reconcile bridge, not a Docker/CubeSandbox provisioning controller. Future Docker/CubeSandbox service discovery should feed the same worker-layer seam rather than letting receptionist, coordinator, or DAG code mutate the pool or destroy workers.

## Local Worker Registry

Set `WORKER_REGISTRY_PATH` when an external launcher or future Docker/CubeSandbox controller writes worker heartbeat registrations:

```json
{
  "workers": [
    {
      "name": "remote-coder-a",
      "type": "goroutine",
      "last_heartbeat": "2026-06-09T12:00:00Z"
    },
    {
      "name": "remote-sandbox-a",
      "type": "sandbox",
      "last_heartbeat": "2026-06-09T12:00:00Z"
    }
  ]
}
```

`WORKER_REGISTRY_POLL` controls registry polling, defaulting to `5s`. `WORKER_REGISTRY_TTL` controls heartbeat expiry, defaulting to `30s`. Live registrations are converted to desired workers inside `internal/worker`, sorted for stable reconcile, and applied through `WorkerLifecycleController.ApplyDiscovered()`. Stale or malformed heartbeat timestamps are treated as expired. If no live registrations remain, the controller applies an empty desired set and retires active workers through the lifecycle seam.

When `WORKER_REGISTRY_PATH` is configured, it takes precedence over `WORKER_ROSTER_PATH`. Only one desired-state discovery source should drive the pool at a time.

## Notification Transports

The daemon can export the same cursor-based work-order notification stream through multiple observation transports:

- `--work-order-outbox <path>` appends JSONL records and uses `--work-order-outbox-cursor <path>` or `<outbox>.cursor`.
- `--work-order-webhook <url>` POSTs batches to an HTTP endpoint and uses `--work-order-webhook-cursor <path>` or `memory-stores/work-order-webhook.cursor`.
- `--work-order-outbox-poll <duration>` controls both JSONL and webhook polling.

Webhook requests use this payload shape:

```json
{
  "type": "work_order_notifications",
  "count": 2,
  "events": [
    {
      "sequence": 1,
      "cursor": "seq:1",
      "task_id": 7,
      "goal": "example",
      "at": "2026-06-08T00:00:00Z",
      "kind": "status",
      "status": "completed"
    }
  ]
}
```

The notification cursor advances only after successful delivery. JSONL write errors and non-2xx webhook responses are logged as daemon observation errors and do not fail or block work-order execution.

## Windows Scheduled Task

The repository includes opt-in current-user Scheduled Task scripts. They are not run automatically.

Register:

```powershell
.\scripts\register-work-order-daemon-task.ps1
```

Start immediately:

```powershell
Start-ScheduledTask -TaskName AgentHubWorkOrderDaemon
```

Unregister:

```powershell
.\scripts\unregister-work-order-daemon-task.ps1
```

The task runs [scripts/run-work-order-daemon.ps1](../scripts/run-work-order-daemon.ps1), which writes:

- daemon log: `memory-stores/work-order-daemon.log`
- notification outbox: `memory-stores/work-order-events.jsonl`
- notification cursor: `memory-stores/work-order-events.jsonl.cursor`
- daemon status: `memory-stores/work-order-daemon-status.json`

## Boundaries

- The scripts only launch the existing receptionist work-order daemon.
- The scripts do not bypass work-order approval gates.
- The daemon still only auto-runs safe queued or stale-running tasks.
- The notification outbox is an export seam, not a memory write path or coordinator decision path.
- The webhook transport is also an export seam; it must not schedule work, approve memory, or mutate session state.
- The status file is an observation seam, not a scheduler or execution control path.
- The worker roster file is an input to the worker layer only; it does not approve work, mutate sessions, or make coordinator decisions.
- Retired-worker drain and destroy belongs to `internal/worker`; receptionist, coordinator, DAG, and pipeline code must not own worker destruction.
- Production OS notifications and hardened external delivery are still future layers on top of the current JSONL/webhook transports.
