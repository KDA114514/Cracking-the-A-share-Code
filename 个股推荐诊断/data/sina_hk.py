# -*- coding: utf-8 -*-
"""新浪港股行情：腾讯接口的备份源，避免港股诊断单点。

腾讯一次请求给得最全（含 PB / 换手率 / 振幅），但一旦它不通，整个港股诊断就
挂了。新浪 `rt_hk` 能给出价格、开高低、成交额、PE 与 52 周区间，够撑住基本盘。

字段位置与 A 股那套完全不同。实测 `00700`（腾讯对照：开 346.60 / 高 350.40 /
低 344.60 / 现 347.60）确定下来的含义：

    0 英文名  1 中文名  3 昨收  4 最高  5 最低  6 现价  7 涨跌  8 涨跌幅(%)
    11 成交额 12 成交量 13 PE  15 52周高  16 52周低  17 日期 18 时间

两个容易抄错的地方：**第 6 位才是现价**（不是第 4 位），**第 4 位是最高不是开盘**。
这个接口不给开盘价，所以 `open` 留 None，不拿别的字段顶替。
"""
import re

from core.net import http_get

_HEADERS = {'Referer': 'https://finance.sina.com.cn'}


def _fnum(fields, i):
    try:
        v = float(fields[i])
    except (IndexError, TypeError, ValueError):
        return None
    return v


def hk_stock_sina(code):
    """新浪港股行情；取不到返回 None。

    返回结构与 `tencent.hk_stock()` 对齐，缺的字段留 None（PB / 换手率 / 振幅
    新浪不给），由调用方决定怎么补。
    """
    c = (code or '').strip()
    if not c:
        return None
    raw_code = '0' * max(0, 5 - len(c)) + c
    try:
        txt = http_get('http://hq.sinajs.cn/list=rt_hk' + raw_code, _HEADERS, 'gbk')
    except Exception:
        return None
    m = re.search(r'="([^"]*)"', txt or '')
    if not m:
        return None
    f = m.group(1).split(',')
    if len(f) < 19 or not f[1].strip():
        return None

    price = _fnum(f, 6)
    prev = _fnum(f, 3)
    if not price or not prev:
        return None

    chg = _fnum(f, 7)
    if chg is None:
        chg = price - prev
    chg_pct = _fnum(f, 8)
    if chg_pct is None and prev:
        chg_pct = chg / prev * 100

    date_raw = f[17].strip().replace('/', '-')
    return {
        'name': f[1].strip(), 'code': raw_code, 'market': 'hk',
        'price': price, 'prev_close': prev,
        # 新浪港股不给开盘价，high/low 在 4/5 位。open 留 None，不拿 high 顶替。
        'open': None, 'high': _fnum(f, 4), 'low': _fnum(f, 5),
        'volume': _fnum(f, 12), 'amount': _fnum(f, 11),
        'date': date_raw, 'time': f[18].strip(),
        'chg': chg, 'chg_pct': chg_pct,
        'pe': _fnum(f, 13), 'pb': None, 'turnover': None, 'amp': None,
        'total_mv': None,
        'week52_high': _fnum(f, 15), 'week52_low': _fnum(f, 16),
        'source': '新浪港股',
    }
