# -*- coding: utf-8 -*-
import urllib.request, json, time, sys, os

UA = {'User-Agent':'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36',
      'Referer':'https://quote.eastmoney.com/'}
OUT = "E:/AA_Daily_A_Shares/.workbuddy/tmp/sector_flow_accum.jsonl"
DONE_FILE = "E:/AA_Daily_A_Shares/.workbuddy/tmp/done_codes.txt"

def get(url, tries=3):
    last = None
    for i in range(tries):
        try:
            req = urllib.request.Request(url, headers=UA)
            with urllib.request.urlopen(req, timeout=25) as r:
                return json.load(r)
        except Exception as e:
            last = e
            time.sleep(4 + i*4)
    raise last

done = set()
if os.path.exists(DONE_FILE):
    done = set(open(DONE_FILE, encoding='utf-8').read().split())

# 获取全部行业板块列表（用 clist，若失败则重试）
all_boards = []
for pn in range(1, 6):
    url = f"http://push2.eastmoney.com/api/qt/clist/get?pn={pn}&pz=100&po=1&np=1&fltt=2&invt=2&fid=f62&fs=m:90+t:2&fields=f12,f14"
    d = get(url)
    diff = d['data']['diff']
    if not diff: break
    all_boards.extend([(x['f12'], x['f14']) for x in diff])
    if len(all_boards) >= d['data']['total']: break
    time.sleep(1.2)

print(f"总板块 {len(all_boards)}，已完成 {len(done)}", file=sys.stderr)

fout = open(OUT, 'a', encoding='utf-8')
fdone = open(DONE_FILE, 'a', encoding='utf-8')
ok_cnt = 0; fail_cnt = 0
for code, name in all_boards:
    if code in done:
        continue
    secid = f"90.{code}"
    url = f"http://push2his.eastmoney.com/api/qt/stock/fflow/daykline/get?lmt=65&klt=101&secid={secid}&fields1=f1,f2,f3,f7&fields2=f51,f52,f53,f54,f55,f56"
    try:
        d = get(url)
        rows = [line.split(',') for line in d['data']['klines']]
        def cum(n):
            seg = rows[-n:] if len(rows) >= n else rows
            return sum(float(r[5]) for r in seg), sum(float(r[4]) for r in seg)
        s5,b5 = cum(5); s20,b20 = cum(20); s60,b60 = cum(60)
        rec = {'code':code,'name':name,'n5_super':s5,'n5_big':b5,'n20_super':s20,'n20_big':b20,'n60_super':s60,'n60_big':b60}
        fout.write(json.dumps(rec, ensure_ascii=False)+'\n'); fout.flush()
        fdone.write(code+'\n'); fdone.flush()
        ok_cnt += 1
    except Exception as e:
        fail_cnt += 1
        print(f"FAIL {code} {name}: {repr(e)[:60]}", file=sys.stderr)
    time.sleep(0.5)
    if ok_cnt % 25 == 0:
        print(f"进度: 成功{ok_cnt} 失败{fail_cnt}", file=sys.stderr)

fout.close(); fdone.close()
print(f"DONE 成功{ok_cnt} 失败{fail_cnt}", file=sys.stderr)
