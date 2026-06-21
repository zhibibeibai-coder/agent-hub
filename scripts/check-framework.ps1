param(
    [int]$MaxLines = 300
)

$ErrorActionPreference = "Stop"
$repo = Split-Path -Parent $PSScriptRoot
$frameworkPath = Join-Path $repo "docs\PRODUCT-FRAMEWORK.md"
$capabilitiesPath = Join-Path $repo "docs\PRODUCT-CAPABILITIES.md"

if (-not (Test-Path $frameworkPath)) {
    throw "Missing product framework document: $frameworkPath"
}
if (-not (Test-Path $capabilitiesPath)) {
    throw "Missing product capabilities document: $capabilitiesPath"
}

$lines = Get-Content $frameworkPath
if ($lines.Count -gt $MaxLines) {
    throw "Product framework document exceeds $MaxLines lines: $($lines.Count)"
}
$capabilityLines = Get-Content $capabilitiesPath
if ($capabilityLines.Count -gt $MaxLines) {
    throw "Product capabilities document exceeds $MaxLines lines: $($capabilityLines.Count)"
}

$required = @(
    "## Product Promise",
    "one plan",
    "### 1. Receptionist",
    "whole-plan approval",
    "### 2. Coordinator and DAG",
    "Run independent nodes in parallel",
    "### 3. Worker Fleet",
    "production Docker/CubeSandbox fleet",
    "### 4. SessionStore and Memory",
    "local_semantic_scorer_v1",
    "token/model policy",
    "### 5. Tools, Vault, and Safety",
    "Do not persist raw secrets",
    "### 6. Evidence and Review Gates",
    "Real coding/review/test quality",
    "## Build Order",
    "## Review Rule"
)

$text = $lines -join "`n"
$missing = @()
foreach ($marker in $required) {
    if (-not $text.Contains($marker)) {
        $missing += $marker
    }
}

if ($missing.Count -gt 0) {
    $missing | ForEach-Object { Write-Host "Missing framework requirement: $_" }
    throw "Product framework check failed: $($missing.Count) required requirement(s) missing."
}

$capabilityRequired = @(
    "## Capability Map",
    "Receptionist",
    "Coordinator DAG",
    "Worker Fleet",
    "Provisioning",
    "SessionStore",
    "Vault and Safety",
    "Software Quality",
    "Research Quality",
    "## Next Slices"
)

$capabilityText = $capabilityLines -join "`n"
$missingCapabilities = @()
foreach ($marker in $capabilityRequired) {
    if (-not $capabilityText.Contains($marker)) {
        $missingCapabilities += $marker
    }
}

if ($missingCapabilities.Count -gt 0) {
    $missingCapabilities | ForEach-Object { Write-Host "Missing capability marker: $_" }
    throw "Product capabilities check failed: $($missingCapabilities.Count) required marker(s) missing."
}

Write-Host "Product framework check passed. FrameworkLines=$($lines.Count); CapabilityLines=$($capabilityLines.Count); MaxLines=$MaxLines."
