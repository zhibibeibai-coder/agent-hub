param(
    [string]$TaskName = "AgentHubWorkOrderDaemon",
    [string]$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path,
    [string]$RunnerScript = "",
    [string]$OutboxPath = "",
    [string]$CursorPath = "",
    [int]$OutboxPollSeconds = 5,
    [string]$StatusPath = "",
    [int]$StatusPollSeconds = 5,
    [switch]$ForceSandbox,
    [switch]$NoSandbox
)

$ErrorActionPreference = "Stop"

if ([string]::IsNullOrWhiteSpace($RunnerScript)) {
    $RunnerScript = Join-Path $PSScriptRoot "run-work-order-daemon.ps1"
}
if (-not (Test-Path -LiteralPath $RunnerScript)) {
    throw "Runner script not found: $RunnerScript"
}

$scriptArgs = @(
    "-NoProfile",
    "-ExecutionPolicy", "Bypass",
    "-File", "`"$RunnerScript`"",
    "-RepoRoot", "`"$RepoRoot`"",
    "-OutboxPollSeconds", $OutboxPollSeconds,
    "-StatusPollSeconds", $StatusPollSeconds
)
if (-not [string]::IsNullOrWhiteSpace($OutboxPath)) {
    $scriptArgs += @("-OutboxPath", "`"$OutboxPath`"")
}
if (-not [string]::IsNullOrWhiteSpace($CursorPath)) {
    $scriptArgs += @("-CursorPath", "`"$CursorPath`"")
}
if (-not [string]::IsNullOrWhiteSpace($StatusPath)) {
    $scriptArgs += @("-StatusPath", "`"$StatusPath`"")
}
if ($ForceSandbox) {
    $scriptArgs += "-ForceSandbox"
}
if ($NoSandbox) {
    $scriptArgs += "-NoSandbox"
}

$action = New-ScheduledTaskAction -Execute "powershell.exe" -Argument ($scriptArgs -join " ")
$trigger = New-ScheduledTaskTrigger -AtLogOn
$settings = New-ScheduledTaskSettingsSet `
    -RestartCount 999 `
    -RestartInterval (New-TimeSpan -Minutes 1) `
    -AllowStartIfOnBatteries `
    -DontStopIfGoingOnBatteries

Register-ScheduledTask `
    -TaskName $TaskName `
    -Action $action `
    -Trigger $trigger `
    -Settings $settings `
    -Description "Runs agent-hub --work-order-daemon for unattended receptionist work orders." `
    -Force | Out-Null

Write-Host "Registered scheduled task: $TaskName"
Write-Host "Start it now with: Start-ScheduledTask -TaskName '$TaskName'"
