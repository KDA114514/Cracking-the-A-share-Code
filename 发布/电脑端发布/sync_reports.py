# -*- coding: utf-8 -*-
"""玩转A股 · 电脑端「每日报告同步」脚本（零第三方依赖，标准库 urllib）。

从腾讯云 COS 公网地址拉取最新报告 + 推荐池，存到本目录下的
收盘报告/ 政策舆情报告/ 个股推荐/ 周度策略/ 个股推荐诊断/ 推荐池.json。
双击「更新报告.bat」即可运行；报告文件按 HTML 内日期自动命名，
app.py 的 /report/* 会始终展示最新一份。

2026-12-06 起：额外拉取 reports_index.json，并按索引把「可回看」的
历史报告（收盘=上周五~本周、雷达=近5次）一并下载，本地也能翻历史。
"""
import os
import re
import json
import datetime
import urllib.request

BASE = os.path.dirname(os.path.abspath(__file__))
CLOUD = 'https://stockdiagnose-1343929157.cos.ap-guangzhou.myqcloud.com'

REPORTS = [
    ('close.html',     '收盘报告',   '收盘简报'),
    ('policy.html',    '政策舆情报告', '政策舆情雷达'),
    ('recommend.html', '个股推荐',   '推荐池'),
    ('weekly.html',    '周度策略',   '周度策略'),
]

# 索引里需要按日期补下的类型
DATED = {'close': ('收盘报告', '收盘简报'),
         'policy': ('政策舆情报告', '政策舆情雷达')}


def fetch(url):
    req = urllib.request.Request(url, headers={'User-Agent': 'Mozilla/5.0'})
    with urllib.request.urlopen(req, timeout=30) as r:
        return r.read()


def date_of(html_text):
    m = re.search(r'20\d{2}-\d{2}-\d{2}', html_text)
    if m:
        return m.group(0).replace('-', '')
    return datetime.date.today().strftime('%Y%m%d')


def main():
    ok = True

    # ---------- 1) 最新一份 ----------
    for name, subdir, prefix in REPORTS:
        try:
            body = fetch(f'{CLOUD}/{name}')
            text = body.decode('utf-8', 'ignore')
            d = date_of(text)
            outdir = os.path.join(BASE, subdir)
            os.makedirs(outdir, exist_ok=True)
            fp = os.path.join(outdir, f'{prefix}-{d}.html')
            with open(fp, 'wb') as f:
                f.write(body)
            print(f'[ok] {prefix}-{d}.html <- {name}')
        except Exception as e:
            # 周度策略在首个周日之前不存在，跳过不算失败
            if name == 'weekly.html':
                print(f'[skip] {name}: 尚未生成')
            else:
                ok = False
                print(f'[fail] {name}: {e}')

    # ---------- 2) 按索引补历史 ----------
    try:
        idx = json.loads(fetch(f'{CLOUD}/reports_index.json').decode('utf-8'))
        reports = idx.get('reports') or {}
        for kind, (subdir, prefix) in DATED.items():
            for it in reports.get(kind, []):
                d = it.get('date')
                if not d:
                    continue
                outdir = os.path.join(BASE, subdir)
                os.makedirs(outdir, exist_ok=True)
                fp = os.path.join(outdir, f'{prefix}-{d}.html')
                if os.path.exists(fp):
                    continue
                try:
                    body = fetch(f'{CLOUD}/{kind}-{d}.html')
                    with open(fp, 'wb') as f:
                        f.write(body)
                    print(f'[ok] {prefix}-{d}.html (历史)')
                except Exception as e:
                    print(f'[warn] {prefix}-{d}.html: {e}')
    except Exception as e:
        ok = False
        print(f'[fail] reports_index.json: {e}')

    # ---------- 3) 推荐池 ----------
    try:
        body = fetch(f'{CLOUD}/recommend_pool.json')
        out = os.path.join(BASE, '个股推荐诊断', '推荐池.json')
        os.makedirs(os.path.dirname(out), exist_ok=True)
        with open(out, 'wb') as f:
            f.write(body)
        print('[ok] 推荐池.json <- recommend_pool.json')
    except Exception as e:
        ok = False
        print(f'[fail] recommend_pool.json: {e}')

    print('ALL_OK' if ok else 'SOME_FAILED')


if __name__ == '__main__':
    main()
