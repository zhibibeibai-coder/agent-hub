# Contributing

Agent Hub is early-stage and local-first. Contributions are welcome when they
preserve the evidence boundaries in `docs/PRODUCT-GAP-GATE.md` and keep changes
small enough to review.

## Development Checks

Run these before opening a pull request:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-framework.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-code-size.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-open-source-release.ps1
go test -count=1 ./...
```

For a quick product smoke:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\check-showcase.ps1 -SkipFull
```

Live CubeSandbox smokes are opt-in and should only be used when the local
environment is configured for them.

## Code Shape

- Prefer focused files under 300 lines for new behavior. The code-size gate
  covers Go, scripts, workflow YAML, DAGs, and pipeline YAML, with only
  explicit legacy allowances.
- Keep local, fake, opt-in live, and production evidence separate.
- Do not upgrade documentation claims without runnable evidence.
- Keep secrets out of source, logs, queue files, result records, and examples.
- Add tests at the boundary where behavior is claimed.

## Pull Request Notes

Please include:

- What product capability the change advances.
- What evidence or test covers the claim.
- Any remaining local-only or fake-harness boundary.
- Commands run locally.
