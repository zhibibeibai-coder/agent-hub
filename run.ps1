锘縫aram(
    [string]$Goal = "",
    [string]$Pipeline = "",
    [switch]$Watch,
    [string]$WatchDir = ".",
    [switch]$Sessions,
    [string]$Fork = "",
    [string]$ForkGoal = "",
    [switch]$Serve,
    [string]$ServePort = ":9090",
    [switch]$NoSandbox
)

$goDir = ""
if (Get-Command go -ErrorAction SilentlyContinue) {
    $goDir = Split-Path -Parent (Get-Command go).Source
} elseif (Test-Path "E:\go\bin\go.exe") {
    $goDir = "E:\go\bin"
    $env:PATH = "$goDir;$env:PATH"
} else {
    Write-Host "Go executable not found. Add Go to PATH before running source builds." -ForegroundColor Red
    exit 1
}
$env:GOPROXY = "https://goproxy.cn,direct"

if (Test-Path ".env") {
    Get-Content ".env" | ForEach-Object {
        if ($_ -match '^\s*#' -or $_ -notmatch '=') { return }
        $name, $value = $_ -split '=', 2
        $name = $name.Trim()
        $value = $value.Trim().Trim('"')
        if ($name -and -not [Environment]::GetEnvironmentVariable($name, "Process")) {
            [Environment]::SetEnvironmentVariable($name, $value, "Process")
        }
    }
}

if (-not $env:CUBE_API_URL) { $env:CUBE_API_URL = "http://192.168.104.129:3000" }
if (-not $env:CUBE_API_KEY) { $env:CUBE_API_KEY = "dummy" }
if (-not $env:CUBE_TEMPLATE_ID) { $env:CUBE_TEMPLATE_ID = "tpl-2e952e0e8f7d4668bf6961" }

if (-not (Test-Path "agent-hub.exe") -or (Get-Item "agent-hub.exe").LastWriteTime -lt (Get-Item "cmd\hub\main.go").LastWriteTime) {
    Write-Host "Building agent-hub..." -ForegroundColor Yellow
    go build -o agent-hub.exe ./cmd/hub/
    if ($LASTEXITCODE -ne 0) {
        Write-Host "Build failed." -ForegroundColor Red
        exit 1
    }
}

$agentArgs = @()
if ($Sessions)        { $agentArgs += "--sessions" }
if ($Fork -ne "")     { $agentArgs += "--fork", $Fork }
if ($ForkGoal -ne "") { $agentArgs += "--goal", $ForkGoal }
if ($Serve)           { $agentArgs += "--serve", $ServePort }
if ($NoSandbox)       { $agentArgs += "--no-sandbox" }
if ($Watch)           { $agentArgs += "--watch", $WatchDir }
if ($Pipeline -ne "") { $agentArgs += "--pipeline", $Pipeline }
if ($Goal -ne "")     { $agentArgs += $Goal }

Write-Host "=== Agent Hub ===" -ForegroundColor Cyan
& .\agent-hub.exe $agentArgs
