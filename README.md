# Agent Hub v0.1

Agent Hub v0.1 is a local-first agent swarm workbench. It gives you a
receptionist-style task entry point, DAG orchestration, worker execution,
session/checkpoint records, artifacts, worktree isolation, and focused showcase
checks in one runnable package.

If you are struggling with multi-agent collaboration in your own project, this
project may be a useful reference point.

This is the first formal local product release, not the final cloud-managed
agents platform. The package is meant to be usable, inspectable, and honest
about what is proven today.

## What Works Today

- Receptionist task hall for proposed plans, approval, cancel, rerun, replace,
  summary, and session controls.
- DAG execution with ready-batch parallelism and node evidence.
- Local worker pool paths for goroutine, sandbox, and worker-process contract
  slices.
- Worktree or branch isolation with verification-gated merge behavior.
- Session checkpoints, local semantic smartest selection, memory refs, and
  artifact refs.
- Focused software and Deep Research showcase smokes.
- Local/HTTP adapter seams for SessionStore and Vault, with tests for the
  adapter behavior.
- Opt-in CubeSandbox proof transcripts for the current local VM/API environment.

## Boundaries

Do not describe v0.1 as a complete cloud platform. These are still future work:

- Production Docker/CubeSandbox worker fleet.
- Full automatic provisioning controller for long-running remote workers.
- Managed cloud SessionStore.
- Managed cloud Vault with live revocation across all worker types.
- Full production coding/review/test quality with real model/tool execution.

The strict evidence boundary lives in:

- `docs/PRODUCT-FRAMEWORK.md`
- `docs/PRODUCT-GAP-GATE.md`
- `docs/REVIEW-BASELINE.md`
- `docs/CUBESANDBOX-LIVE-PROOF-20260610.md`

## Quick Start

From the extracted package or repo root:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\run.ps1 -Sessions
```

Build manually:

```powershell
go build -o agent-hub.exe ./cmd/hub
```

Run focused showcase checks:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-showcase.ps1 -SkipFull
```

Run the product framework, code-size, and open-source release gates:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-framework.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-code-size.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-open-source-release.ps1
```

Run full default verification:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-showcase.ps1
```

The default checks do not enable live CubeSandbox smokes. Those remain opt-in
gates and must include fresh PASS transcripts before making live-environment
claims.

## Common Commands

```powershell
.\agent-hub.exe --sessions
.\agent-hub.exe --pipeline .\pipelines\science-paper.yaml "LoRA vs QLoRA comparison"
.\agent-hub.exe --watch . --pipeline .\pipelines\software-watch-feature.yaml
```

## Configuration

Copy `.env.example` to `.env` and fill in only the keys or endpoints you need.
Local state defaults to the package-local `memory-stores` directory unless an
environment variable points somewhere else.

## Showcase Materials

Start with:

- `docs/AGENT-HUB-SHOWCASE-PACK.md`
- `docs/AGENT-HUB-SHOWCASE-STATUS.md`
- `docs/AGENT-HUB-EVIDENCE-MATRIX.md`
- `docs/AGENT-HUB-ROADMAP.md`

## Release Positioning

v0.1 is the first formal local release: good enough to package, run, inspect,
and demo. The next iterations should harden the worker fleet, provisioning
controller, Vault/SessionStore deployment story, and real software delivery
quality evidence.

## License

MIT. See `LICENSE`.
