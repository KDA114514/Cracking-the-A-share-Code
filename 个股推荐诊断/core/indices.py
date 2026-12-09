# -*- coding: utf-8 -*-
"""指数识别表与符号规则。

指数是个股之外的第二类标的：没有 PE/PB/行业/十大股东，取数走 sh/sz 前缀的
指数接口，而不是 0./1. 开头的个股 secid。这里集中放「代码 <-> 名称 <-> 市场」
的映射和符号拼接，别处不要再各写一份前缀表。

代码歧义：000001 既是上证指数（sh）也是平安银行（sz:000001）。表里上证指数
记在 sh000001 这个完整符号上，不带前缀的纯 6 位数字仍然按个股解析，两者分开。
"""

# 沪市指数：纯 6 位代码 -> 名称
SH_INDEX = {
    '000001': '上证指数',
    '000016': '上证50',
    '000300': '沪深300',
    '000680': '科创综指',
    '000688': '科创50',
    '000852': '中证1000',
    '000905': '中证500',
}

# 深市指数
SZ_INDEX = {
    '399001': '深证成指',
    '399006': '创业板指',
    '399005': '中小100',
    '399300': '沪深300',
}

# 北证指数（新浪与通达信桥都取不到，显式说明无数据源）
BJ_INDEX = {
    '899050': '北证50',
}

# 港股指数：字母代码，走 sina 的 rt_hkXXX 与腾讯的 hkXXX
HK_INDEX = {
    'HSI': '恒生指数',
    'HSTECH': '恒生科技指数',
    'HSCEI': '恒生国企指数',
    'HSEHP': '恒生红利指数',
}

# 名称 -> 符号（给用户按名字搜时用）。同名指数（沪深300）取沪市那份。
NAME_TO_SYMBOL = {}
for _code, _name in SH_INDEX.items():
    NAME_TO_SYMBOL.setdefault(_name, 'sh' + _code)
for _code, _name in SZ_INDEX.items():
    NAME_TO_SYMBOL.setdefault(_name, 'sz' + _code)
for _code, _name in BJ_INDEX.items():
    NAME_TO_SYMBOL.setdefault(_name, 'bj' + _code)
for _code, _name in HK_INDEX.items():
    NAME_TO_SYMBOL.setdefault(_name, _code)

# 别名：用户常写的简称
ALIASES = {
    '上证': 'sh000001',
    '大盘': 'sh000001',
    '沪指': 'sh000001',
    '深成指': 'sz399001',
    '创业板': 'sz399006',
    '创指': 'sz399006',
    '北证': 'bj899050',
    '恒指': 'HSI',
    '恒科': 'HSTECH',
    '国企指数': 'HSCEI',
}

SYMBOL_TO_NAME = {}
for _sym, _name in NAME_TO_SYMBOL.items():
    SYMBOL_TO_NAME[_sym] = _name


def symbol_of(code):
    """指数代码 -> 完整符号（sh000001 / sz399001 / bj899050 / HSI）。

    不构成的返回 None。注意纯 6 位 000001 会命中上证指数，调用方若在解析
    个股上下文里，应先试个股再试指数。
    """
    c = (code or '').strip()
    if not c:
        return None
    up = c.upper()
    if up in HK_INDEX:
        return up
    low = c.lower()
    if low[:2] in ('sh', 'sz', 'bj') and low[2:] in (
            SH_INDEX if low[:2] == 'sh' else SZ_INDEX if low[:2] == 'sz' else BJ_INDEX):
        return low
    if c in SH_INDEX:
        return 'sh' + c
    if c in SZ_INDEX:
        return 'sz' + c
    if c in BJ_INDEX:
        return 'bj' + c
    return None


def name_of_symbol(symbol):
    """符号 -> 名称。"""
    s = (symbol or '').strip()
    up = s.upper()
    if up in HK_INDEX:
        return HK_INDEX[up]
    if len(s) > 2:
        prefix, code = s[:2].lower(), s[2:]
        table = {'sh': SH_INDEX, 'sz': SZ_INDEX, 'bj': BJ_INDEX}.get(prefix)
        if table and code in table:
            return table[code]
    return ''


def resolve_index(text):
    """名称/别名/符号 -> (symbol, name)；无法识别返回 None。

    只认指数，不碰个股 —— 个股解析仍在 services/suggest.py 里。
    """
    t = (text or '').strip()
    if not t:
        return None
    if t in NAME_TO_SYMBOL:
        return NAME_TO_SYMBOL[t], t
    if t in ALIASES:
        sym = ALIASES[t]
        return sym, name_of_symbol(sym)
    sym = symbol_of(t)
    if sym:
        return sym, name_of_symbol(sym) or t
    # 汉字模糊：查询是名称的子串（至少 2 字，避免「指」这种噪声）
    if len(t) >= 2:
        for name, sym2 in NAME_TO_SYMBOL.items():
            if t in name:
                return sym2, name
    return None


def suggest(text, limit=6):
    """按名称模糊列出指数候选 [{name, code, market, symbol}]。"""
    t = (text or '').strip()
    if not t:
        return []
    hits = []
    seen = set()
    # 精确优先
    exact = resolve_index(t)
    if exact:
        sym, name = exact
        hits.append((name, sym))
        seen.add(sym)
    for name, sym in NAME_TO_SYMBOL.items():
        if sym in seen:
            continue
        if t in name or (len(t) >= 2 and name.startswith(t)):
            hits.append((name, sym))
            seen.add(sym)
    out = []
    for name, sym in hits[:limit]:
        code = sym[2:] if sym[:2].lower() in ('sh', 'sz', 'bj') else sym
        out.append({'name': name, 'code': code, 'market': 'idx', 'symbol': sym})
    return out
