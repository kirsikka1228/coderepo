@echo off
chcp 65001 >nul 2>&1
echo Gitua Demo - Starting...
echo.

REM Start backend in current directory
echo [Backend] Starting on port 8080...
start "Gitua-Backend" powershell -NoExit -Command "Set-Location 'E:\软工作业\gitua\backend'; $env:GOPROXY='https://goproxy.cn,direct'; go run .\cmd\server"

REM Start frontend
echo [Frontend] Starting on port 5173...
start "Gitua-Frontend" powershell -NoExit -Command "Set-Location 'E:\软工作业\gitua\frontend'; npm run dev"

REM Wait and open browser
timeout /t 8 /nobreak >nul
echo [Browser] Opening http://localhost:5173
start msedge http://localhost:5173

echo.
echo Account: demo@test.com / 123456
echo Close this window to exit.
timeout /t 3600 /nobreak >nul