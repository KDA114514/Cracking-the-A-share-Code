@echo off
chcp 65001 >nul
cd /d "%~dp0"
where python >nul 2>nul
if %errorlevel%==0 (set PY=python) else (
  echo [ERROR] Python not found. Please install Python 3.8+ and check "Add Python to PATH".
  pause
  exit /b 1
)
echo 正在从云端拉取最新三份报告与推荐池...
%PY% sync_reports.py
echo.
echo 同步完成，可重新打开 http://127.0.0.1:8765 查看最新内容。
pause
