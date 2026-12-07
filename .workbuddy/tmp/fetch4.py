# -*- coding: utf-8 -*-
import urllib.request, json, time, os, sys

UA={'User-Agent':'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36','Referer':'https://quote.eastmoney.com/'}
BASE='E:/AA_Daily_A_Shares/.workbuddy/tmp/'
boards=json.load(open(BASE+'industry_boards.json',encoding='utf-8'))
OUT=BASE+'flow128.jsonl'
LOG=BASE+'fetch4.log'

def log(msg):
    with open(LOG,'a',encoding='utf-8') as f: f.write(f"{time.strftime('%H:%M:%S')} {msg}\n")

def one(code, lmt=65, tries=1):
    url=f"http://push2his.eastmoney.com/api/qt/stock/fflow/daykline/get?lmt={lmt}&klt=101&secid=90.{code}&fields1=f1,f2,f3,f7&fields2=f51,f52,f53,f54,f55,f56"
    for i in range(tries):
        try:
            req=urllib.request.Request(url,headers=UA)
            with urllib.request.urlopen(req,timeout=15) as r:
                return json.load(r)
        except Exception:
            if i<tries-1: time.sleep(3)
    return None

# 阶段1：等待接口恢复（探测 BK0546）
log('等待接口恢复...')
ready=False
for k in range(120):   # 最多约 40 分钟
    d=one('BK0546', lmt=5, tries=1)
    if d and d.get('data') and d['data'].get('klines'):
        log(f'接口恢复 (探测第{k+1}次)')
        ready=True
        break
    time.sleep(45)
if not ready:
    log('放弃：接口长时间不可用'); sys.exit(2)

# 阶段2：断点续传抓取
done=set()
if os.path.exists(OUT):
    for line in open(OUT,encoding='utf-8'):
        try: done.add(json.loads(line)['code'])
        except: pass
log(f'续跑，已完成 {len(done)}')

f=open(OUT,'a',encoding='utf-8')
ok=0; fail=0; consec=0
for code,name in boards:
    if code in done: continue
    d=one(code, 65, tries=2) if consec<5 else None
    if d is None and consec>=5:
        time.sleep(60); consec=0
        d=one(code, 65, tries=2)
    try:
        rows=[l.split(',') for l in d['data']['klines']]
        if not rows: raise ValueError('empty')
        def cum(n):
            seg=rows[-n:] if len(rows)>=n else rows
            return sum(float(r[5]) for r in seg), sum(float(r[4]) for r in seg)
        s5,b5=cum(5); s20,b20=cum(20); s60,b60=cum(60)
        def seg_start(n):
            seg = rows[-n:] if len(rows)>=n else rows
            return seg[0][0]
        rec=dict(code=code,name=name,days=len(rows),asof=rows[-1][0],
                 d5=seg_start(5),d20=seg_start(20),d60=seg_start(60),
                 n5_super=s5,n5_big=b5,n20_super=s20,n20_big=b20,n60_super=s60,n60_big=b60)
        f.write(json.dumps(rec,ensure_ascii=False)+'\n'); f.flush()
        ok+=1; consec=0
        if ok%10==0: log(f'进度 ok={ok} fail={fail}')
    except Exception as e:
        fail+=1; consec+=1
    time.sleep(2.0)
f.close()
log(f'完成 ok={ok} fail={fail} 总={len(done)+ok}')
