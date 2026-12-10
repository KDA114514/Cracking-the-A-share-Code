# -*- coding: utf-8 -*-
"""市场环境：指数时点判断、风格、板块温度、领涨领跌命中。"""
import datetime
import time
from concurrent.futures import ThreadPoolExecutor

from data.eastmoney import sector_page
from data.sina import sina_sector_rank
from stock_kb import MARKET_CONTEXT

_WEEK_CN = ['周一', '周二', '周三', '周四', '周五', '周六', '周日']


def _date_cn(d):
    try:
        dt = datetime.datetime.strptime(d, '%Y-%m-%d')
        return f"{d}（{_WEEK_CN[dt.weekday()]}）"
    except Exception:
        return d


def build_market_env(market, q=None):
    """按最新指数行情生成「市场环境」：开市=最新盘中，休市=最近收盘。

    返回 (日期标签, 风格判断, 指数+成交额说明)。
    """
    if not market:
        return (MARKET_CONTEXT['date'], MARKET_CONTEXT['style'],
                '指数行情未获取，以下沿用最近收盘报告语境')

    first = market.get('上证指数') or next(iter(market.values()))
    d = first.get('date') or ((q or {}).get('date') or '')
    t = first.get('time') or ((q or {}).get('time') or '')
    now = datetime.datetime.now(datetime.timezone(datetime.timedelta(hours=8)))
    today = now.strftime('%Y-%m-%d')

    phase = '最近收盘'
    if d == today:
        hm = t[:5] if t else now.strftime('%H:%M')
        if hm < '09:30':
            phase = '盘前'
        elif hm <= '11:30' or ('13:00' <= hm <= '15:00'):
            phase = '盘中实时'
        elif '11:30' < hm < '13:00':
            phase = '午间休市'
        else:
            phase = '收盘'

    date_label = _date_cn(d) if d else _date_cn(today)
    note = '，'.join(f"{n} {v['chg_pct']:+.2f}%" for n, v in market.items())
    amt = ((market.get('上证指数', {}).get('amount') or 0)
           + (market.get('深证成指', {}).get('amount') or 0))
    if amt > 0:
        suffix = '（当日累计）' if phase in ('盘中实时', '午间休市') else ''
        note += f"；两市成交约 {amt / 1e12:.2f} 万亿{suffix}"
    note += f"（{phase}）"

    def _p(name):
        return market.get(name, {}).get('chg_pct')

    hs300, zz500, zz1000 = _p('沪深300'), _p('中证500'), _p('中证1000')
    if None not in (hs300, zz500, zz1000):
        if zz1000 > zz500 > hs300:
            style = '小盘强于大盘（中证1000 > 中证500 > 沪深300），小盘/题材相对活跃'
        elif hs300 > zz500 > zz1000:
            style = '大盘权重相对抗跌（沪深300 > 中证500 > 中证1000），小盘成长承压'
        else:
            style = '大小盘分化不明显（按上述指数涨跌幅排序）'
    else:
        style = '风格分化以指数涨跌幅为准'
    return (date_label, style, note)


def sector_rank(tries=2):
    """行业板块涨跌幅排行：东财优先，新浪兜底。

    返回 (领涨, 领跌, 数据源)。最新交易日收盘或盘中实时，随行情节拍。
    东财单页最多 100 条，因此领涨取降序页、领跌取升序页，避免「跌幅榜」取到
    涨幅榜尾部（仍是上涨板块）的错误。
    """
    # 涨跌两页互不依赖，用线程池并发，别把两次网络往返叠起来。
    # 东财这个接口经常整站 RemoteDisconnected：一次拿不到就直接走新浪兜底，
    # 不再 sleep 0.3s 重试第二次——实测那样稳定多花 300ms 且仍然失败。
    with ThreadPoolExecutor(max_workers=2) as pool:
        for i in range(tries):
            try:
                f_hot = pool.submit(sector_page, 1, 10)
                f_cold = pool.submit(sector_page, 0, 10)
                hot = (f_hot.result() or [])[:5]
                cold = (f_cold.result() or [])[:5]
                if hot:
                    return hot, cold, '东方财富行业板块'
            except Exception:
                pass
            # 东财连不上就别再重试了，fallback 比空等快
            break
    try:
        hot, cold = sina_sector_rank()
        if hot or cold:
            return hot, cold, '新浪行业板块'
    except Exception:
        pass
    return [], [], ''


def _sector_hit(industry, rows):
    """在板块排行里找个股所属行业（名称包含 / 2 字片段兜底）。"""
    ind = (industry or '').strip()
    if not ind or ind in ('未获取', '—'):
        return None
    for n, c in rows:
        if n == ind or n in ind or ind in n:
            return (n, c)
    for n, c in rows:
        for i in range(len(ind) - 1):
            if ind[i:i + 2] in n:
                return (n, c)
    return None
