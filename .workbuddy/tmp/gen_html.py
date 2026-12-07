# -*- coding: utf-8 -*-
import json, os, statistics

BASE='E:/AA_Daily_A_Shares/.workbuddy/tmp/'
recs=[json.loads(l) for l in open(BASE+'flow128.jsonl',encoding='utf-8') if l.strip()]
if not recs: raise SystemExit('无数据')
asof=max(r['asof'] for r in recs)
def mode_date(k):
    vals=[r[k] for r in recs if r.get(k)]
    return statistics.mode(vals) if vals else ''
d5,d20,d60 = mode_date('d5'), mode_date('d20'), mode_date('d60')

def yi(v): 
    return f"{v/1e8:+.2f}亿"

def top(field, n=5, desc=True):
    s=sorted(recs, key=lambda r: r[field], reverse=desc)[:n]
    return s

def row(i, a, b, c, d):
    def cell(x, positive):
        cls = 'up' if positive else 'down'
        return f'<td class="{cls}">{x["name"]} {yi(x[field_name(x)])}</td>'
    return None

def matrix(window_super, window_big, label, rng, n=5):
    ins = top(window_super, n, True);  outs = top(window_super, n, False)
    insB= top(window_big, n, True);    outsB= top(window_big, n, False)
    rows=[]
    for i in range(n):
        rows.append(
            f'<tr><td class="rk">{i+1}</td>'
            f'<td class="up">{ins[i]["name"]} {yi(ins[i][window_super])}</td>'
            f'<td class="down">{outs[i]["name"]} {yi(outs[i][window_super])}</td>'
            f'<td class="up">{insB[i]["name"]} {yi(insB[i][window_big])}</td>'
            f'<td class="down">{outsB[i]["name"]} {yi(outsB[i][window_big])}</td></tr>')
    return f'''<h4>{label}（{rng}）</h4>
      <table class="flowmx">
        <tr><th>#</th><th>机构净流入</th><th>机构净流出</th><th>游资净流入</th><th>游资净流出</th></tr>
        {''.join(rows)}
      </table>'''

sec3 = f'''<div class="divider"></div>
      <h3>趋势性资金累计 TOP5（口径：东财行业板块·128 个申万二级行业；单位：亿元）</h3>
      <div class="note" style="margin-bottom:8px">数据截止 <b>{asof}</b> 收盘。更新频率：近5日每交易日更新；近20日每周四晚更新一次；近60日每月19日晚更新一次。</div>
      {matrix("n5_super","n5_big","近 5 个交易日累计", f"{d5} ~ {asof}")}
      {matrix("n20_super","n20_big","近 20 个交易日累计", f"{d20} ~ {asof}")}
      {matrix("n60_super","n60_big","近 60 个交易日累计", f"{d60} ~ {asof}")}'''

# 简报：近5日 TOP3（机构/游资 流入·流出）
def brief_block():
    def line(field, desc, cls):
        s=top(field,3,desc)
        return '、'.join(f'{r["name"]} {yi(r[field])}' for r in s)
    return (f'<div class="note">近5个交易日累计（{d5} ~ {asof}，东财行业板块 128 个申万二级口径）：'
            f'机构净流入 TOP3——{line("n5_super",True,"up")}；机构净流出 TOP3——{line("n5_super",False,"down")}；'
            f'游资净流入 TOP3——{line("n5_big",True,"up")}；游资净流出 TOP3——{line("n5_big",False,"down")}。</div>')

open(BASE+'block_sec3.html','w',encoding='utf-8').write(sec3)
open(BASE+'block_brief.html','w',encoding='utf-8').write(brief_block())
print(f'asof={asof} d5={d5} d20={d20} d60={d60} 板块数={len(recs)}')
