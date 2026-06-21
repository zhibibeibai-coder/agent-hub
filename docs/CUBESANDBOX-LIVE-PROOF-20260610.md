# CubeSandbox Live Proof - 2026-06-10

This report preserves the current live CubeSandbox proof bundle required by
`docs/PRODUCT-GAP-GATE.md`.

It proves three opt-in live gates on the current local VM/API environment. It
does not prove a production worker fleet, cloud managed agents, cloud
SessionStore, cloud Vault, or production-grade coding/review/test quality.

## Environment

- `CUBE_API_URL`: `http://192.168.104.129:3000`
- `CUBE_TEMPLATE_ID`: `tpl-2e952e0e8f7d4668bf6961fe`
- `CUBE_API_KEY`: set, not printed
- Pre-run health: `{"status":"ok","sandboxes":0}`
- Post-run health: `{"status":"ok","sandboxes":0}`

## Parallel Two-Worker Gate

Command:

```powershell
$env:AGENT_HUB_RUN_CUBESANDBOX_PARALLEL_SMOKE='1'
& 'E:\go\bin\go.exe' test -count=1 ./internal/worker -run TestCubeSandboxDAGSiblingsRunOnTwoLiveSandboxWorkersConcurrently -v
```

Evidence:

```text
2026/06/10 21:50:44 [sandbox-factory] created d7963b7db7734da68a3626538b156ed6 in 349ms
2026/06/10 21:50:44 [sandbox-factory] created ab687f06a49047d082162a7e8ee96037 in 352ms
[research_a] pool(1/2) completed in 3.1812918s (model: live-cubesandbox, tokens: 1, backend: sandbox, checkpoint: ckpt-009)
[research_b] pool(0/2) completed in 3.1902936s (model: live-cubesandbox, tokens: 1, backend: sandbox, checkpoint: ckpt-012)
2026/06/10 21:50:47 [sandbox-factory] destroyed ab687f06a49047d082162a7e8ee96037 (lifetime: 4s)
2026/06/10 21:50:47 [sandbox-factory] destroyed d7963b7db7734da68a3626538b156ed6 (lifetime: 4s)
sandbox-a factory stats: map[string]interface {}{"active":0, "created":1, "destroyed":1, "failed":0, "peak_concurrent":1, "warm_pool":0}
sandbox-b factory stats: map[string]interface {}{"active":0, "created":1, "destroyed":1, "failed":0, "peak_concurrent":1, "warm_pool":0}
--- PASS: TestCubeSandboxDAGSiblingsRunOnTwoLiveSandboxWorkersConcurrently (4.24s)
PASS
```

## Cancellation/Release Gate

Command:

```powershell
$env:AGENT_HUB_RUN_CUBESANDBOX_CANCEL_SMOKE='1'
& 'E:\go\bin\go.exe' test -count=1 ./internal/worker -run TestWorkOrderRunnerCancelReleasesLiveCubeSandboxWorker -v
```

Evidence:

```text
2026/06/10 21:52:34 [sandbox-factory] created f14a9845b4554f8780ea4c726b6c8ac2 in 355ms
live CubeSandbox cancel smoke acquired sandbox f14a9845b4554f8780ea4c726b6c8ac2
Post "http://192.168.104.129:3000/sandboxes/f14a9845b4554f8780ea4c726b6c8ac2/commands": context canceled
2026/06/10 21:52:35 [sandbox-factory] destroyed f14a9845b4554f8780ea4c726b6c8ac2 (lifetime: 1s)
sandbox-live-cancel factory stats: map[string]interface {}{"active":0, "created":1, "destroyed":1, "failed":0, "peak_concurrent":1, "warm_pool":0}
--- PASS: TestWorkOrderRunnerCancelReleasesLiveCubeSandboxWorker (2.06s)
PASS
```

## Provisioning Gate

Command:

```powershell
$env:AGENT_HUB_RUN_CUBESANDBOX_PROVISION_SMOKE='1'
& 'E:\go\bin\go.exe' test -count=1 ./internal/worker -run TestLiveCubeSandboxLaunchRequestProvisionsBeforeRegistryHeartbeat -v
```

Evidence:

```text
CubeSandbox connected - dynamic per-task MicroVM lifecycle enabled
2026/06/10 21:53:07 [sandbox-factory] created 1fa172d786734c5ebf901683268eadc7 in 336ms
2026/06/10 21:53:08 [sandbox-factory] destroyed 1fa172d786734c5ebf901683268eadc7 (lifetime: 1s)
sandbox-provisioner factory stats: map[string]interface {}{"active":0, "created":1, "destroyed":1, "failed":0, "peak_concurrent":1, "warm_pool":0}
live provision registry admitted worker=launch-sandbox_provision-sandbox-req-live-sandbox-provision sandbox_id=1fa172d786734c5ebf901683268eadc7 launch_request=req-live-sandbox-provision
--- PASS: TestLiveCubeSandboxLaunchRequestProvisionsBeforeRegistryHeartbeat (1.20s)
PASS
```

## Claim Boundary

This proof upgrades the previous status from "opt-in gates exist but are not
proven" to "the three live CubeSandbox gates passed on this local VM/API
environment on 2026-06-10".

It still does not prove:

- a production Docker/CubeSandbox worker fleet
- a long-running remote worker process lifecycle
- cloud SessionStore
- cloud Vault
- semantic smartest
- real production coding/review/test quality
