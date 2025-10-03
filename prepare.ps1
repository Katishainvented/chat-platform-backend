# file: prepare.ps1

$services = @("auth", "chat", "notif", "messproto")

foreach ($svc in $services) {
    Write-Host ">>> Обработка $svc ..." -ForegroundColor Cyan
    Set-Location $svc
    
    if (Test-Path "vendor") {
        Remove-Item -Recurse -Force "vendor"
    }
    
    go mod tidy -e
    go mod vendor
    
    Set-Location ..
}
go work sync

