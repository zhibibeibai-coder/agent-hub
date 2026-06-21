param(
    [string]$RepoUrl = "",
    [switch]$AllowMissingRemote,
    [switch]$SelfTest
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

function Get-GitHubModulePath {
    param([string]$Url)
    $text = $Url.Trim()
    foreach ($pattern in @(
        "^https://github\.com/([^/]+)/([^/]+?)(?:\.git)?/?$",
        "^git@github\.com:([^/]+)/([^/]+?)(?:\.git)?$",
        "^github\.com/([^/]+)/([^/]+?)(?:\.git)?/?$"
    )) {
        if ($text -match $pattern) {
            return "github.com/$($Matches[1])/$($Matches[2])"
        }
    }
    throw "Unsupported GitHub repository URL: $Url"
}

function Get-GitConfigValue {
    param([string]$Key)
    $value = git config --get $Key
    if ($LASTEXITCODE -ne 0 -or $null -eq $value) {
        return ""
    }
    return $value.Trim()
}

if ($SelfTest) {
    $cases = @(
        "https://github.com/zhibibeibai-coder/agent-hub.git",
        "git@github.com:zhibibeibai-coder/agent-hub.git",
        "github.com/zhibibeibai-coder/agent-hub"
    )
    foreach ($case in $cases) {
        $got = Get-GitHubModulePath $case
        if ($got -ne "github.com/zhibibeibai-coder/agent-hub") {
            throw ("URL normalization failed for {0}: {1}" -f $case, $got)
        }
    }
    Write-Host "Push preflight self-test passed."
    exit 0
}

Push-Location $repo
try {
    $topLevel = (Invoke-Git -GitArgs @("rev-parse", "--show-toplevel") | Select-Object -First 1)
    if ((Resolve-Path $topLevel).Path -ne (Resolve-Path $repo).Path) {
        throw "Push preflight must run from the agent-hub repository root. Got $topLevel"
    }

    $name = Get-GitConfigValue "user.name"
    $email = Get-GitConfigValue "user.email"
    if ($name -eq "" -or $email -eq "") {
        throw "Set repository-local git user.name and user.email before committing."
    }

    $remote = (git remote get-url origin 2>$null)
    if ($LASTEXITCODE -ne 0 -or $remote.Trim() -eq "") {
        if (-not $AllowMissingRemote) {
            throw "Add origin remote before pushing, or re-run with -AllowMissingRemote for local-only checks."
        }
        Write-Host "Origin remote is not configured; continuing because -AllowMissingRemote was set."
    } else {
        $remote = $remote.Trim()
        Write-Host "Origin=$remote"
    }

    $moduleArgs = @()
    if ($RepoUrl.Trim() -ne "") {
        $expectedModule = Get-GitHubModulePath $RepoUrl
        $moduleArgs = @("-ExpectedModule", $expectedModule)
        if ($remote -and $remote.Trim() -ne "") {
            $remoteModule = Get-GitHubModulePath $remote
            if ($remoteModule -ne $expectedModule) {
                throw "Origin remote does not match RepoUrl. OriginModule=$remoteModule ExpectedModule=$expectedModule"
            }
        }
    }

    & powershell -NoProfile -ExecutionPolicy Bypass -File (Join-Path $repo "scripts\check-open-source-release.ps1") @moduleArgs
    if ($LASTEXITCODE -ne 0) {
        throw "Open-source release gate failed."
    }

    Write-Host "Push preflight passed. GitUser=$name <$email>"
}
finally {
    Pop-Location
}
