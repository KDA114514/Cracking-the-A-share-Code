# -*- coding: utf-8 -*-
"""新浪数据源：个股、单指数、批量指数、行业板块（东财不稳定时的兜底）。"""
import json
import re

from core.codes import market_of
from core.net import http_get


def sina_stock(code):
    try:
        txt = http_get(f"http://hq.sinajs.cn/list={market_of(code)}{code}",
                       {'Referer': 'https://finance.sina.com.cn'}, 'gbk')
        m = re.search(r'="([^"]*)"', txt)
        if not m:
            return None
        f = m.group(1).split(',')
        if len(f) < 32 or not f[0]:
            return None
        price = float(f[3]); prev = float(f[2]); openp = float(f[1])
        chg = price - prev
        chg_pct = chg / prev * 100 if prev else 0.0
        return {'name': f[0], 'price': price, 'prev_close': prev, 'open': openp,
                'high': float(f[4]), 'low': float(f[5]),
                'volume': float(f[8]), 'amount': float(f[9]),
                'chg': chg, 'chg_pct': chg_pct, 'date': f[30], 'time': f[31]}
    except Exception:
        return None


def sina_index(sym):
    """单只指数（新浪简版，兜底用）。"""
    try:
        txt = http_get(f"http://hq.sinajs.cn/list=s_{sym}",
                       {'Referer': 'https://finance.sina.com.cn'}, 'gbk')
        m = re.search(r'="([^"]*)"', txt)
        if not m:
            return None
        f = m.group(1).split(',')
        if len(f) < 4:
            return None
        # 新浪指数 s_ 格式：名称,当前点位,涨跌额,涨跌幅%,成交量(手),成交额(万)
        return {'name': f[0], 'price': float(f[1]), 'chg': float(f[2]), 'chg_pct': float(f[3])}
    except Exception:
        return None


def sina_indices(syms):
    """批量指数行情（新浪全量格式，带日期/时间/成交额，一次请求取全）。

    休市时返回最近一个交易日的收盘快照；开市时返回最新盘中快照。
    """
    out = {}
    try:
        txt = http_get("http://hq.sinajs.cn/list=" + ",".join(syms),
                       {'Referer': 'https://finance.sina.com.cn'}, 'gbk')
        for line in txt.splitlines():
            m = re.search(r'hq_str_([a-z0-9]+)="([^"]*)"', line)
            if not m:
                continue
            f = m.group(2).split(',')
            # 全量格式：0名称,1今开,2昨收,3现价,...,9成交额,...,30日期,31时间
            if len(f) < 32 or not f[0] or not f[3]:
                continue
            prev = float(f[2]) if f[2] else 0.0
            price = float(f[3])
            chg = price - prev if prev else 0.0
            def fnum(i):
                try:
                    return float(f[i])
                except Exception:
                    return None
            out[f[0]] = {
                'name': f[0], 'price': price, 'prev_close': prev,
                'open': fnum(1), 'high': fnum(4), 'low': fnum(5),
                'chg': chg,
                'chg_pct': (chg / prev * 100) if prev else 0.0,
                'amount': float(f[9]) if f[9] else 0.0,
                'date': f[30], 'time': f[31],
            }
    except Exception:
        out = {}
    if not out:
        for sym in syms:
            idx = sina_index(sym)
            if idx:
                out[idx['name']] = idx
    return out


def sina_sector_rank():
    """新浪行业板块涨跌（东财不稳定时的兜底源）。"""
    txt = http_get('http://vip.stock.finance.sina.com.cn/q/view/newSinaHy.php',
                   {'Referer': 'https://finance.sina.com.cn'}, 'gbk')
    body = txt[txt.find('{'):txt.rfind('}') + 1]
    rows = []
    for _, v in json.loads(body).items():
        f = v.split(',')
        if len(f) >= 6:
            try:
                rows.append((f[1].strip(), float(f[5])))
            except Exception:
                pass
    rows.sort(key=lambda x: x[1], reverse=True)
    if not rows:
        return [], []
    return rows[:5], rows[-5:][::-1]
