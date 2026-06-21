# Product Capabilities

This file is the short capability map for Agent Hub. It complements
`PRODUCT-FRAMEWORK.md` with a reviewable module checklist.

## Capability Map

| Capability | Target | Current Evidence | Gap |
| --- | --- | --- | --- |
| Receptionist | One user entry, plan, approval, task hall | Task hall tests, approval/rerun/cancel/session controls | Product demo polish |
| Coordinator DAG | Explicit dependencies, parallel nodes, checkpoints | DAG engine tests and software/deep-research smokes | Production retry and repair policy |
| Worker Fleet | Disposable sandbox/container workers with health and recovery | Local pool, sandbox smokes, worker-process queue/daemon recovery, authenticated HTTP exchange, remote loop, heartbeat/drain/discovery/status-visible supervisor snapshot | Production Docker/CubeSandbox fleet |
| Provisioning | Create, admit, retire, and recover workers automatically | Launch controller, registry heartbeat, lifecycle status, local queue wiring, pull/complete loop, remote health/drain/expiry states, worker-process lifecycle sync | Remote worker/container controller |
| SessionStore | Durable memory, fork, rollback, clone, smartest state | Local/HTTP adapter, local semantic scorer | Managed cloud service and global scorer |
| Vault and Safety | Scoped secrets, injection, revocation, audit, no leaks | HTTP adapter, MCP injection seam, redaction tests | Cloud Vault and live revocation |
| Software Quality | Real coding/review/test with acceptance evidence | Tiny real Go fixture slices and worktree gates | Non-fixture real agent/tool demo |
| Research Quality | Real source retrieval, synthesis, report, and material bundle | Fake-harness Deep Research smoke with branch checkpoints | Live/non-fixture research demo |

## Framework Priority

1. Keep every capability visible in the product frame.
2. Prefer small modules and tests over large mixed files.
3. Add runnable evidence before upgrading a claim.
4. Keep local, fake, opt-in live, and production evidence separate.

## Next Slices

- Worker fleet: distributed discovery service and production supervision for real remote workers.
- Provisioning: controller state machine for long-running workers.
- SessionStore: managed-service deployment contract and recovery checks.
- Vault: durable audit and live revocation contract.
- Software quality: one non-fixture software task with review artifacts.
- Research quality: one non-fixture Deep Research task with source evidence.
