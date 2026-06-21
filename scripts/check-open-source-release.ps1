param(
    [string]$ExpectedModule = ""
)

$ErrorActionPreference = "Stop"
$repo = Split-Path -Parent $PSScriptRoot

function Invoke-Git {
    param([string[]]$GitArgs)
    $output = & git @GitArgs
    if ($LASTEXITCODE -ne 0) {
        throw "git $($GitArgs -join ' ') failed"
    }
    return $output
}

$topLevel = (Invoke-Git -GitArgs @("rev-parse", "--show-toplevel") | Select-Object -First 1)
if ((Resolve-Path $topLevel).Path -ne (Resolve-Path $repo).Path) {
    throw "Release check must run from the agent-hub repository root. Got $topLevel"
}

$goMod = Join-Path $repo "go.mod"
if (-not (Test-Path $goMod)) {
    throw "Missing go.mod"
}

$moduleLine = Get-Content $goMod | Where-Object { $_ -match "^module\s+" } | Select-Object -First 1
if (-not $moduleLine) {
    throw "go.mod is missing module path"
}
$modulePath = ($moduleLine -replace "^module\s+", "").Trim()
if ($ExpectedModule.Trim() -ne "" -and $modulePath -ne $ExpectedModule.Trim()) {
    throw "Module path mismatch. go.mod=$modulePath Expected=$($ExpectedModule.Trim())"
}

$ignoredChecks = @(
    ".gocache",
    ".gomodcache",
    ".tmp",
    "tmp",
    "outputs",
    "memory-stores",
    "vendor",
    "agent-hub.exe",
    "agent-hub-showcase-20260611-005915.zip"
)

$ignoredFailures = @()
foreach ($path in $ignoredChecks) {
    & git check-ignore -q -- $path
    if ($LASTEXITCODE -ne 0) {
        $ignoredFailures += $path
    }
}
if ($ignoredFailures.Count -gt 0) {
    $ignoredFailures | ForEach-Object { Write-Host "Missing ignore coverage: $_" }
    throw "Open-source release check failed: ignored path coverage is incomplete."
}

$staged = Invoke-Git -GitArgs @("ls-files", "--stage")
$forbiddenPattern = "\.(exe|zip|sha256|package-report\.(json|md))$|(^|/)(\.gocache|\.gomodcache|\.tmp|tmp|outputs|memory-stores|vendor)/"
$forbidden = $staged | Select-String -Pattern $forbiddenPattern
if ($forbidden) {
    $forbidden | ForEach-Object { Write-Host $_.Line }
    throw "Open-source release check failed: forbidden release/runtime files are staged."
}

$requiredFiles = @(
    ".env.example",
    ".gitattributes",
    ".github/ISSUE_TEMPLATE/bug_report.md",
    ".github/ISSUE_TEMPLATE/capability_request.md",
    ".github/pull_request_template.md",
    ".github/workflows/ci.yml",
    ".gitignore",
    "CONTRIBUTING.md",
    "LICENSE",
    "OPEN_SOURCE_RELEASE_CHECKLIST.md",
    "README.md",
    "SECURITY.md",
    "go.mod",
    "go.sum"
)

$trackedFiles = Invoke-Git -GitArgs @("ls-files")
$tracked = @{}
foreach ($file in $trackedFiles) {
    $tracked[$file.Replace("\", "/")] = $true
}

$missing = @()
foreach ($file in $requiredFiles) {
    if (-not $tracked.ContainsKey($file)) {
        $missing += $file
    }
}
if ($missing.Count -gt 0) {
    $missing | ForEach-Object { Write-Host "Missing required release file: $_" }
    throw "Open-source release check failed: required release files are not staged/tracked."
}

Write-Host "Open-source release check passed. Module=$modulePath; StagedEntries=$($staged.Count)."
