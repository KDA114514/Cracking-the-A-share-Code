@echo off
cd /d "%~dp0"
where python >nul 2>nul
if %errorlevel%==0 (set PY=python) else (
  echo [ERROR] Python not found. Please install Python 3.8+ and check "Add Python to PATH".
  pause
  exit /b 1
)
start "" http://127.0.0.1:8765
%PY% app.py
