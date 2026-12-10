# -*- coding: utf-8 -*-
"""名称/代码解析：搜索联想候选 + 用户输入 → 代码。

A 股是 6 位数字，港股补足 5 位（700 → 00700）。港股名称为精确/模糊命中
本地 HK_NAME_MAP，行情的代码可直接查腾讯 hk 接口。
"""
import re

from core.codes import cn_only, is_stock_code, valid_code
from core import indices
from core.pinyin_index import PY_INDEX
from data.tencent import hk_code
from data.eastmoney import em_suggest_multi
from stock_kb import HK_NAME_MAP, NAME_MAP


def suggest_candidates(text, limit=10):
    """模糊搜索：返回候选列表 [{name,code,market,src,exact}]。

    本地 A 股名称库优先，东方财富在线联想兜底；精确匹配排最前。
    供搜索框下拉/候选列表使用，用户可从中点选。
    """
    t = (text or '').strip()
    if not t:
        return []
    key = re.sub(r'[\s\*（(].*$', '', t).strip()
    key_cn = cn_only(key)
    out = []
    seen = set()

    def add(name, code, market, src, exact):
        k = (market, code)
        if k in seen:
            return
        seen.add(k)
        out.append({'name': name, 'code': code, 'market': market,
                    'src': src, 'exact': bool(exact)})

    # 本地精确
    if t in NAME_MAP and is_stock_code(NAME_MAP[t]):
        add(t, NAME_MAP[t], 'a', '本地名称库', True)
    # 本地模糊（查询 ⊆ 名称，避免「比亚迪股份」误配 A 股「比亚迪」）
    if key_cn:
        for n, c in NAME_MAP.items():
            if not is_stock_code(c):
                continue
            n_cn = cn_only(n)
            if n_cn and (n_cn == key_cn or (len(key_cn) >= 2 and key_cn in n_cn)):
                add(n, c, 'a', '本地名称库', n == t)
    # 港股名称库（精确 + 模糊）
    if t in HK_NAME_MAP:
        add(t, HK_NAME_MAP[t], 'hk', '港股名称库', True)
    if key_cn:
        for n, c in HK_NAME_MAP.items():
            n_cn = cn_only(n)
            if n_cn and (n_cn == key_cn or (len(key_cn) >= 2 and key_cn in n_cn)):
                add(n, c, 'hk', '港股名称库', n == t)
    # 港股代码直输（1-5 位数字，可带 hk 前缀）
    if re.fullmatch(r'(?i)(?:hk[.\s]*)?\d{1,5}', t):
        add(t, hk_code(re.sub(r'(?i)^hk[.\s]*', '', t)), 'hk', '港股代码', True)
    # 指数（名称/别名/sh000001 这类带前缀符号）。排在个股之后，
    # 这样 000001 这类歧义输入仍然先给平安银行，指数作为并列候选。
    for it in indices.suggest(t):
        add(it['name'], it['symbol'], 'idx', '指数表', it['name'] == t)
    # 拼音：全拼与首字母。东财上游只认首字母（maotai 返回 0 条），
    # 全拼这条路只能本地补，所以放在在线联想之前吃本地覆盖。
    key = t.lower()
    if key.isascii() and key.isalpha() and len(key) >= 2:
        py_hits = []
        for market, code, name, full_py, ini in PY_INDEX:
            if key == ini or key == full_py:
                py_hits.append((0, market, code, name))
            elif full_py.startswith(key) or ini.startswith(key):
                py_hits.append((1, market, code, name))
            elif len(key) >= 4 and full_py.endswith(key):
                # 「maotai」是「guizhoumaotai」的后缀：用户常省略地名前缀
                py_hits.append((2, market, code, name))
            elif len(key) >= 4 and key in full_py:
                py_hits.append((3, market, code, name))
        # 精确匹配 > 前缀 > 后缀 > 包含；同档内名字短的优先
        py_hits.sort(key=lambda x: (x[0], len(x[3])))
        for _, market, code, name in py_hits[:8]:
            add(name, code, market, '拼音索引', True)
    # 在线联想
    for it in em_suggest_multi(t):
        add(it['name'], it['code'], it['market'], '东方财富在线联想', False)
    # 精确优先
    out.sort(key=lambda x: 0 if x['exact'] else 1)
    return out[:limit]


def resolve_code(text):
    """返回 (code, matched_name, source, market)；market 为 'a' / 'hk' / 'idx'；无法解析返回 None

    指数优先用带前缀的符号（sh000001 / sz399001 / HSI），避免和个股 6 位代码混淆。
    """
    t = (text or '').strip()
    if not t:
        return None
    # 指数：带前缀的符号、港股指数字母代码、或明确在指数名称表里的写法
    idx = indices.resolve_index(t)
    if idx and (t.upper() in indices.HK_INDEX or re.match(r'(?i)^(sh|sz|bj)\d{6}$', t)):
        symbol, name = idx
        return (symbol, name, '指数', 'idx')
    # 港股代码直输：1-5 位数字，可带 hk 前缀（700 / 00700 / hk700）
    m_hk = re.fullmatch(r'(?i)(?:hk[.\s]*)?(\d{1,5})', t)
    if m_hk:
        return (hk_code(m_hk.group(1)), '', '港股代码直输', 'hk')
    # 纯数字但不是 6 位（如 00700 / 700 这类港股写法）→ 直接判为无法识别，
    # 否则会落到东财联想里被误配成 100700 之类的基金代码。
    if re.fullmatch(r'\d+', t) and len(t) != 6:
        return None
    # A股 6 位个股代码（1/2/5 开头是基金/债券/ETF，不支持）
    if valid_code(t):
        return (t, '', '代码直输', 'a') if is_stock_code(t) else None
    # 文本中带 6 位代码
    m = re.search(r'(?<!\d)(\d{6})(?!\d)', t)
    if m:
        return (m.group(1), t, '文本内代码解析', 'a')
    # 本地 A 股名称库（精确 + 汉字模糊：查询 ⊆ 名称）
    key = re.sub(r'[\s\*（(].*$', '', t).strip()
    if t in NAME_MAP and is_stock_code(NAME_MAP[t]):
        return (NAME_MAP[t], t, '本地名称库', 'a')
    # 港股**精确**命中要排在 A 股**模糊**之前：「京东」是「京东方A」的子串，
    # 若先跑 A 股子串匹配，港股「京东」(09618) 会被 000725 抢走。
    if t in HK_NAME_MAP:
        return (HK_NAME_MAP[t], t, '港股名称库', 'hk')
    key_cn = cn_only(key)
    if key_cn and len(key_cn) >= 2:
        for n, c in NAME_MAP.items():
            if not is_stock_code(c):
                continue
            n_cn = cn_only(n)
            if n_cn and key_cn in n_cn:
                return (c, n, '本地名称库（汉字模糊）', 'a')
    if key_cn and len(key_cn) >= 2:
        for n, c in HK_NAME_MAP.items():
            n_cn = cn_only(n)
            if n_cn and key_cn in n_cn:
                return (c, n, '港股名称库（汉字模糊）', 'hk')
    # 指数名称兜底：上面只处理了带前缀符号和字母代码，「深证成指」「恒生科技」这类
    # 纯名称要在这里接。放在个股之后，保证个股优先。
    if idx:
        symbol, name = idx
        return (symbol, name, '指数名称', 'idx')
    # 拼音直输：maotai / guizhoumaotai / gzmt 都能落到具体标的。
    # 只认全拼或首字母「完全相等」，不做前缀，避免半截拼音命中一堆票。
    key = t.lower()
    if key.isascii() and key.isalpha() and len(key) >= 2:
        exact_py = [(m, c, n) for m, c, n, full_py, ini in PY_INDEX if key == full_py or key == ini]
        if not exact_py and len(key) >= 4:
            # 允许省略地名前缀（maotai -> guizhoumaotai）或只打公司名前半（wanhua -> wanhuahuaxue）。
            # 两种都只在唯一命中时才认，避免半截拼音乱指。
            exact_py = [(m, c, n) for m, c, n, full_py, _ini in PY_INDEX
                        if full_py.endswith(key) or full_py.startswith(key)]
        if len(exact_py) == 1:
            market, code, name = exact_py[0]
            return (code, name, '拼音', market)
    # 东方财富在线检索（A 股兜底）
    t_cn = cn_only(t)
    cands = em_suggest_multi(t)
    for it in cands:
        if t_cn and it['name'] and cn_only(it['name']) == t_cn:
            return (it['code'], it['name'], '东方财富在线检索', it['market'])
    for it in cands:
        if it['market'] == 'a':
            return (it['code'], it['name'], '东方财富在线检索', 'a')
    return None
