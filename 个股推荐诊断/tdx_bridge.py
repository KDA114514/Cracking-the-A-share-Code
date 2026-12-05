import json
import os
import urllib.parse
import urllib.request

BASE = os.environ.get('TDX_BRIDGE_BASE', 'http://127.0.0.1:9010').rstrip('/')
ENABLED = os.environ.get('TDX_BRIDGE_DISABLE', '') not in ('1', 'true', 'True')

_TIMEOUT = float(os.environ.get('TDX_BRIDGE_TIMEOUT', '6'))


def _get(path, params=None, timeout=None):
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
    return _get('/stock', {'code': code})


def quote(codes):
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
    if isinstance(codes, (list, tuple)):
        codes = ','.join(codes)
    return _get('/index/quote', {'codes': codes}, timeout=timeout)


def industry(code):
    return _get('/industry', {'code': code})
