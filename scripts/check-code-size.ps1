param(
    [int]$MaxLines = 300
)

$ErrorActionPreference = "Stop"
$repo = Split-Path -Parent $PSScriptRoot
$legacyOversized = @(
    "cmd/hub/receptionist.go",
    "cmd/hub/receptionist_test.go",
    "config/config.go",
    "internal/audit/audit.go",
    "internal/audit/audit_test.go",
    "internal/harness/coder_test.go",
    "internal/orchestrator/checkpoint_workspace_test.go",
    "internal/orchestrator/dag_engine.go",
    "internal/pipeline/paper_artifacts.go",
    "internal/pipeline/paper_artifacts_test.go",
    "internal/pipeline/pipeline.go",
    "internal/receptionist/work_order_answers.go",
    "internal/receptionist/work_order_status.go",
    "internal/receptionist/work_order_store.go",
    "internal/session/query.go",
    "internal/worker/backend_policy_test.go",
    "internal/worker/hub_wiring_test.go",
    "internal/worker/mcp_process_manager.go",
    "internal/worker/mcp_process_manager_test.go",
    "internal/worker/mcp_stdio_client.go",
    "internal/worker/pool.go",
    "internal/worker/sandbox.go",
    "internal/worker/sandbox_handle.go",
    "internal/worker/sandbox_handle_test.go",
    "internal/worker/sandbox_worker_test.go",
    "pipelines/software-watch-feature.yaml"
)
$legacy = @{}
foreach ($path in $legacyOversized) {
    $legacy[$path.Replace("\", "/")] = $true
}

$roots = @(".github", "cmd", "config", "dag", "internal", "pipelines", "scripts")
$patterns = @("*.go", "*.ps1", "*.sh", "*.yml", "*.yaml")
$violations = @()
foreach ($root in $roots) {
    $rootPath = Join-Path $repo $root
    if (-not (Test-Path $rootPath)) {
        continue
    }
    foreach ($pattern in $patterns) {
        Get-ChildItem -Path $rootPath -Recurse -File -Filter $pattern |
            Where-Object { $_.FullName -notmatch "\\(vendor|\.gocache|\.gomodcache|\.tmp)\\" } |
            ForEach-Object {
                $relative = $_.FullName.Substring($repo.Length + 1).Replace("\", "/")
                $lines = (Get-Content $_.FullName).Count
                if ($lines -gt $MaxLines -and -not $legacy.ContainsKey($relative)) {
                    $violations += [pscustomobject]@{ Lines = $lines; Path = $relative }
                }
            }
    }
}

if ($violations.Count -gt 0) {
    $violations | Sort-Object Lines -Descending | Format-Table -AutoSize | Out-String | Write-Host
    throw "Code size check failed: $($violations.Count) file(s) exceed $MaxLines lines without legacy allowance."
}

Write-Host "Code size check passed. MaxLines=$MaxLines; legacy oversized files allowed=$($legacy.Count)."
