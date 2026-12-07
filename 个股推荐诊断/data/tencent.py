# -*- coding: utf-8 -*-
"""腾讯行情数据源：只用于补充 PE/PB/市值/换手/振幅（东财失败时兜底）。"""
import re

from core.codes import market_of
from core.net import http_get


def tencent_stock(code):
    try:
        txt = http_get(f"http://qt.gtimg.cn/q={market_of(code)}{code}",
                       {'Referer': 'https://gu.qq.com/'}, 'gbk')
        m = re.search(r'="([^"]*)"', txt)
        if not m:
            return {}
        f = m.group(1).split('~')
        if len(f) < 50:
            return {}

        def fnum(i):
            try:
                return float(f[i])
            except Exception:
                return None
        return {'pe': fnum(39), 'pb': fnum(46),
                'float_mv': (fnum(44) * 1e8) if fnum(44) is not None else None,
                'total_mv': (fnum(45) * 1e8) if fnum(45) is not None else None,
                'turnover': fnum(38), 'amp': fnum(43), 'vol_ratio': fnum(49)}
    except Exception:
        return {}
