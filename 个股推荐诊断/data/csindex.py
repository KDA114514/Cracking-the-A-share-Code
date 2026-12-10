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
import os

from core.config import BASE
from core.net import http_get

_BASE = ('https://www.csindex.com.cn/csindex-home/perf/index-perf'
         '?indexCode=%s&startDate=%s&endDate=%s')

# 估值是日频数据：当天算过就别再拉。落盘而不只是放内存，否则服务一重启
# 每个指数诊断就要重新等一次 5 年数据（首次实测约 1 秒）。
_CACHE_DIR = os.path.join(BASE, 'cache', 'index-valuation')
_CACHE = {}


def _cache_read(code, today):
    """先看进程内，再看磁盘；只认当天写的那份。"""
    hit = _CACHE.get(code)
    if hit and hit[0] == today:
        return hit[1]
    try:
        with open(os.path.join(_CACHE_DIR, code + '.json'), encoding='utf-8') as f:
            d = json.load(f)
        if d.get('date') == today:
            out = d.get('value') or {}
            _CACHE[code] = (today, out)
            return out
    except Exception:
        pass
    return None


def _cache_write(code, today, value):
    _CACHE[code] = (today, value)
    try:
        os.makedirs(_CACHE_DIR, exist_ok=True)
        with open(os.path.join(_CACHE_DIR, code + '.json'), 'w', encoding='utf-8') as f:
            json.dump({'date': today, 'value': value}, f, ensure_ascii=False)
    except Exception:
        pass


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
    cached = _cache_read(c, today)
    if cached is not None:
        return cached

    start, end = _years_ago(years)
    try:
        # 超时收紧到 6 秒：这是诊断请求里的同步调用，不能让它拖住整页。
        # 超时就返回 {}，前端显示「暂无」，比卡住好。
        raw = http_get(_BASE % (c, start, end),
                       {'Referer': 'https://www.csindex.com.cn/'}, 'utf-8', timeout=6)
        rows = (json.loads(raw).get('data')) or []
    except Exception:
        return {}
    if not rows:
        _cache_write(c, today, {})
        return {}

    # 指数刚发布初期 peg 是空的（北证50 前几十个交易日全为 null），
    # 那些日子没有估值，不能算进分位——否则分母被撑大、分位被压低。
    pegs = []      # [(日期, 值)]，按接口原始顺序（升序）
    for row in rows:
        try:
            v = float(row.get('peg'))
        except (TypeError, ValueError):
            continue
        if v > 0:  # 亏损期 peg 可能为 0 或负，同样不参与分位
            pegs.append((str(row.get('tradeDate') or ''), v))
    if not pegs:
        _cache_write(c, today, {})
        return {}

    # 分位必须配「最新估值」，不能拿末尾某个旧值冒充今天。
    # 接口末行 peg 缺失时，明确降级：把时点标为最后有值那天，前端照实显示。
    last_date, current = pegs[-1]
    values = [v for _, v in pegs]
    quantile = sum(1 for p in values if p <= current) / len(values)
    out = {'pe': round(current, 2), 'pe_quantile': round(quantile, 4),
           'samples': len(values), 'date': last_date,
           'window_years': years, 'source': '中证指数官网'}
    _cache_write(c, today, out)
    return out


# ---- 股息率：中证 indicator.xls（滚动 ~21 行，需按日滚存才够算分位）----
_IND_URL = ('https://oss-ch.csindex.com.cn/static/html/csindex/public/uploads/'
            'file/autofile/indicator/%sindicator.xls')
_DIV_DIR = os.path.join(BASE, 'cache', 'index-div')


def _div_hist_path(code):
    return os.path.join(_DIV_DIR, code + '.json')


def _div_load(code):
    """读已滚存的 {日期: 股息率1}。"""
    try:
        with open(_div_hist_path(code), encoding='utf-8') as f:
            return json.load(f) or {}
    except Exception:
        return {}


def index_dividend(code):
    """中证指数股息率。返回 {div, div_quantile, samples, date, source}。

    `indicator.xls` 只给最近约 21 个交易日，且是**滚动窗口**——今天不存，明天
    那几行就没了。所以每次取到就把当天值并进 `cache/index-div/<code>.json`，
    样本够了（>=250 个交易日）才给分位，不够就只给当前值。

    口径取「股息率1（总股本）D/P1」，与 PE 用的总股本口径一致。
    """
    c = (code or '').strip()
    if len(c) != 6 or not c.isdigit():
        return {}
    today = datetime.date.today().strftime('%Y%m%d')

    hist = _div_load(c)
    cur_today = hist.get(today)

    # 当天已经滚存过就不必再拉（xls 一天只变一次）
    if not cur_today:
        try:
            import io
            import urllib.request
            import xlrd
            req = urllib.request.Request(
                _IND_URL % c,
                headers={'User-Agent': 'Mozilla/5.0',
                         'Referer': 'https://www.csindex.com.cn/'})
            raw = urllib.request.urlopen(req, timeout=8).read()
            sh = xlrd.open_workbook(file_contents=raw).sheet_by_index(0)
            if sh.nrows < 2 or sh.ncols < 9:
                return {}
            got = 0
            for r in range(1, sh.nrows):
                d = str(sh.cell_value(r, 0) or '').strip()
                if len(d) != 8 or not d.isdigit():
                    continue
                try:
                    v = float(sh.cell_value(r, 8))   # 股息率1（总股本）
                except (TypeError, ValueError):
                    continue
                if v > 0:
                    hist[d] = round(v, 4)
                    got += 1
            if got:
                os.makedirs(_DIV_DIR, exist_ok=True)
                with open(_div_hist_path(c), 'w', encoding='utf-8') as f:
                    json.dump(hist, f, ensure_ascii=False)
        except Exception:
            # 拿不到就用手上已有的样本，别让整段诊断因它失败
            pass

    if not hist:
        return {}

    days = sorted(hist)
    last = days[-1]
    cur = hist[last]
    out = {'div': round(cur, 2), 'date': last, 'samples': len(days),
           'source': '中证指数官网 indicator.xls'}
    # 分位至少要一年样本才有意义；不够就明说还差多少，不编一个数字
    if len(days) >= 250:
        vals = [hist[d] for d in days]
        out['div_quantile'] = round(sum(1 for v in vals if v <= cur) / len(vals), 4)
        out['window_days'] = len(days)
    else:
        out['div_quantile'] = None
        out['need_days'] = 250 - len(days)
    return out
