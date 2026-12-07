# -*- coding: utf-8 -*-
"""手动探针：验证访问日志与异常 traceback 落盘。

不参与自动化测试，只在本机手工跑一次看日志：
    python tests/probe_logging.py
"""
import os
import sys
import threading
import urllib.request
from http.server import ThreadingHTTPServer

BASE_DIR = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
sys.path.insert(0, BASE_DIR)

from api.handler import Handler  # noqa: E402
from core.logging_setup import get, LOG_DIR  # noqa: E402


class BoomHandler(Handler):
    def _route(self):
        raise RuntimeError('探针故意抛出的异常')


def serve(handler, port):
    ThreadingHTTPServer.daemon_threads = True
    srv = ThreadingHTTPServer(('127.0.0.1', port), handler)
    threading.Thread(target=srv.serve_forever, daemon=True).start()
    return srv


def hit(port, path):
    try:
        urllib.request.urlopen('http://127.0.0.1:%d%s' % (port, path), timeout=8).read()
    except Exception:
        pass


def main():
    ok = serve(Handler, 18765)
    boom = serve(BoomHandler, 18766)
    hit(18765, '/health')
    hit(18765, '/__missing__')
    hit(18766, '/boom')
    ok.shutdown()
    boom.shutdown()

    log_file = os.path.join(LOG_DIR, 'server.log')
    print('日志文件:', log_file)
    with open(log_file, encoding='utf-8') as f:
        text = f.read()
    print(text[-1500:])
    assert 'RuntimeError' in text, '异常类型没写进日志'
    assert 'Traceback' in text, 'traceback 没写进日志'
    assert '-> 200' in text, '访问日志没写状态码'
    assert '-> 500' in text, '异常请求没记成 500'
    print('[OK] 访问日志 + 异常 traceback 均已落盘')


if __name__ == '__main__':
    main()
