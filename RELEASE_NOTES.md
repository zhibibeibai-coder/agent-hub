# Release Notes

## v0.1.0 - Local-First Framework Release

This first open-source release provides a runnable local framework for an
agent-swarm workbench:

- Receptionist task hall with approval, cancel, rerun, replace, summary, and
  session controls.
- DAG orchestration with ready-batch parallelism and checkpoint evidence.
- Local worker pool, sandbox, and worker-process contract slices.
- Worker-process queue, HTTP exchange, remote loop, heartbeat, discovery,
  supervision, and local launch lifecycle status synchronization.
- Worktree isolation with verification-gated merge behavior.
- Local SessionStore, HTTP SessionStore adapter, local semantic scorer, and
  checkpoint/session controls.
- Vault adapter seams, MCP secret materialization, and redaction tests.
- Product framework, code-size, showcase, and CI gates.

### Evidence Boundary

v0.1.0 is not a production cloud agent platform. It does not yet prove:

- Production Docker/CubeSandbox worker fleet behavior.
- Distributed discovery or production remote supervision.
- Managed cloud SessionStore.
- Managed cloud Vault with durable audit and live revocation.
- Full real-agent coding/review/research delivery quality.

See `docs/PRODUCT-GAP-GATE.md` and `docs/REVIEW-BASELINE.md` for the current
claim boundaries.

