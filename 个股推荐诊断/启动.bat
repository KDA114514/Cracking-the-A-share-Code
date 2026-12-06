@echo off
setlocal
cd /d "%~dp0"
title WanZhuan A-Gu - recommendation / diagnosis service

rem ---- already running? just open the browser ----
netstat -ano | findstr /c:"LISTENING" | findstr /c:":8765 " >nul 2>nul
if not errorlevel 1 (
  echo [INFO] Service is already running on port 8765.
  echo [INFO] Opening http://127.0.0.1:8765 ...
  start "" http://127.0.0.1:8765
  timeout /t 3 >nul
  exit /b 0
)

rem ---- locate python ----
where python >nul 2>nul
if not errorlevel 1 (
  set "PY=python"
  goto run
)
where py >nul 2>nul
if not errorlevel 1 (
  set "PY=py -3"
  goto run
)
echo [ERROR] Python not found. Install Python 3.8+ and check "Add Python to PATH".
pause
exit /b 1

:run
echo [INFO] Starting service on http://127.0.0.1:8765
echo [INFO] Health check: http://127.0.0.1:8765/health
start "" http://127.0.0.1:8765
%PY% app.py
pause
