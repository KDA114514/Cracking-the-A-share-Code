# -*- coding: utf-8 -*-
"""中证指数官网估值源：PE 与 5 年分位。

`index-perf` 是免费无 key 的日频接口，`peg` 字段就是滚动市盈率。一次请求拿完
5 年（实测 1218 行 / 0.5s），足够算分位。

两个必须注意的地方：
- 日期格式必须是 `YYYYMMDD`，带横杠时接口会静默截断区间
- 只覆盖中证系指数；深证系列（创业板指 399006）返回空数组，不报错
"""
import datetime
import json

from core.net import http_get

_BASE = ('https://www.csindex.com.cn/csindex-home/perf/index-perf'
         '?indexCode=%s&startDate=%s&endDate=%s')

# 进程内缓存：{code: (日期, 结果)}。估值是日频数据，同一天不必重复拉。
_CACHE = {}


def _years_ago(years):
    today = datetime.date.today()
    try:
        start = today.replace(year=today.year - years)
    except ValueError:  # 2 月 29 日
        start = today.replace(year=today.year - years, day=28)
    return start.strftime('%Y%m%d'), today.strftime('%Y%m%d')


def index_valuation(code, years=5):
    """指数 PE 与分位。

    code 是 6 位数字（000300 / 899050）。返回：

        {'pe': 13.07, 'pe_quantile': 0.671, 'samples': 1218,
         'date': '20261209', 'window_years': 5, 'source': '中证指数官网'}

    取不到（非中证系指数、接口异常）返回 {}，由调用方决定怎么说明。
    """
    c = (code or '').strip()
    if len(c) != 6 or not c.isdigit():
        return {}
    today = datetime.date.today().strftime('%Y%m%d')
    cached = _CACHE.get(c)
    if cached and cached[0] == today:
        return cached[1]

    start, end = _years_ago(years)
    try:
        raw = http_get(_BASE % (c, start, end),
                       {'Referer': 'https://www.csindex.com.cn/'}, 'utf-8')
        rows = (json.loads(raw).get('data')) or []
    except Exception:
        return {}
    if not rows:
        _CACHE[c] = (today, {})
        return {}

    pegs = []
    last_date = ''
    for row in rows:
        try:
            v = float(row.get('peg'))
        except (TypeError, ValueError):
            continue
        if v > 0:  # 亏损期 peg 可能为 0 或负，不参与分位
            pegs.append(v)
            last_date = str(row.get('tradeDate') or last_date)
    if not pegs:
        _CACHE[c] = (today, {})
        return {}

    current = pegs[-1]
    quantile = sum(1 for p in pegs if p <= current) / len(pegs)
    out = {'pe': round(current, 2), 'pe_quantile': round(quantile, 4),
           'samples': len(pegs), 'date': last_date,
           'window_years': years, 'source': '中证指数官网'}
    _CACHE[c] = (today, out)
    return out
