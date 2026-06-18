# Gitua Demo Launcher
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Write-Host "============================================" -ForegroundColor Cyan
Write-Host "  Gitua Demo Launcher" -ForegroundColor Cyan
Write-Host "============================================" -ForegroundColor Cyan
Write-Host ""

# 1. Docker
Write-Host "[1/4] Docker..." -ForegroundColor Yellow
if (-not (docker info 2>$null)) {
    Write-Host "  Starting Docker Desktop..."
    Start-Process "C:\Program Files\Docker\Docker\Docker Desktop.exe"
    for ($i = 0; $i -lt 30; $i++) { Start-Sleep 2; if (docker info 2>$null) { break } }
}
Write-Host "  Docker OK" -ForegroundColor Green

# 2. Services
Write-Host "[2/4] PostgreSQL + Redis + MinIO..." -ForegroundColor Yellow
Set-Location $root
docker compose up -d postgres redis minio 2>$null
Start-Sleep 2
Write-Host "  Services OK" -ForegroundColor Green

# 3. Backend
Write-Host "[3/4] Backend (port 8080)..." -ForegroundColor Yellow
$env:GOPROXY = "https://goproxy.cn,direct"
$backendDir = Join-Path $root "backend"
if (Test-Path (Join-Path $backendDir "gitua-server.exe")) {
    Start-Process -FilePath (Join-Path $backendDir "gitua-server.exe") -WorkingDirectory $backendDir
} else {
    Start-Process powershell -WorkingDirectory $backendDir -ArgumentList "-NoExit", "-Command", "`$env:GOPROXY='https://goproxy.cn,direct'; go run .\cmd\server"
}
Start-Sleep 1

# 4. Frontend  
Write-Host "[4/4] Frontend (port 5173)..." -ForegroundColor Yellow
$frontendDir = Join-Path $root "frontend"
Start-Process powershell -WorkingDirectory $frontendDir -ArgumentList "-NoExit", "-Command", "npm run dev"
Start-Sleep 1

# Wait and open
Write-Host "  Waiting for servers..." -ForegroundColor Gray
for ($i = 0; $i -lt 12; $i++) {
    Start-Sleep 1
    try { $null = Invoke-WebRequest "http://127.0.0.1:5173" -TimeoutSec 2 -UseBasicParsing; break } catch {}
}

Write-Host "  Opening browser..." -ForegroundColor Cyan
Start-Process msedge "http://localhost:5173/login"

Write-Host ""
Write-Host "============================================" -ForegroundColor Green
Write-Host "  Account: demo@test.com / 123456" -ForegroundColor Green
Write-Host "============================================" -ForegroundColor Green
Start-Sleep -Seconds 3600
