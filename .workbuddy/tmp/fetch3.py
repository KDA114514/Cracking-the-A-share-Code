# -*- coding: utf-8 -*-
import urllib.request, json, time, os

UA={'User-Agent':'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36','Referer':'https://quote.eastmoney.com/'}
boards=json.load(open('industry_boards.json',encoding='utf-8'))
OUT='sector_flow_128.json'

def get(url,tries=3):
    last=None
    for i in range(tries):
        try:
            req=urllib.request.Request(url,headers=UA)
            with urllib.request.urlopen(req,timeout=25) as r:
                return json.load(r)
        except Exception as e:
            last=e; time.sleep(2+i*3)
    raise last

res=[]; asof=None
for code,name in boards:
    url=f"http://push2his.eastmoney.com/api/qt/stock/fflow/daykline/get?lmt=65&klt=101&secid=90.{code}&fields1=f1,f2,f3,f7&fields2=f51,f52,f53,f54,f55,f56"
    try:
        d=get(url); rows=[l.split(',') for l in d['data']['klines']]
        if not rows: continue
        asof = rows[-1][0]
        def cum(n):
            seg=rows[-n:] if len(rows)>=n else rows
            sup=sum(float(r[5]) for r in seg)   # 超大单≈机构
            big=sum(float(r[4]) for r in seg)   # 大单≈游资
            return sup,big
        s5,b5=cum(5); s20,b20=cum(20); s60,b60=cum(60)
        res.append(dict(code=code,name=name,days=len(rows),
            n5_super=s5,n5_big=b5,n20_super=s20,n20_big=b20,n60_super=s60,n60_big=b60))
    except Exception as e:
        print('FAIL',code,name,repr(e)[:50])
    time.sleep(0.4)

json.dump(dict(asof=asof,count=len(res),data=res), open(OUT,'w',encoding='utf-8'), ensure_ascii=False)
print(f'OK {len(res)}/{len(boards)} asof={asof}')
