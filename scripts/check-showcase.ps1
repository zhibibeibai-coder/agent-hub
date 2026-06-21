param(
    [switch]$SkipFull
)

$ErrorActionPreference = "Stop"

$repo = Split-Path -Parent $PSScriptRoot
$goCommand = Get-Command go -ErrorAction SilentlyContinue
if ($goCommand) {
    $go = $goCommand.Source
} elseif (Test-Path "E:\go\bin\go.exe") {
    $go = "E:\go\bin\go.exe"
} else {
    throw "go executable not found. Add Go to PATH or install it at E:\go\bin\go.exe."
}
$env:GOCACHE = Join-Path $repo ".gocache"
$env:GOMODCACHE = Join-Path $repo ".gomodcache"

function Invoke-Step {
    param(
        [string]$Name,
        [scriptblock]$Body
    )

    Write-Host ""
    Write-Host "==> $Name" -ForegroundColor Cyan
    & $Body
    if ($LASTEXITCODE -ne 0) {
        throw "$Name failed with exit code $LASTEXITCODE"
    }
}

Push-Location $repo
try {
    Write-Host "Agent Hub showcase check" -ForegroundColor Green
    Write-Host "Repo: $repo"
    Write-Host "Live CubeSandbox opt-in smoke tests are intentionally not enabled by this default check."
    Write-Host "See docs/CUBESANDBOX-LIVE-PROOF-20260610.md for the current local VM/API proof bundle."

    Invoke-Step "Product framework gate" {
        powershell -NoProfile -ExecutionPolicy Bypass -File (Join-Path $repo "scripts\check-framework.ps1")
    }

    Invoke-Step "Code size gate" {
        powershell -NoProfile -ExecutionPolicy Bypass -File (Join-Path $repo "scripts\check-code-size.ps1")
    }

    Invoke-Step "Open-source release gate" {
        powershell -NoProfile -ExecutionPolicy Bypass -File (Join-Path $repo "scripts\check-open-source-release.ps1")
    }

    if (-not $SkipFull) {
        Invoke-Step "Full default Go test" {
            & $go test -count=1 ./...
        }
    }

    Invoke-Step "Software task hall smoke" {
        & $go test -count=1 ./cmd/hub -run "TestReceptionistApproveSoftwareWorkOrderRuns" -v
    }

    Invoke-Step "Deep Research smoke" {
        & $go test -count=1 ./cmd/hub -run "DeepResearch" -v
    }

    Invoke-Step "Worktree isolation and verification gate" {
        & $go test -count=1 ./internal/gitops ./internal/worker -run "Worktree|AutoMerge|Verification" -v
    }

    Invoke-Step "Token policy and feedback slice" {
        & $go test -count=1 ./internal/orchestrator ./internal/tokenpolicy ./internal/session -run "TokenPolicy|TokenFeedback|Policy" -v
    }

    Invoke-Step "Workspace tool confinement" {
        & $go test -count=1 ./internal/tools -run "Symlink|Junction|Workspace|ReadFile|WriteFile" -v
    }

    Write-Host ""
    Write-Host "==> Secret scan" -ForegroundColor Cyan
    $secretPattern = "sk-ant-[A-Za-z0-9_-]{20,}|sk-[A-Za-z0-9_-]{20,}|tp-[A-Za-z0-9_-]{20,}|AKIA[0-9A-Z]{16}|-----BEGIN (RSA |OPENSSH |EC |DSA )?PRIVATE KEY-----"
    & rg -n $secretPattern -S . -g "!**/.gomodcache/**" -g "!**/.gocache/**"
    if ($LASTEXITCODE -eq 0) {
        throw "Secret scan found matching output"
    }
    if ($LASTEXITCODE -ne 1) {
        throw "Secret scan failed with exit code $LASTEXITCODE"
    }
    Write-Host "Secret scan: no matches"

    Write-Host ""
    Write-Host "Showcase check passed." -ForegroundColor Green
    Write-Host "This default check does not rerun live CubeSandbox two-worker, cancellation/release, or provisioning smokes."
}
finally {
    Pop-Location
}
