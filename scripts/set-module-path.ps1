param(
    [Parameter(Mandatory = $true)]
    [string]$RepoUrl,
    [switch]$Apply
)

$ErrorActionPreference = "Stop"
$repo = Split-Path -Parent $PSScriptRoot
$goMod = Join-Path $repo "go.mod"

function Get-GitHubModulePath {
    param([string]$Url)

    $text = $Url.Trim()
    $patterns = @(
        "^https://github\.com/([^/]+)/([^/]+?)(?:\.git)?/?$",
        "^git@github\.com:([^/]+)/([^/]+?)(?:\.git)?$",
        "^github\.com/([^/]+)/([^/]+?)(?:\.git)?/?$"
    )

    foreach ($pattern in $patterns) {
        if ($text -match $pattern) {
            return "github.com/$($Matches[1])/$($Matches[2])"
        }
    }

    throw "Unsupported GitHub repository URL: $Url"
}

if (-not (Test-Path $goMod)) {
    throw "Missing go.mod"
}

$modulePath = Get-GitHubModulePath $RepoUrl
$lines = Get-Content $goMod
if ($lines.Count -eq 0 -or $lines[0] -notmatch "^module\s+") {
    throw "go.mod must start with a module declaration"
}

$current = ($lines[0] -replace "^module\s+", "").Trim()
if (-not $Apply) {
    Write-Host "CurrentModule=$current"
    Write-Host "TargetModule=$modulePath"
    Write-Host "Dry run only. Re-run with -Apply to update go.mod."
    exit 0
}

$lines[0] = "module $modulePath"
Set-Content -Path $goMod -Value $lines
Write-Host "Updated go.mod module: $current -> $modulePath"
