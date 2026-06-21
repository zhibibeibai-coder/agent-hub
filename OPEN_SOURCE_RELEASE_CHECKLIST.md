# Open Source Release Checklist

Use this checklist before pushing Agent Hub to a public GitHub repository.

## Repository Scope

- Release from the `agent-hub/` directory, not the parent workspace.
- Keep `agent-hub/` as its own Git repository.
- Before the first public push, make sure the `go.mod` module path matches the
  final GitHub repository path.
- Do not commit local runtime state, build outputs, release archives, or Go
  caches.

Expected ignored paths include:

- `.gocache/`
- `.gomodcache/`
- `.tmp/`
- `tmp/`
- `outputs/`
- `memory-stores/`
- `vendor/`
- `*.exe`
- `*.zip`
- `*.sha256`

## Required Local Checks

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-framework.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-code-size.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-open-source-release.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-push-ready.ps1 -SelfTest
$env:GOCACHE = Join-Path $PWD ".gocache"
$env:GOMODCACHE = Join-Path $PWD ".gomodcache"
go test -count=1 ./...
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-showcase.ps1 -SkipFull
```

When the final GitHub repository is known, also run:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\set-module-path.ps1 -RepoUrl <github-repo-url>
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\set-module-path.ps1 -RepoUrl <github-repo-url> -Apply
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-open-source-release.ps1 -ExpectedModule github.com/<owner>/<repo>
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-push-ready.ps1 -RepoUrl <github-repo-url>
```

The default showcase check does not rerun live CubeSandbox smokes. Do not make
fresh live-environment claims without fresh opt-in PASS transcripts.

## Public Claim Boundary

Agent Hub v0.1 is a local-first framework release. It includes local evidence
for receptionist workflows, DAG orchestration, worker-process exchange,
heartbeat, discovery, supervision, launch lifecycle status synchronization,
worktree isolation, SessionStore/Vault adapter seams, and showcase gates.

Do not claim:

- Production Docker/CubeSandbox worker fleet.
- Distributed discovery service.
- Production remote process supervision.
- Managed cloud SessionStore.
- Managed cloud Vault with durable audit and live revocation.
- Full real-agent coding/review/research delivery quality.

## Push Steps

Set repository-local Git identity:

```powershell
git config user.name "<name>"
git config user.email "<email>"
git remote add origin <github-repo-url>
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-push-ready.ps1 -RepoUrl <github-repo-url>
```

Commit and push:

```powershell
git commit -m "Initial open-source release"
git push -u origin main
```
