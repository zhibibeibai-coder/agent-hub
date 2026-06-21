param(
    [string]$VMHost = "192.168.104.129",
    [string]$VMUser = "lumo"
)

Write-Host "=== CubeSandbox VM Check ===" -ForegroundColor Cyan

Write-Host "`n[1/5] SSH connectivity..." -ForegroundColor Yellow
$sshTest = ssh -o ConnectTimeout=5 -o BatchMode=yes "$VMUser@$VMHost" "echo OK" 2>&1
if ($LASTEXITCODE -eq 0) {
    Write-Host "  SSH: OK" -ForegroundColor Green
} else {
    Write-Host "  SSH: FAILED - $sshTest" -ForegroundColor Red
    Write-Host "  Make sure VMware VM is running and SSH is enabled." -ForegroundColor Yellow
    exit 1
}

Write-Host "`n[2/5] KVM..." -ForegroundColor Yellow
ssh "$VMUser@$VMHost" "ls -la /dev/kvm 2>&1"

Write-Host "`n[3/5] CubeAPI health..." -ForegroundColor Yellow
ssh "$VMUser@$VMHost" "curl -s http://localhost:3000/health 2>&1"

Write-Host "`n[4/5] CubeSandbox services..." -ForegroundColor Yellow
ssh "$VMUser@$VMHost" "systemctl is-active cubeapi cubemaster cubelet 2>&1"

Write-Host "`n[5/5] Sandbox templates..." -ForegroundColor Yellow
ssh "$VMUser@$VMHost" "sudo cubemastercli tpl list 2>&1"

Write-Host "`n=== Done ===" -ForegroundColor Cyan
Write-Host "If all checks pass, set these env vars in PowerShell:" -ForegroundColor Yellow
Write-Host '  $env:CUBE_API_URL = "http://192.168.104.129:3000"'
Write-Host '  $env:CUBE_API_KEY = "dummy"'
Write-Host '  $env:CUBE_TEMPLATE_ID = "tpl-2e952e0e8f7d4668bf6961fe"'
