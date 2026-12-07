# -*- coding: utf-8 -*-
"""通达信本地数据桥（tdx-bridge）的 Python 客户端。

Python 不能直接调用 Go（反之亦然），所以 Go 侧把 TCP 7709/7727 二进制行情协议
包装成本机 HTTP JSON 服务（默认 http://127.0.0.1:9010），这里用标准库 urllib 调它。

为什么这么做：
  * 原来的行情都靠新浪/东财/腾讯的公网 HTTP 接口，容易被反爬、限流、偶发 502；
  * 通达信行情走 TCP 长连接，一次建连多次取数，稳定得多，也没有 HTTP 反爬。

设计约定：
  * 桥不可用（没启动/超时/返回非 JSON）时，所有函数一律返回 None，
    调用方继续走原来的新浪/东财/腾讯兜底，绝不因为桥挂了就整页空白；
  * 不从桥里「脑补」缺失字段：拿不到就是 None，由上层标「未获取/查不到」。
  * 港股（原 /hk/* 扩展行情接口）已于 2026-12-05 按用户要求下线，诊股只做全 A 股。
"""

import json
import os
import urllib.parse
import urllib.request

BASE = os.environ.get('TDX_BRIDGE_BASE', 'http://127.0.0.1:9010').rstrip('/')
ENABLED = os.environ.get('TDX_BRIDGE_DISABLE', '') not in ('1', 'true', 'True')

_TIMEOUT = float(os.environ.get('TDX_BRIDGE_TIMEOUT', '6'))


def _get(path, params=None, timeout=None):
    """GET 桥接口，返回 data 字段；任何异常都返回 None（静默降级）。"""
    if not ENABLED:
        return None
    url = BASE + path
    if params:
        clean = {k: v for k, v in params.items() if v is not None and v != ''}
        if clean:
            url += '?' + urllib.parse.urlencode(clean)
    try:
        req = urllib.request.Request(url, headers={'Accept': 'application/json'})
        with urllib.request.urlopen(req, timeout=timeout or _TIMEOUT) as r:
            body = json.loads(r.read().decode('utf-8'))
        if isinstance(body, dict) and body.get('ok') and 'data' in body:
            return body['data']
        return None
    except Exception:
        return None


def health(timeout=1.5):
    """桥是否在线。返回 dict 或 None。"""
    if not ENABLED:
        return None
    try:
        req = urllib.request.Request(BASE + '/health',
                                     headers={'Accept': 'application/json'})
        with urllib.request.urlopen(req, timeout=timeout) as r:
            body = json.loads(r.read().decode('utf-8'))
        if isinstance(body, dict) and body.get('ok'):
            return body
        return None
    except Exception:
        return None


def available():
    return health() is not None


def stock(code):
    """A 股综合快照：行情 + 市值/PE/PB/换手/行业（对应 sina_stock + em_stock 的并集）。"""
    return _get('/stock', {'code': code})


def quote(codes):
    """A 股盘口（含五档）。codes 可为 list 或逗号串。"""
    if isinstance(codes, (list, tuple)):
        codes = ','.join(codes)
    return _get('/quote', {'codes': codes})


def kline(code, period='day', count=60, start=0, index=False, adjust='none'):
    return _get('/kline', {'code': code, 'period': period, 'count': count,
                           'start': start, 'index': 1 if index else 0,
                           'adjust': adjust})


def finance(codes):
    if isinstance(codes, (list, tuple)):
        codes = ','.join(codes)
    return _get('/finance', {'codes': codes})


def search(q, limit=10):
    return _get('/search', {'q': q, 'limit': limit})


def indices(codes=None, timeout=8):
    """指数行情，返回 [{'code','name','price','prev_close','chg','chg_pct','amount','date'}]。"""
    if isinstance(codes, (list, tuple)):
        codes = ','.join(codes)
    return _get('/index/quote', {'codes': codes}, timeout=timeout)


def industry(code):
    return _get('/industry', {'code': code})
