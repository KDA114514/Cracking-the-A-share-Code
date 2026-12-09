# -*- coding: utf-8 -*-
"""通达信本地数据桥（Go 服务，默认 127.0.0.1:9010）。

桥只负责行情：价/量/额/五档/K线。桥不可用时返回 None，由调用方回退公网接口。
"""
import tdx_bridge


def bridge_indices():
    """通达信桥指数行情 → 与 sina_indices 相同结构（dict: 名称 → 行情）。

    桥不可用时返回 None，由调用方回退新浪。
    """
    try:
        rows = tdx_bridge.indices('000001,399001,399006,000905,000852,000300')
    except Exception:
        return None
    if not rows:
        return None
    out = {}
    for r in rows:
        nm = (r or {}).get('name') or ''
        if not nm:
            continue
        # 桥给了开/高/低/昨收/量，这里全部搬上去：区间位置和振幅都靠它们算。
        out[nm] = {'name': nm, 'code': r.get('code') or '',
                   'price': r.get('price'), 'prev_close': r.get('prev_close'),
                   'open': r.get('open'), 'high': r.get('high'), 'low': r.get('low'),
                   'volume': r.get('volume'),
                   'chg': r.get('chg'), 'chg_pct': r.get('chg_pct') or 0.0,
                   'amount': r.get('amount'), 'date': r.get('date') or '',
                   'time': r.get('time') or ''}
    return out or None
