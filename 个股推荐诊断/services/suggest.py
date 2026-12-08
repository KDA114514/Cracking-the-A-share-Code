# -*- coding: utf-8 -*-
"""名称/代码解析：搜索联想候选 + 用户输入 → 代码。

A 股是 6 位数字，港股补足 5 位（700 → 00700）。港股名称为精确/模糊命中
本地 HK_NAME_MAP，行情的代码可直接查腾讯 hk 接口。
"""
import re

from core.codes import cn_only, is_stock_code, valid_code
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
    # 在线联想
    for it in em_suggest_multi(t):
        add(it['name'], it['code'], it['market'], '东方财富在线联想', False)
    # 精确优先
    out.sort(key=lambda x: 0 if x['exact'] else 1)
    return out[:limit]


def resolve_code(text):
    """返回 (code, matched_name, source, market)；market 为 'a' 或 'hk'；无法解析返回 None"""
    t = (text or '').strip()
    if not t:
        return None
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
    key_cn = cn_only(key)
    if key_cn and len(key_cn) >= 2:
        for n, c in NAME_MAP.items():
            if not is_stock_code(c):
                continue
            n_cn = cn_only(n)
            if n_cn and key_cn in n_cn:
                return (c, n, '本地名称库（汉字模糊）', 'a')
    # 港股名称库（精确 + 汉字模糊）
    if t in HK_NAME_MAP:
        return (HK_NAME_MAP[t], t, '港股名称库', 'hk')
    if key_cn and len(key_cn) >= 2:
        for n, c in HK_NAME_MAP.items():
            n_cn = cn_only(n)
            if n_cn and key_cn in n_cn:
                return (c, n, '港股名称库（汉字模糊）', 'hk')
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
