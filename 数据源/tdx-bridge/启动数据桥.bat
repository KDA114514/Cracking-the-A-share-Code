@echo off
chcp 65001 >nul
title 玩转A股 · 通达信数据桥
cd /d "%~dp0"

rem 通达信行情走 TCP 7709（A股）/ 7727（港股）二进制协议，
rem 不经过新浪/东财/腾讯的公网 HTTP 接口，不会被反爬限流。

if not exist "tdx-bridge.exe" (
  echo [错误] 找不到 tdx-bridge.exe
  pause
  exit /b 1
)

echo ================================================
echo  玩转A股 · 通达信数据桥
echo  默认监听 0.0.0.0:9010（手机同一局域网可访问）
echo  关闭本窗口即停止服务
echo ================================================
echo.

tdx-bridge.exe -addr 0.0.0.0:9010

pause
