# -*- coding: utf-8 -*-
"""腾讯行情数据源：A 股用于补充 PE/PB/市值/换手/振幅（东财失败时兜底）；
港股走腾讯 hk 接口（通达信代码表不含港股，只能走公网）。
"""
import re
from datetime import datetime

from core.codes import market_of
from core.net import http_get


def hk_code(code):
    """港股代码补足 5 位：700 → 00700。"""
    c = (code or '').strip()
    return '0' * max(0, 5 - len(c)) + c


def hk_stock(code):
    """腾讯港股行情；失败返回 None。"""
    try:
        c = hk_code(code)
        txt = http_get(f'http://qt.gtimg.cn/q=hk{c}',
                       {'Referer': 'https://gu.qq.com/'}, 'gbk')
        m = re.search(r'="([^"]*)"', txt)
        if not m:
            return None
        f = m.group(1).split('~')
        if len(f) < 35 or not f[1]:
            return None

        def fnum(i):
            try:
                return float(f[i])
            except Exception:
                return 0.0

        price = fnum(3)
        prev = fnum(4)
        if not prev:
            return None
        chg = price - prev
        stamp = f[30].strip().replace('/', '-')
        try:
            snapshot = datetime.strptime(stamp, '%Y-%m-%d %H:%M:%S')
        except ValueError:
            date, time = '', ''
        else:
            date, time = snapshot.date().isoformat(), snapshot.time().isoformat()
        return {'name': f[1], 'code': c, 'market': 'hk', 'price': price,
                'prev_close': prev, 'open': fnum(5) or price,
                'high': fnum(33) or price, 'low': fnum(34) or price,
                'volume': fnum(6), 'amount': None, 'date': date, 'time': time,
                'chg': chg, 'chg_pct': chg / prev * 100,
                'pe': fnum(39) or None, 'total_mv': (fnum(45) * 1e8) or None}
    except Exception:
        return None


def tencent_stock(code):
    try:
        txt = http_get(f"http://qt.gtimg.cn/q={market_of(code)}{code}",
                       {'Referer': 'https://gu.qq.com/'}, 'gbk')
        m = re.search(r'="([^"]*)"', txt)
        if not m:
            return {}
        f = m.group(1).split('~')
        if len(f) < 50:
            return {}

        def fnum(i):
            try:
                return float(f[i])
            except Exception:
                return None
        return {'pe': fnum(39), 'pb': fnum(46),
                'float_mv': (fnum(44) * 1e8) if fnum(44) is not None else None,
                'total_mv': (fnum(45) * 1e8) if fnum(45) is not None else None,
                'turnover': fnum(38), 'amp': fnum(43), 'vol_ratio': fnum(49)}
    except Exception:
        return {}


def hk_index(symbol):
    """港股指数行情（HSI / HSTECH 等字母代码），走腾讯 hk 接口。

    返回结构与 hk_stock 对齐，但没有 PE/PB/市值 —— 指数没有这些字段。
    """
    sym = (symbol or '').strip().upper()
    if not sym:
        return None
    try:
        txt = http_get(f'http://qt.gtimg.cn/q=hk{sym}',
                       {'Referer': 'https://gu.qq.com/'}, 'gbk')
        m = re.search(r'="([^"]*)"', txt)
        if not m:
            return None
        f = m.group(1).split('~')
        if len(f) < 35 or not f[1]:
            return None

        def fnum(i):
            try:
                return float(f[i])
            except Exception:
                return 0.0

        price = fnum(3)
        prev = fnum(4)
        if not prev or not price:
            return None
        chg = price - prev
        stamp = f[30].strip().replace('/', '-')
        try:
            snapshot = datetime.strptime(stamp, '%Y-%m-%d %H:%M:%S')
        except ValueError:
            date, time = '', ''
        else:
            date, time = snapshot.date().isoformat(), snapshot.time().isoformat()
        return {'name': f[1], 'code': sym, 'market': 'idx',
                'price': price, 'prev_close': prev, 'open': fnum(5) or price,
                'high': fnum(33) or price, 'low': fnum(34) or price,
                'volume': fnum(6), 'amount': None,
                'date': date, 'time': time,
                'chg': chg, 'chg_pct': chg / prev * 100,
                'pe': None, 'total_mv': None}
    except Exception:
        return None
