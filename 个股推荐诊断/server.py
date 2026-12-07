# -*- coding: utf-8 -*-
"""进程启动：解析 HOST/PORT，端口占用时给人话提示。"""
import os
from http.server import ThreadingHTTPServer

from api.handler import Handler
from core.config import APP_VERSION
from core.logging_setup import log_startup, setup as setup_logging


def main():
    setup_logging()
    host = os.environ.get('HOST', '0.0.0.0')
    port = int(os.environ.get('PORT', '8765'))
    ThreadingHTTPServer.daemon_threads = True
    try:
        srv = ThreadingHTTPServer((host, port), Handler)
    except OSError as e:
        print(f'[错误] 端口 {port} 无法监听：{e}')
        print(f'通常表示已有一个「玩转A股」服务在运行，直接打开 http://127.0.0.1:{port} 即可。')
        return
    log_startup(host, port, APP_VERSION, os.getpid())
    print(f'玩转A股 · 个股推荐/诊断程序已启动： http://0.0.0.0:{port}（局域网访问 http://<本机IP>:{port}）')
    print(f'健康检查： http://127.0.0.1:{port}/health')
    try:
        srv.serve_forever()
    except KeyboardInterrupt:
        pass
