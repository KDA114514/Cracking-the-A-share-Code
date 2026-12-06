# -*- coding: utf-8 -*-
"""报告索引：按日期列出可查看的历史报告（供电脑端网页与安卓 app 共用）。

规则（2026-12-06 起）：
  * close   收盘报告：上周五 + 本周之内（周一~今天）的全部交易日
  * policy  政策雷达：最近 5 次更新（滚动窗口）
  * recommend / weekly：只保留最新一份

文件命名沿用既有约定：`<前缀>-YYYYMMDD.html`，例如
  收盘报告/收盘简报-20261204.html
  政策舆情报告/政策舆情雷达-20261204.html
"""
import datetime
import os
import re

CN_TZ = datetime.timezone(datetime.timedelta(hours=8))

# kind -> (子目录, 文件名前缀)
REPORTS = {
    'close': ('收盘报告', '收盘简报'),
    'policy': ('政策舆情报告', '政策舆情雷达'),
    'recommend': ('个股推荐', '推荐池'),
    'weekly': ('周度策略', '周度策略'),
}

_CN = '一二三四五六日'


def _date8(fname, prefix):
    m = re.search(re.escape(prefix) + r'-(\d{8})', fname)
    if not m:
        return None
    d = m.group(1)
    try:
        datetime.datetime.strptime(d, '%Y%m%d')
    except Exception:
        return None
    return d


def dated(base, kind):
    """返回 [(date8, 绝对路径)]，按日期倒序。"""
    sub, prefix = REPORTS[kind]
    d = os.path.join(base, sub)
    if not os.path.isdir(d):
        return []
    out = []
    for f in os.listdir(d):
        if not f.lower().endswith('.html'):
            continue
        ds = _date8(f, prefix)
        if ds:
            out.append((ds, os.path.join(d, f)))
    out.sort(key=lambda x: x[0], reverse=True)
    return out


def label(date8):
    dt = datetime.datetime.strptime(date8, '%Y%m%d')
    return f'{date8[4:6]}-{date8[6:]} 周{_CN[dt.weekday()]}'


def close_window(today=None):
    """(上周五, 今天)。本周一往前推 3 天 = 上周五。"""
    today = today or datetime.datetime.now(CN_TZ).date()
    monday = today - datetime.timedelta(days=today.weekday())
    return monday - datetime.timedelta(days=3), today


def select(base, kind, today=None):
    items = dated(base, kind)
    if kind == 'close':
        lo, hi = close_window(today)
        items = [(d, p) for d, p in items
                 if lo <= datetime.datetime.strptime(d, '%Y%m%d').date() <= hi]
    elif kind == 'policy':
        items = items[:5]
    else:
        items = items[:1]
    return [{'date': d, 'label': label(d), 'file': os.path.basename(p)}
            for d, p in items]


def build(base, today=None):
    return {k: select(base, k, today) for k in REPORTS}


def resolve(base, kind, date8=None):
    """按类型+日期找到 HTML 绝对路径；不传日期取最新。找不到返回 None。"""
    items = dated(base, kind)
    if date8:
        for d, p in items:
            if d == date8:
                return p
        return None
    return items[0][1] if items else None


if __name__ == '__main__':
    import json
    root = os.path.dirname(os.path.abspath(__file__))
    print(json.dumps(build(root), ensure_ascii=False, indent=1))
