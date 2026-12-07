# -*- coding: utf-8 -*-
import urllib.request, json, time, sys, os

UA = {'User-Agent':'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36',
      'Referer':'https://quote.eastmoney.com/'}

def get(url, tries=4):
    for i in range(tries):
        try:
            req = urllib.request.Request(url, headers=UA)
            with urllib.request.urlopen(req, timeout=30) as r:
                return json.load(r)
        except Exception as e:
            if i == tries-1:
                raise
            time.sleep(3 + i*2)

# 1. 获取全部行业板块列表（含代码、名称、当日资金流）
all_boards = []
for pn in range(1, 6):  # 496 个，每页100，共5页
    url = f"http://push2.eastmoney.com/api/qt/clist/get?pn={pn}&pz=100&po=1&np=1&fltt=2&invt=2&fid=f62&fs=m:90+t:2&fields=f12,f14"
    d = get(url)
    diff = d['data']['diff']
    if not diff:
        break
    all_boards.extend([(x['f12'], x['f14']) for x in diff])
    if len(all_boards) >= d['data']['total']:
        break
    time.sleep(1)

print(f"板块总数: {len(all_boards)}", file=sys.stderr)

# 2. 逐个拉历史资金流K线，计算近5/20/60日超大单(机构)/大单(游资)累计
results = []
for idx, (code, name) in enumerate(all_boards):
    secid = f"90.{code}"
    url = f"http://push2his.eastmoney.com/api/qt/stock/fflow/kline/get?lmt=65&klt=101&secid={secid}&fields1=f1,f2,f3,f7&fields2=f51,f52,f53,f54,f55,f56"
    try:
        d = get(url)
        klines = d['data']['klines']
        # 每行: 日期,主力,小单,中单,大单,超大单
        rows = [line.split(',') for line in klines]
        # 取最近N个交易日
        def cum(n):
            seg = rows[-n:] if len(rows) >= n else rows
            super_big = sum(float(r[5]) for r in seg)  # 超大单=机构
            big = sum(float(r[4]) for r in seg)        # 大单=游资
            return super_big, big
        s5, b5 = cum(5)
        s20, b20 = cum(20)
        s60, b60 = cum(60)
        results.append({
            'code': code, 'name': name,
            'n5_super': s5, 'n5_big': b5,
            'n20_super': s20, 'n20_big': b20,
            'n60_super': s60, 'n60_big': b60,
        })
    except Exception as e:
        print(f"FAIL {code} {name}: {repr(e)[:80]}", file=sys.stderr)
    # 限速
    time.sleep(0.35)

out = "E:/AA_Daily_A_Shares/.workbuddy/tmp/sector_flow_accum.json"
with open(out, 'w', encoding='utf-8') as f:
    json.dump({'asof': '2026-11-19', 'count': len(results), 'data': results}, f, ensure_ascii=False, indent=1)
print(f"DONE, saved {len(results)} to {out}", file=sys.stderr)
