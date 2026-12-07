# -*- coding: utf-8 -*-
"""把 stock_kb.py / f10_dynamic.py 的知识库导出为 Flutter 可加载的 JSON 资产。"""
import json, os, shutil

from stock_kb import STOCK_KB, SECTOR_KB, NAME_MAP, MARKET_CONTEXT, ASOF
from f10_dynamic import LEADER_MAP

# SECTOR_KB 的 6 元 tuple → dict
sector_kb = {}
for k, v in SECTOR_KB.items():
    pos, profit, imag, stb, rigid, feat = v
    sector_kb[k] = {
        'position': pos, 'profit': profit, 'imagination': imag,
        'stability': stb, 'rigid': rigid, 'feature': feat,
    }

# LEADER_MAP list[tuple] → list[list]
leader_map = [[k, v] for k, v in LEADER_MAP]

data = {
    'asof': ASOF,
    'stock_kb': STOCK_KB,
    'sector_kb': sector_kb,
    'name_map': NAME_MAP,
    'market_context': MARKET_CONTEXT,
    'leader_map': leader_map,
}

out_dir = r'E:\AA_Daily_A_Shares\stock_diagnose\assets'
os.makedirs(out_dir, exist_ok=True)

out_kb = os.path.join(out_dir, 'knowledge.json')
with open(out_kb, 'w', encoding='utf-8') as f:
    json.dump(data, f, ensure_ascii=False)

# 复制推荐池快照（作为 app 内置推荐数据）
src_pool = r'E:\AA_Daily_A_Shares\个股推荐诊断\推荐池.json'
if os.path.exists(src_pool):
    shutil.copy(src_pool, os.path.join(out_dir, 'recommend_pool.json'))

print('knowledge.json 字节数:', os.path.getsize(out_kb))
print('sector_kb:', len(sector_kb), '| stock_kb:', len(STOCK_KB), '| name_map:', len(NAME_MAP), '| leader_map:', len(leader_map))
print('输出目录:', out_dir)
