# -*- coding: utf-8 -*-
"""HTTP 取数：统一 UA、超时与解码方式，失败由调用方兜底。"""
import urllib.request

from core.config import UA


def http_get(url, headers=None, decode='utf-8', timeout=9):
    h = dict(UA)
    h.update(headers or {})
    req = urllib.request.Request(url, headers=h)
    with urllib.request.urlopen(req, timeout=timeout) as r:
        return r.read().decode(decode, 'ignore')
