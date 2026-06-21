param(
    [string]$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path,
    [string]$AgentHubExe = "",
    [string]$GoExe = "E:\go\bin\go.exe",
    [string]$OutboxPath = "",
    [string]$CursorPath = "",
    [int]$OutboxPollSeconds = 5,
    [string]$StatusPath = "",
    [int]$StatusPollSeconds = 5,
    [string]$LogPath = "",
    [switch]$ForceSandbox,
    [switch]$NoSandbox
)

$ErrorActionPreference = "Stop"

if (-not (Test-Path -LiteralPath $RepoRoot)) {
    throw "RepoRoot not found: $RepoRoot"
}

if ([string]::IsNullOrWhiteSpace($OutboxPath)) {
    $OutboxPath = Join-Path $RepoRoot "memory-stores\work-order-events.jsonl"
}
if ([string]::IsNullOrWhiteSpace($CursorPath)) {
    $CursorPath = "$OutboxPath.cursor"
}
if ([string]::IsNullOrWhiteSpace($LogPath)) {
    $LogPath = Join-Path $RepoRoot "memory-stores\work-order-daemon.log"
}
if ([string]::IsNullOrWhiteSpace($StatusPath)) {
    $StatusPath = Join-Path $RepoRoot "memory-stores\work-order-daemon-status.json"
}

$logDir = Split-Path -Parent $LogPath
if (-not (Test-Path -LiteralPath $logDir)) {
    New-Item -ItemType Directory -Force -Path $logDir | Out-Null
}

$daemonArgs = @(
    "--work-order-daemon",
    "--work-order-outbox", $OutboxPath,
    "--work-order-outbox-cursor", $CursorPath,
    "--work-order-outbox-poll", ("{0}s" -f $OutboxPollSeconds),
    "--work-order-status-file", $StatusPath,
    "--work-order-status-poll", ("{0}s" -f $StatusPollSeconds)
)
if ($ForceSandbox) {
    $daemonArgs += "--sandbox"
}
if ($NoSandbox) {
    $daemonArgs += "--no-sandbox"
}

Set-Location -LiteralPath $RepoRoot

"$(Get-Date -Format o) starting agent-hub work-order daemon" | Tee-Object -FilePath $LogPath -Append | Out-Null
if (-not [string]::IsNullOrWhiteSpace($AgentHubExe) -and (Test-Path -LiteralPath $AgentHubExe)) {
    & $AgentHubExe @daemonArgs 2>&1 | Tee-Object -FilePath $LogPath -Append
    exit $LASTEXITCODE
}

$defaultExe = Join-Path $RepoRoot "agent-hub.exe"
if (Test-Path -LiteralPath $defaultExe) {
    & $defaultExe @daemonArgs 2>&1 | Tee-Object -FilePath $LogPath -Append
    exit $LASTEXITCODE
}

if (-not (Test-Path -LiteralPath $GoExe)) {
    throw "agent-hub.exe not found and GoExe not found: $GoExe"
}

& $GoExe run ".\cmd\hub" @daemonArgs 2>&1 | Tee-Object -FilePath $LogPath -Append
exit $LASTEXITCODE
