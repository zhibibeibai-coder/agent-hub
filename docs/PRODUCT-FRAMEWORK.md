# Product Framework

This document is the development contract for Agent Hub. It keeps the team on a
framework-first path: build the whole swarm skeleton, then deepen each module.

## Product Promise

Agent Hub is a receptionist-led agent swarm workbench. The user speaks to one
front desk, approves one plan, and the system dispatches the work to many
isolated agents and workers.

The promise is not "one fake agent role-plays everything." The promise is a
coordinator, a task DAG, disposable workers, durable session memory, credential
boundaries, and runnable evidence.

### 1. Receptionist

- Accept user goals.
- Ask for missing requirements when needed.
- Render a concrete work order plan.
- Wait for whole-plan approval.
- Provide task hall controls: approve, reject, cancel, rerun, replace,
  summarize, fork, rollback, and clone.

### 2. Coordinator and DAG

- Convert approved work orders into DAG nodes.
- Keep dependencies explicit.
- Run independent nodes in parallel.
- Preserve node checkpoints, artifacts, and run evidence.
- Support software and Deep Research flows as first-class examples.

### 3. Worker Fleet

- Treat workers as disposable hands, not durable brains.
- Keep worker health, readiness, drain, retire, logs, and artifacts observable.
- Prefer one fresh sandbox/container per task node for the first production
  shape.
- Current local worker-process recovery is framework evidence only; it is not a
  production Docker/CubeSandbox fleet.

### 4. SessionStore and Memory

- Keep SessionStore as the durable task memory seam.
- Support fork, rollback, clone, and smartest-state selection.
- Keep current local semantic scorer honest as `local_semantic_scorer_v1`.
- Feed token/model policy from checkpoint metrics, user feedback, and quality
  evidence instead of treating model choice as static config.
- Do not call the adapter a managed cloud SessionStore until a real deployment
  proves durability, access control, and recovery.

### 5. Tools, Vault, and Safety

- Bind tools to agent roles and worker capabilities.
- Keep Vault refs as the credential boundary.
- Resolve secrets only at execution edges.
- Do not persist raw secrets in queues, logs, artifacts, or status files.
- Do not claim cloud Vault until scoped injection, revocation, and durable audit
  are proven with a real backend.

### 6. Evidence and Review Gates

- Default checks must prove framework integrity, code size, and focused behavior.
- Live CubeSandbox claims require current opt-in PASS transcripts.
- Fake harnesses can prove architecture, not production quality.
- Real coding/review/test quality needs real tools, real review artifacts, and
  acceptance evidence on a non-fixture repository.

## Build Order

1. Keep the receptionist vertical slice usable end to end.
2. Complete worker fleet and provisioning framework modules.
3. Deepen SessionStore, Vault, and semantic smartest integrations.
4. Replace fake quality demos with real agent/tool executions.
5. Package only after tests and evidence boundaries are current.

## Review Rule

Before accepting a change, verify:

- It moves the agent swarm product frame forward.
- It has runnable evidence, not only a document or YAML shape.
- It does not overclaim cloud, production, live CubeSandbox, Vault, SessionStore,
  or coding/review/test quality.
- New functional code and workflow definitions are split into focused files,
  with `scripts/check-code-size.ps1` enforcing the 300-line review gate for
  non-legacy Go, script, workflow, DAG, and pipeline files.
