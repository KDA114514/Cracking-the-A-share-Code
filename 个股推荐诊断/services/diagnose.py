# -*- coding: utf-8 -*-
"""诊断主流程：行情 + 估值/行业 + 档案 → 三部分长文。

原则：
- 行情：通达信桥优先（价/量/额），失败回退新浪 / 东财。
- 估值/行业/板块：始终走东财（失败靠腾讯兜底），不用通达信口径。
- 档案：本地 STOCK_KB → 动态画像 → 行业口径（见 services.knowledge）。
"""
import datetime
import re

import tdx_bridge
from core.codes import valid_code
from core.config import DISCLAIMER
from data.bridge import bridge_indices
from data.csindex import index_dividend, index_valuation
from data.eastmoney import em_hk_f10, em_hk_stock, em_quote, em_stock, f10_industry
from data.sina import sina_indices, sina_stock
from data.sina_hk import hk_stock_sina
from data.tencent import hk_index, hk_stock, tencent_stock
from services.knowledge import classify_mv, fmt_yi, load_kb
from services.market import _sector_hit, build_market_env, sector_rank
from services.suggest import resolve_code
from stock_kb import ASOF, HK_INDUSTRIES, MARKET_CONTEXT, STOCK_KB


def hk_industry_of(name):
    """港股行业归类：命中关键词即返回该行业，否则空串。"""
    for words, industry in HK_INDUSTRIES:
        if any(w in (name or '') for w in words):
            return industry
    return ''


def _merge_hk_f10(kb, f10, name):
    """把东财港股 F10 的事实并进档案，覆盖「未收录」那套空话。

    只替换有真实来源的字段（本质/产业链/标签），拿不到的保持原样 ——
    宁可留着「未收录」，也不拿行业口径冒充个股资料。
     """
    out = dict(kb)
    profile = f10.get('profile') or ''
    business = f10.get('main_business') or ''
    industry = f10.get('industry') or ''

    # 一句话本质：优先公司简介首句，其次主营业务摘要
    if profile:
        head = re.split(r'[。.;]', profile, maxsplit=1)[0].strip()
        out['one_liner'] = (head + '。') if head else profile[:120]
    elif business:
        out['one_liner'] = business[:120]

    if business or industry:
        chain = '行业：' + (industry or '港股')
        if business:
            chain += ' · 主营：' + re.split(r'[。]', business, maxsplit=1)[0][:80]
        out['chain'] = chain

    facts = []
    if f10.get('listing_date'):
        facts.append('上市 ' + f10['listing_date'])
    if f10.get('employees'):
        facts.append('员工 %s 人' % f10['employees'])
    if f10.get('reg_place'):
        facts.append('注册地 ' + f10['reg_place'])
    if facts:
        out['tag'] = ' / '.join(facts)

    src = list(out.get('sources') or [])
    src.insert(0, '东方财富港股 F10：公司资料 / 主营构成（%s）' % name)
    out['sources'] = src
    return out


def build_hk_diagnosis(code, matched, resolve_src, text):
    """港股诊断：行情走腾讯 hk 接口，估值/行业走东财（116 前缀）。

    港股没有 STOCK_KB 档案，load_kb 会走动态画像分支，其余三部分复用同一套。
    """
    # 腾讯为主；它整条不通时回退新浪，别让港股诊断单点挂掉。
    q = hk_stock(code)
    if not q or (q.get('price') or 0) <= 0:
        q = hk_stock_sina(code)
    if not q or (q.get('price') or 0) <= 0:
        return {'ok': False, 'msg': f'{code} 未查到有效港股行情（腾讯与新浪均无返回）。'}

    # 东财 push2 对港股经常 RemoteDisconnected，带退避重试一次要 3 秒还常常落空。
    # 腾讯已经有 PE/PB/换手率/振幅/成交额时就不该再等它——只有真缺字段才补。
    need_em = bool(
        q.get('pe') is None or q.get('pb') is None or q.get('turnover') is None
        or q.get('total_mv') is None or q.get('amount') is None
    )
    e = em_hk_stock(code) if need_em else {}
    name = q.get('name') or e.get('name') or matched or code
    name = re.sub(r'[（(](?:已迁移|已切换|已退市|退市|已转板)[）)]$', '', name).strip() or name

    # 腾讯一次就把成交额/PB/换手率给全了，东财只当补充——它 push2 对港股
    # 经常 RemoteDisconnected，2 次重试后回 {}，不能让它当主力源。
    total_mv = e.get('total_mv') or q.get('total_mv')
    float_mv = e.get('float_mv')
    pe = q.get('pe') or e.get('pe')
    pb = q.get('pb') or e.get('pb')
    turnover = q.get('turnover') or e.get('turnover')
    if q.get('amount') is None and e.get('amount') is not None:
        q['amount'] = e.get('amount')
    amp = q.get('amp') or ((q['high'] - q['low']) / q['prev_close'] * 100
                           if q.get('prev_close') and q.get('high') and q.get('low') else None)

    def pe_level():
        if pe is None:
            return '未知'
        if pe <= 0:
            return '亏损'
        if pe <= 15:
            return '低'
        if pe <= 30:
            return '中'
        if pe <= 50:
            return '偏高'
        return '高'

    industry = hk_industry_of(name) or e.get('industry') or '港股'
    meta = {'pe': pe, 'pb': pb, 'total_mv': total_mv, 'float_mv': float_mv,
            'industry': industry, 'board': e.get('board') or '—',
            'pe_level': pe_level(), 'mv_class': classify_mv(total_mv),
            'turnover': turnover, 'amp': amp}

    # 港股没有本地档案库，F10 是「一句话本质」唯一能落到真实业务上的来源。
    # 取不到就保持原来的「未收录」措辞，不编。
    # `e` 空了说明东财 push2 这轮不通；它的行业/板块也一起没了，用 F10 的行业补。
    f10 = em_hk_f10(code)
    if f10:
        industry = f10.get('industry') or industry

    kb, deep, mode = load_kb(code, name, industry, meta)
    if f10 and not deep:
        kb = _merge_hk_f10(kb, f10, name)
        # 档案里已经有真实公司资料（简介/主营/上市日期/员工数），
        # 但这套内容来自 F10 而不是本地 STOCK_KB，所以单开一个 mode 让前端
        # 别再说「暂无个股级资料」——那句话只有纯行业推演时才成立。
        deep, mode = True, 'f10'

    market = bridge_indices() or sina_indices(
        ['sh000001', 'sz399001', 'sz399006',
         'sh000905', 'sh000852', 'sh000300'])
    env_date, env_style, market_note = build_market_env(market, q)
    hot, cold, sec_src = sector_rank()
    stamp = ' '.join(filter(None, (q.get('date'), q.get('time'))))

    return {
        'ok': True, 'code': code, 'name': name, 'deep': deep, 'kb_mode': mode,
        'resolve': resolve_src, 'matched': matched,
        'quote': q,
        'extra': {'industry': industry, 'board': meta['board'],
                  'total_mv': fmt_yi(total_mv), 'float_mv': fmt_yi(float_mv),
                  'pe': pe, 'pb': pb, 'pe_level': meta['pe_level'],
                  'turnover': round(turnover, 2) if turnover else None,
                  'mv_class': meta['mv_class'],
                  'amp': round(amp, 2) if amp else None},
        'part1': _part1(kb, q, meta, market, market_note, deep, env_date, env_style,
                        hot, cold, sec_src),
        'part2': _part2(kb, q, meta, deep),
        'part3': _part3(kb, q, meta, deep),
        'market': market,
        'market_env': {'date': env_date, 'style': env_style, 'note': market_note,
                       'hot': hot, 'cold': cold, 'sector_src': sec_src},
        'asof': (f'{stamp} · {q.get("source") or "腾讯港股行情"}'
                 if stamp else f'{q.get("source") or "腾讯港股行情"} · 时点未知'),
        'kb_sources': kb.get('sources', []),
    }



def _index_kline_stats(symbol):
    """从桥的指数 K 线里算均线位置与年高回撤；取不到就返回空字典。

    桥的 /kline?index=1 一直有这能力，早前仓里零调用，所以均线/回撤全是空白。
    """
    try:
        rows = tdx_bridge.kline(symbol, count=250, index=True)
    except Exception:
        return {}
    # tdx_bridge._get 已经把 body['data'] 拆出来，这里拿到的就是 bar 列表。
    bars = rows.get('bars') if isinstance(rows, dict) else rows
    if not isinstance(bars, list) or len(bars) < 20:
        return {}
    closes = []
    amounts = []
    for bar in bars:
        try:
            closes.append(float((bar or {}).get('close')))
        except Exception:
            closes.append(None)
            continue
        # 成交额与收盘价一一对应；缺值补 None，别让后面的下标错位
        try:
            a = float((bar or {}).get('amount'))
            amounts.append(a if a > 0 else None)
        except Exception:
            amounts.append(None)
    # 均线只能算「末尾连续有效」的那一段。
    # 过滤掉中间的 None 再取最后 20 个，等于把缺值那天前后的日子拼起来，
    # 名义 20 日均实际跨了更长的时间窗 —— 那不是 20 日均，只是看起来像。
    def _tail(values, n):
        """末尾连续非 None 的 n 项（升序返回）；不足 n 项返回 None。"""
        picked = []
        for v in reversed(values):
            if v is None:
                break
            picked.append(v)
            if len(picked) == n:
                return picked[::-1]
        return None

    t20 = _tail(closes, 20)
    if not t20:  # 最近 20 个交易日里有一天没收盘价，就不给均线
        return {}
    last = t20[-1]
    out = {'ma20': sum(t20) / 20}
    t60 = _tail(closes, 60)
    if t60:
        out['ma60'] = sum(t60) / 60
    t120 = _tail(closes, 120)
    if t120:
        out['ma120'] = sum(t120) / 120

    # 250 日高点与回撤也只用末尾连续段，避免拿跨窗的极值当「近 250 日最高」。
    t250 = _tail(closes, 250) or t120 or t60 or t20
    peak = max(t250)
    out['high_250'] = peak
    out['drawdown'] = (last - peak) / peak * 100 if peak else None

    # 成交额趋势同理：5 日均与 20 日均都要来自同一段"末尾连续有值"的数据。
    # 过滤后再取最后 N 个会把缺值两侧拼在一起，算出来的不是 5/20 日均。
    t20a = _tail(amounts, 20)
    if t20a:
        a5 = sum(t20a[-5:]) / 5
        a20 = sum(t20a) / 20
        out['amount_ma5'] = a5
        out['amount_ma20'] = a20
        # 比值 >1 表示近 5 日比 20 日基线活跃；用百分比表达更直观
        out['amount_ratio'] = (a5 / a20) if a20 else None
    return out


def _index_amount_trend_note(stats):
    """成交额趋势：5 日均 vs 20 日均，一句话说清是放量还是缩量。"""
    a5 = stats.get('amount_ma5')
    a20 = stats.get('amount_ma20')
    ratio = stats.get('amount_ratio')
    if not (a5 and a20 and ratio):
        return ''
    chg = (ratio - 1) * 100
    if ratio >= 1.3:
        zone = '明显放量'
        tail = '资金关注度抬升，但放量下跌时更该警惕。'
    elif ratio >= 1.08:
        zone = '温和放量'
        tail = '交投比过去一个月活跃。'
    elif ratio <= 0.7:
        zone = '明显缩量'
        tail = '观望情绪重，缩量突破的可靠性偏低。'
    elif ratio <= 0.92:
        zone = '小幅缩量'
        tail = '交投偏清淡。'
    else:
        zone = '量能基本持平'
        tail = ''
    return (f'近 5 日成交额均值 {a5 / 1e8:.0f} 亿元，20 日均值 {a20 / 1e8:.0f} 亿元，'
            f'比值 {ratio:.2f}（{chg:+.0f}%），{zone}。' + tail)


def _index_ma_note(price, stats):
    """均线位置一句话；至少要有 ma20 才有意义。"""
    if not stats.get('ma20'):
        return ''
    parts = []
    parts.append('站上 20 日线' if price >= stats['ma20'] else '跌破 20 日线')
    if stats.get('ma60'):
        parts.append('站上 60 日线' if price >= stats['ma60'] else '跌破 60 日线')
    if stats.get('ma120'):
        parts.append('站上 120 日线' if price >= stats['ma120'] else '跌破 120 日线')
    gap = (price - stats['ma20']) / stats['ma20'] * 100
    return f"{'、'.join(parts)}，距 20 日线 {gap:+.2f}%。"


def _index_drawdown_note(stats):
    if not stats.get('high_250') or stats.get('drawdown') is None:
        return ''
    return (f"近 250 日最高 {stats['high_250']:.2f} 点，当前较该高点回撤 "
            f"{abs(stats['drawdown']):.2f}%。")


def build_index_diagnosis(symbol, matched, resolve_src):
    """指数诊断：点位/涨跌/振幅/成交额 + 区间位置 + 与大盘的关系。

    指数没有 PE/PB/行业/十大股东，个股那套三部分模板套不上，所以单独出一份。
    取数优先通达信桥，桥不支持（如北证50）时回落到新浪。
    """
    from core import indices as idx_table

    name = idx_table.name_of_symbol(symbol) or matched or symbol
    is_hk = symbol.upper() in idx_table.HK_INDEX
    q = None
    src = ''
    if is_hk:
        q = hk_index(symbol)
        src = '腾讯港股指数'
    else:
        bridged = bridge_indices()
        if bridged:
            # bridge_indices() 返回 {名称: 行情}，按代码后缀匹配；早先按 'items' 取是死代码。
            tail = symbol[2:]
            for row in bridged.values():
                if str(row.get('code') or '').endswith(tail):
                    q = row
                    src = '通达信桥'
                    break
            if not q:
                q = bridged.get(name)
                if q:
                    src = '通达信桥'
        if not q:
            got = sina_indices([symbol])
            if got:
                q = got.get(name) or next(iter(got.values()))
                src = '新浪指数'

    if not q or (q.get('price') or 0) <= 0:
        extra = ''
        if symbol.startswith('bj'):
            extra = '该指数暂无可用的行情数据源（新浪与通达信桥均不提供北证50）。'
        return {'ok': False,
                'msg': f'{name}（{symbol}）未取到有效点位。{extra}'.strip()}

    price = q.get('price')
    chg = q.get('chg')
    chg_pct = q.get('chg_pct')
    # 新浪批量接口不返回昨收/高低，用点位和涨跌额反推，保证下面格式化不炸。
    prev = q.get('prev_close')
    if not prev and price is not None and chg is not None:
        prev = price - chg
    amp = None
    if prev and q.get('high') and q.get('low'):
        amp = (q['high'] - q['low']) / prev * 100
    amount = q.get('amount')

    stamp = ' '.join(filter(None, (q.get('date'), q.get('time'))))
    trend = '上涨' if (chg or 0) > 0 else ('下跌' if (chg or 0) < 0 else '平盘')
    strength = ''
    if chg_pct is not None:
        a = abs(chg_pct)
        strength = '小幅' if a < 0.5 else ('明显' if a < 1.5 else '大幅')

    amount_txt = ''
    if amount:
        if amount >= 1e8:
            amount_txt = f'{amount / 1e8:.0f} 亿元'
        elif amount >= 1e4:
            amount_txt = f'{amount / 1e4:.0f} 万元'

    stats = _index_kline_stats(symbol)
    # 估值只对 A 股中证系指数有意义；港股指数与深证系列取不到，返回 {}。
    idx_code = symbol[2:] if len(symbol) > 6 else symbol
    val = {} if is_hk else index_valuation(idx_code)
    # 股息率与 PE 同源（中证官网），但它是滚动 21 行窗口，分位要逐日滚存才够。
    div = {} if is_hk else index_dividend(idx_code)
    pct_txt = f'{chg_pct:+.2f}%' if chg_pct is not None else '涨跌幅未知'
    prev_txt = f'较昨收 {prev:.2f} 点' if prev is not None else ''
    part1 = (f'{name}当前 {price:.2f} 点，{prev_txt}{trend} '
             f'{abs(chg or 0):.2f} 点（{pct_txt}），{strength}波动。'
             + (f' 当日振幅 {amp:.2f}%，' if amp is not None else ' ')
             + (f'成交额约 {amount_txt}。' if amount_txt else ''))
    # ⑤ 成交额趋势（#49 诉求 4）：5 日均 vs 20 日均，补在①里一起说量能
    amt_note = _index_amount_trend_note(stats)
    if amt_note:
        part1 += amt_note

    # 区间位置：与当日高低点比
    pos = ''
    if q.get('high') and q.get('low') and price and q['high'] > q['low']:
        ratio = (price - q['low']) / (q['high'] - q['low'])
        if ratio >= 0.8:
            pos = '收在当日波动区间的上沿，尾盘偏强。'
        elif ratio <= 0.2:
            pos = '收在当日波动区间的下沿，尾盘偏弱。'
        else:
            pos = '处于当日波动区间中部，全天多空胶着。'
    part2 = pos or '当日区间数据不足，暂无区间位置判断。'
    # 区间位置从「只在日内」扩到均线与年高回撤：两者都以桥的日线为基数。
    ma_note = _index_ma_note(price, stats)
    if ma_note:
        part2 += ma_note
    dd_note = _index_drawdown_note(stats)
    if dd_note:
        part2 += dd_note

    peers = {}
    if not is_hk and symbol != 'sh000001':
        peers = sina_indices(['sh000001']) or {}
    peer_txt = ''
    if peers:
        one = peers.get('上证指数') or next(iter(peers.values()), None)
        if not one and peers:
            one = next(iter(peers.values()))
        if one and one.get('chg_pct') is not None and chg_pct is not None:
            diff = chg_pct - one['chg_pct']
            if abs(diff) < 0.15:
                peer_txt = f'与上证指数（{one["chg_pct"]:+.2f}%）基本同步。'
            elif diff > 0:
                peer_txt = f'跑赢上证指数（{one["chg_pct"]:+.2f}%）{diff:.2f} 个百分点。'
            else:
                peer_txt = f'跑输上证指数（{one["chg_pct"]:+.2f}%）{abs(diff):.2f} 个百分点。'
    part3 = peer_txt or ''

    # 估值分位：数据来自中证官网的滚动 PE，5 年样本算分位。
    val_lines = []
    if val:
        q_pct = val['pe_quantile'] * 100
        if q_pct >= 80:
            zone = '处于历史高位'
        elif q_pct >= 60:
            zone = '处于历史偏高位'
        elif q_pct >= 40:
            zone = '处于历史中位'
        elif q_pct >= 20:
            zone = '处于历史偏低位'
        else:
            zone = '处于历史低位'
        val_lines.append(
            f'滚动市盈率 {val["pe"]:.2f}，处于近 {val["window_years"]} 年 {q_pct:.1f}% 分位，'
            f'{zone}（样本 {val["samples"]} 个交易日，数据时点 {val["date"]}）。')
        if q_pct < 20:
            val_lines.append('估值在历史低位区间，向下空间相对有限，但低估值本身不构成买入理由，需配合趋势信号。')
        elif q_pct >= 80:
            val_lines.append('估值处于历史高位，注意均值回归压力，不宜在此位置重仓追高。')
    else:
        if is_hk:
            val_lines.append('港股指数暂无免费估值源，本段不提供 PE 分位。')
        else:
            val_lines.append('该指数不在中证官网收录范围内（如深证系列），暂无免费 PE 分位数据。')

    # 股息率：中证 indicator.xls 给当前值，分位要按日滚存够一年样本才给。
    if div:
        if div.get('div_quantile') is not None:
            dq = div['div_quantile'] * 100
            val_lines.append(
                f'股息率 {div["div"]:.2f}%，处于近 {div["samples"]} 个交易日 {dq:.1f}% 分位'
                f'（数据时点 {div["date"]}）。')
        else:
            val_lines.append(
                f'股息率 {div["div"]:.2f}%（数据时点 {div["date"]}）。'
                f'中证该接口只给最近约 21 个交易日，已在本地按日滚存 {div["samples"]} 天；'
                f'样本满 250 个交易日才给分位，还差 {div["need_days"]} 天。')

    return {
        'ok': True, 'code': symbol, 'name': name, 'market': 'idx',
        'deep': False, 'kb_mode': '指数',
        'resolve': resolve_src, 'matched': matched,
        'quote': {'name': name, 'code': symbol, 'price': price,
                  'prev_close': prev, 'open': q.get('open'), 'high': q.get('high'),
                  'low': q.get('low'), 'chg': chg, 'chg_pct': chg_pct,
                  'amount': amount, 'date': q.get('date'), 'time': q.get('time')},
        # pe 不再写死 None：中证系指数有真实滚动 PE，取不到才留空（前端显示 —）。
        'extra': {'industry': '指数', 'board': '—',
                  'pe': val.get('pe'), 'pb': None,
                  'pe_quantile': val.get('pe_quantile'),
                  'pe_window_years': val.get('window_years') if val else None,
                  'div': div.get('div'), 'div_quantile': div.get('div_quantile'),
                  'div_date': div.get('date'), 'div_samples': div.get('samples'),
                  'total_mv': None, 'float_mv': None,
                  'amp': round(amp, 2) if amp else None},
        # part1/2/3 与个股同构：都是「字符串数组」，前端 PartBlock 按段落渲染。
        'part1': [p for p in (part1,) if p],
        'part2': [p for p in (part2,) if p],
        'part3': val_lines,
        'part4': [p for p in (part3,) if p],
        'part_titles': ['① 点位与成交', '② 区间位置', '③ 估值分位', '④ 相对大盘'],
        'market_env': {'date': q.get('date') or '', 'style': '', 'note': '',
                       'hot': [], 'cold': [], 'sector_src': ''},
        'asof': f'{stamp} · {src}' if stamp else f'{src} · 时点未知',
        # 数据源要标全：日内高低来自行情源，均线/回撤来自桥的日线。
        'kb_sources': (['指数表', src]
                       + (['通达信桥日线'] if stats else [])
                       + (['中证指数官网（PE 与分位）'] if val else [])),
    }


def build_diagnosis(text):
    r = resolve_code(text)
    if not r:
        return {'ok': False, 'msg': f'未能识别「{text}」。可输入股票名称或 6 位 A 股代码（如 贵州茅台 / 600519），港股代码如 00700，指数名如 沪深300 / 恒生科技。'}
    code, matched, resolve_src, mkt = r

    if mkt == 'idx':
        return build_index_diagnosis(code, matched, resolve_src)
    if mkt == 'hk':
        return build_hk_diagnosis(code, matched, resolve_src, text)

    if not valid_code(code):
        return {'ok': False, 'msg': f'解析到的代码 {code} 不是有效的 6 位 A 股代码。'}
    # 通达信桥只负责【行情】——价/量/额/五档/K线，这部分实测与新浪、腾讯完全一致，
    # 但 PE、PB、行业、板块它给不了，或者口径与东财不一致（实测 PE 最多差 48%、
    # 银行股 PB 因净资产含少数股东权益差 18%），所以估值与分类一律回东财。
    b = tdx_bridge.stock(code)
    if b and (b.get('price') or 0) > 0:
        q = {k: b.get(k) for k in ('name', 'code', 'price', 'prev_close', 'open',
                                   'high', 'low', 'volume', 'amount', 'chg',
                                   'chg_pct', 'date', 'time', 'suspended')}
        q['date'] = q.get('date') or datetime.datetime.now().strftime('%Y-%m-%d')
        q['time'] = q.get('time') or datetime.datetime.now().strftime('%H:%M:%S')
        q['volume_unit'] = b.get('volume_unit') or '手'
        if b.get('suspended'):
            # 停牌：桥里把 chg/chg_pct 置空，这里补成 0 保证下游格式化不炸，并留标记
            q['chg'] = q.get('chg') or 0.0
            q['chg_pct'] = q.get('chg_pct') or 0.0
            q['suspended'] = True
    else:
        q = sina_stock(code)
        # 北交所老代码（4/8 开头）新浪常返回 0 价，用东财行情兜底
        if not q or (q.get('price') or 0) <= 0:
            q = em_quote(code)
        if q:
            q['volume_unit'] = '股'
    # 估值/行业/板块：始终走东财（失败再靠腾讯兜底），与接入通达信之前完全一致
    e = em_stock(code) or {}
    t = tencent_stock(code) or {}
    industry = e.get('industry') or ''
    if not industry:
        f10 = f10_industry(code)
        industry = f10.get('industry_short') or f10.get('industry3') or ''
    if not industry:
        industry = '（未获取）'

    if not q or (q.get('price') or 0) <= 0:
        return {'ok': False,
                'msg': f'{code} 未查到有效行情。请确认是 A 股个股代码'
                       f'（6 位；688 科创板、4/8/9 北交所），ETF/基金/债券不支持诊断。'}

    name = (q or {}).get('name') or matched or e.get('name') or STOCK_KB.get(code, {}).get('name') or code
    name = re.sub(r'[（(](?:已迁移|已切换|已退市|退市|已转板)[）)]$', '', name).strip() or name

    total_mv = e.get('total_mv') or t.get('total_mv')
    float_mv = e.get('float_mv') or t.get('float_mv')
    pe = e.get('pe') if e.get('pe') is not None else t.get('pe')
    pb = e.get('pb') if e.get('pb') is not None else t.get('pb')
    turnover = t.get('turnover')
    if turnover is None and float_mv and q:
        turnover = (q.get('amount') or 0) / float_mv * 100
    amp = t.get('amp')
    if amp is None and q and q.get('prev_close') and q.get('high') and q.get('low'):
        amp = (q['high'] - q['low']) / q['prev_close'] * 100

    def pe_level():
        if pe is None:
            return '未知'
        if pe <= 0:
            return '亏损'
        if pe <= 15:
            return '低'
        if pe <= 30:
            return '中'
        if pe <= 50:
            return '偏高'
        return '高'

    meta = {'pe': pe, 'pb': pb, 'total_mv': total_mv, 'float_mv': float_mv,
            'industry': industry, 'board': e.get('board') or '—',
            'pe_level': pe_level(), 'mv_class': classify_mv(total_mv),
            'turnover': turnover, 'amp': amp}

    kb, deep, mode = load_kb(code, name, industry, meta)

    # 指数：优先通达信桥（一次取全，不走公网反爬），失败回退新浪
    market = bridge_indices() or sina_indices(
        ['sh000001', 'sz399001', 'sz399006',
         'sh000905', 'sh000852', 'sh000300'])
    env_date, env_style, market_note = build_market_env(market, q)
    hot, cold, sec_src = sector_rank()

    part1 = _part1(kb, q, meta, market, market_note, deep, env_date, env_style,
                   hot, cold, sec_src)
    part2 = _part2(kb, q, meta, deep)
    part3 = _part3(kb, q, meta, deep)

    return {
        'ok': True, 'code': code, 'name': name, 'deep': deep, 'kb_mode': mode,
        'resolve': resolve_src, 'matched': matched,
        'quote': q,
        'extra': {'industry': industry, 'board': meta['board'],
                  'total_mv': fmt_yi(total_mv), 'float_mv': fmt_yi(float_mv),
                  'pe': pe, 'pb': pb, 'pe_level': meta['pe_level'],
                  'turnover': round(turnover, 2) if turnover else None,
                  'mv_class': meta['mv_class'],
                  'amp': round(amp, 2) if amp else None},
        'part1': part1, 'part2': part2, 'part3': part3,
        'market': market,
        'market_env': {'date': env_date, 'style': env_style, 'note': market_note,
                       'hot': hot, 'cold': cold, 'sector_src': sec_src},
        'asof': (f"{q['date']} {q['time']}" if q and q.get('date')
                 else f"档案资料截至 {ASOF}"),
        'kb_sources': kb.get('sources', []),
    }


def _q_snapshot(q, meta):
    if not q:
        return ('实时行情未获取（可能非交易时段或接口限流），'
                '以下价格相关的短线判断请务必以行情终端为准；档案与逻辑部分不受影响。')
    tag = '停牌/无成交，以下为最近成交价：' if q.get('suspended') else ''
    return tag + (
            f"现价 {q['price']:.2f} 元（{q['chg']:+.2f} / {q['chg_pct']:+.2f}%），"
            f"昨收 {q['prev_close']:.2f}、今开 {q['open']:.2f}，"
            f"最高/最低 {q['high']:.2f}/{q['low']:.2f}，成交额 {fmt_yi(q['amount'])}，"
            f"换手率 {meta['turnover']:.2f}%" if meta.get('turnover') is not None else
            f"现价 {q['price']:.2f} 元（{q['chg_pct']:+.2f}%），成交额 {fmt_yi(q['amount'])}")


# ---- 第一部分：市场行为影响 ----
def _mainline_hint(industry, name, hot=None, cold=None):
    """按最新板块涨跌排行判断个股所属行业是否处在资金主线。"""
    hot = hot or []
    cold = cold or []
    h = _sector_hit(industry, hot)
    if h:
        return (f"{name} 所属「{h[0]}」板块今日领涨（{h[1]:+.2f}%），"
                f"正处在资金主线方向。")
    c = _sector_hit(industry, cold)
    if c:
        return (f"{name} 所属「{c[0]}」板块今日领跌（{c[1]:+.2f}%），"
                f"短线承压，需等资金回流。")
    if industry and industry not in ('未获取', '—'):
        return (f"{name} 所属「{industry}」不在今日领涨/领跌前列，"
                f"跟随大盘与板块自身节奏，缺少板块级合力。")
    return f"{name} 所属行业未获取，主线定位以板块资金流为准。"


def _sector_note(hot, cold, src=''):
    if not hot and not cold:
        return '板块排行未获取'
    seg = []
    if hot:
        seg.append('领涨 ' + '、'.join(f"{n} {c:+.2f}%" for n, c in hot[:3]))
    if cold:
        seg.append('领跌 ' + '、'.join(f"{n} {c:+.2f}%" for n, c in cold[:2]))
    return '；'.join(seg) + (f"（{src}，最新时点）" if src else '')


def _part1(kb, q, meta, market, market_note, deep, env_date=None, env_style=None,
           hot=None, cold=None, sec_src=''):
    L = []
    L.append(f"【市场环境】{env_date or MARKET_CONTEXT['date']} {market_note}；"
             f"{env_style or MARKET_CONTEXT['style']}。")
    L.append(f"【板块温度】{_sector_note(hot, cold, sec_src)}。")
    L.append(f"【主线定位】{_mainline_hint(meta['industry'], kb['name'], hot, cold)}")
    L.append(f"【个股当日】{_q_snapshot(q, meta)}。行业 {meta['industry']}，"
             f"总市值 {fmt_yi(meta['total_mv'])}（{meta['mv_class']}）、"
             f"PE {meta['pe'] if meta['pe'] is not None else '—'}（{meta['pe_level']}水位）。")
    return L


# ---- 第二部分：自身炒作逻辑 ----
def _part2(kb, q, meta, deep):
    L = []
    L.append(f"【一句话本质】{kb['one_liner']}")
    L.append(f"【标签】{kb['tag']}")
    L.append(f"【产业链】{kb['chain']}")
    L.append(f"【利润空间】{kb['profit']}")
    L.append(f"【想象力】{kb['imagination']}")
    L.append(f"【客户/股东】{kb['anchor']}")
    L.append("【驱动】" + "".join(f"（{i+1}）{d}。" for i, d in enumerate(kb.get('driver', []))))
    L.append(f"【明牌度】{kb['bright']}")
    L.append(f"【弹性】{kb['elasticity']}")
    L.append(f"【指数关联】{kb['index_link']}")
    L.append(f"【资金参与】{kb['capital']}")
    L.append(f"【板块位置】{kb['peer']}")
    L.append(f"【估值位置】{kb['position']}"
             + (f" 实时：{_q_snapshot(q, meta)}。" if q else ""))
    L.append("【风险】" + "".join(f"（{i+1}）{r}。" for i, r in enumerate(kb.get('risk', []))))
    L.append("【来源】" + '；'.join(kb.get('sources', [])) + f"（数据截止 {ASOF}）")
    return L


# ---- 第三部分：短线交易策略 ----
def _part3(kb, q, meta, deep):
    L = []
    chg = q['chg_pct'] if q else None
    if chg is None:
        pos = '无法判定（实时行情未获取）'
        pos_note = '请以行情终端确认位置后再套用下方情景。'
    elif chg >= 6:
        pos = '强势启动 / 接近高位加速'
        pos_note = '远离 5 日线且放量，追高赔率变差，重点是次日承接。'
    elif chg >= 2:
        pos = '偏强启动（趋势中继或右侧确认）'
        pos_note = '需确认放量突破与板块资金同步净流入。'
    elif chg > -2:
        pos = '震荡整固 / 方向未明'
        pos_note = '正常换手，不宜无信号加仓。'
    else:
        pos = '走弱 / 下跌反抽待验证'
        pos_note = '5 日线下方无量的反弹通常是反抽而非反转。'

    L.append(f"【当前位置】{pos}。{pos_note}")
    L.append(f"【策略基调】{kb['strategy']}")
    L.append(f"【估值约束】PE {meta['pe'] if meta['pe'] is not None else '—'}（{meta['pe_level']}）、"
             f"总市值 {fmt_yi(meta['total_mv'])}（{meta['mv_class']}）、行业 {meta['industry']}。")

    hi = f"{q['high']:.2f}" if q else '今日高点'
    lo = f"{q['low']:.2f}" if q else '今日低点'
    L.append(f"【强势延续】放量站稳 {hi} 上方且板块资金续净流入 → 持仓续持，空仓只用 10-20% 试错仓参与，"
             f"止损放 {lo} 或 5 日线；换手 >15% 且放量滞涨先减一半。")
    L.append(f"【震荡整固】缩量横盘、不破 {lo} → 维持底仓，以 5/10 日线为生命线；"
             f"连续 3-5 日不涨（时间止损）则降仓换主线。")
    L.append(f"【走弱破位】放量跌破 {lo}，或催化证伪 / 板块转弱 / 锚定龙头负反馈 → "
             f"短线离场，等回踩 MA20/MA60 再评估；不补仓摊薄。")

    L.append("【分仓】试错 10-20% → 确认 +20-30% → 加仓 +20-30%；重仓 >70% 仅「极强势 + 大盘支持」同时成立才考虑。")
    L.append("【失效】" + "".join(f"（{i+1}）{r}；" for i, r in enumerate(kb.get('risk', [])[:3])) +
             "或板块资金持续净流出、锚定龙头负反馈。任一触发按走弱破位处理。")
    L.append(DISCLAIMER)
    return L
