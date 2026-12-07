# -*- coding: utf-8 -*-
"""打包「玩转A股」电脑端程序本体（zip）。

只做组装，不改任何业务文件。用法：
    python pack_desktop.py
"""
import os
import zipfile

BASE = os.path.dirname(os.path.abspath(__file__))          # ...\AA_Daily_A_Shares\发布
ROOT = os.path.dirname(BASE)                                # ...\AA_Daily_A_Shares
OUT = os.path.join(ROOT, '玩转A股-电脑端-程序本体.zip')
ROOT_NAME = '玩转A股'

README = """玩转A股 · 电脑端（推荐 + 诊断 + 每日报告）
==========================================

一、运行环境
  - Windows 系统
  - 已安装 Python 3.8 及以上（安装时勾选 "Add Python to PATH"）

二、启动
  1)（可选，强烈建议）先双击「通达信数据桥」文件夹里的「启动数据桥.bat」，
     行情就走通达信的 TCP 协议，不再走新浪/东财/腾讯的公网接口，
     速度更快、也不会被反爬限流。关掉那个黑窗口就停止。
  2) 再双击「个股推荐诊断」文件夹里的「启动.bat」，浏览器自动打开
     http://127.0.0.1:8765

  数据桥没启动也没关系：诊断会自动回退到原来的公网行情接口，
  只是偶发限流时会慢一点。

三、每日更新报告（重要）
  双击根目录的「更新报告.bat」，即可从云端拉取最新的
  收盘简报 / 政策雷达 / 个股推荐 / 周度策略 + 推荐池，
  并按云端索引补齐可回看的历史（收盘=本周，雷达=近 5 次），
  无需重新下载整个包。更新完刷新 http://127.0.0.1:8765 即可。

四、功能
  1. 推荐系统：四类推荐标的（错杀/预期/右侧/短线），含理由/催化/风险/来源。
  2. 诊断系统：输入股票名称或 6 位代码（全 A 股：沪深主板/科创板/创业板/北交所），实时行情三部分诊断。港股已下线。
  3. 报告浏览：
     http://127.0.0.1:8765/report/close      收盘简报
     http://127.0.0.1:8765/report/policy     政策雷达
     http://127.0.0.1:8765/report/recommend  个股推荐
     http://127.0.0.1:8765/report/weekly     周度策略
    历史：在 /report/close 或 /report/policy 后加 ?date=YYYYMMDD
    服务状态：http://127.0.0.1:8765/health

五、说明
  - 随包附带的报告为打包时快照；之后用「更新报告.bat」即可持续同步最新内容。
  - 通达信数据桥监听 0.0.0.0:9010，手机在同一局域网时可复用（APK 里已内置该地址）。
  - 本工具仅供信息参考，不构成投资建议。市场有风险，投资需谨慎。
"""

BRIDGE_README = """通达信数据桥（tdx-bridge）
=========================
本机行情服务：把通达信行情协议（TCP 7709 A股）包装成
http://127.0.0.1:9010 的 JSON 接口，供「玩转A股」诊断模块调用。

为什么用它：
  新浪 / 东财 / 腾讯都是公网 HTTP 接口，容易被反爬、限流、偶发 502。
  通达信走二进制长连接，一次建连多次取数，稳定得多。

启动：双击「启动数据桥.bat」，看到「数据桥已启动」即可，窗口别关。
关闭：直接关掉那个黑窗口。

常用接口（浏览器可直接打开验活）：
  http://127.0.0.1:9010/health
  http://127.0.0.1:9010/stock?code=600519
  http://127.0.0.1:9010/quote?codes=600519,000001
  http://127.0.0.1:9010/kline?code=600519&period=day&count=60
  http://127.0.0.1:9010/index/quote

缓存落在同目录 data/ 下，删掉不影响使用（下次自动重建）。
"""

LAUNCH_BAT = """@echo off
setlocal
cd /d "%~dp0"
title WanZhuan A-Gu - recommendation / diagnosis service

netstat -ano | findstr /c:"LISTENING" | findstr /c:":8765 " >nul 2>nul
if not errorlevel 1 (
  echo [INFO] Service is already running on port 8765.
  start "" http://127.0.0.1:8765
  timeout /t 3 >nul
  exit /b 0
)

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
"""


def latest(sub, prefix):
    d = os.path.join(ROOT, sub)
    fs = sorted(f for f in os.listdir(d)
                if f.startswith(prefix) and f.endswith('.html'))
    return os.path.join(d, fs[-1]) if fs else None


def main():
    entries = []  # (zip 内路径, 源文件路径 或 None, 内联内容)

    def add(arc, src):
        if src and os.path.exists(src):
            entries.append((arc, src, None))
        else:
            print('[warn] 缺失:', src)

    entries.append((f'{ROOT_NAME}/使用说明.txt', None, README))
    add(f'{ROOT_NAME}/report_index.py',
        os.path.join(ROOT, 'report_index.py'))
    # push_cloud.py 是发布者上传云端用的，普通用户不需要，不打进包
    add(f'{ROOT_NAME}/sync_reports.py',
        os.path.join(BASE, '电脑端发布', 'sync_reports.py'))
    add(f'{ROOT_NAME}/更新报告.bat',
        os.path.join(BASE, '电脑端发布', '更新报告.bat'))

    app_dir = os.path.join(ROOT, '个股推荐诊断')
    for f in ['app.py', 'server.py', 'tdx_bridge.py', 'f10_dynamic.py', 'stock_kb.py',
              '推荐池.json']:
        add(f'{ROOT_NAME}/个股推荐诊断/{f}', os.path.join(app_dir, f))
    # 分层代码（core / data / services / api），逐个文件打包，避免带上 tests 与 __pycache__
    for pkg in ('core', 'data', 'services', 'api'):
        pkg_dir = os.path.join(app_dir, pkg)
        for f in sorted(os.listdir(pkg_dir)):
            if f.endswith('.py'):
                add(f'{ROOT_NAME}/个股推荐诊断/{pkg}/{f}', os.path.join(pkg_dir, f))
    add(f'{ROOT_NAME}/个股推荐诊断/static/index.html',
        os.path.join(app_dir, 'static', 'index.html'))
    entries.append((f'{ROOT_NAME}/个股推荐诊断/启动.bat', None, LAUNCH_BAT))

    add(f'{ROOT_NAME}/个股推荐/{os.path.basename(latest("个股推荐", "推荐池"))}',
        latest('个股推荐', '推荐池'))
    add(f'{ROOT_NAME}/收盘报告/{os.path.basename(latest("收盘报告", "收盘简报"))}',
        latest('收盘报告', '收盘简报'))
    add(f'{ROOT_NAME}/政策舆情报告/{os.path.basename(latest("政策舆情报告", "政策舆情雷达"))}',
        latest('政策舆情报告', '政策舆情雷达'))

    bridge = os.path.join(ROOT, '数据源', 'tdx-bridge')
    add(f'{ROOT_NAME}/通达信数据桥/tdx-bridge.exe',
        os.path.join(bridge, 'tdx-bridge.exe'))
    add(f'{ROOT_NAME}/通达信数据桥/启动数据桥.bat',
        os.path.join(bridge, '启动数据桥.bat'))
    entries.append((f'{ROOT_NAME}/通达信数据桥/说明.txt', None, BRIDGE_README))

    if os.path.exists(OUT):
        os.remove(OUT)
    with zipfile.ZipFile(OUT, 'w', zipfile.ZIP_DEFLATED, compresslevel=9) as z:
        for arc, src, inline in entries:
            if src:
                z.write(src, arc)
            else:
                z.writestr(arc, inline.encode('utf-8'))
    size = os.path.getsize(OUT) / 1024 / 1024
    print(f'[ok] {os.path.basename(OUT)}  {size:.1f} MB  {len(entries)} 个文件')


if __name__ == '__main__':
    main()
