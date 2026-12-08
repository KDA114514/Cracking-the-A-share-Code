# -*- coding: utf-8 -*-
"""全局配置：路径、版本、请求头、免责声明。

所有路径都相对「个股推荐诊断」目录计算，整个文件夹搬走也能跑。
"""
import os
import sys
import time

BASE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))  # 个股推荐诊断/
STATIC = os.path.join(BASE, 'static')
POOL = os.path.join(BASE, '推荐池.json')
ROOT = os.path.dirname(BASE)  # E:\AA_Daily_A_Shares（报告输出根目录）

# 报告索引 report_index.py 在 ROOT 下，先把它加进 import 路径
if ROOT not in sys.path:
    sys.path.insert(0, ROOT)

APP_VERSION = '1.3.61'
STARTED_AT = time.time()

UA = {'User-Agent': 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36',
      'Referer': 'https://quote.eastmoney.com/'}

DISCLAIMER = ('免责声明：以上内容基于公开数据和量化分析，仅供参考，不构成投资建议。'
              '市场有风险，投资需谨慎。任何投资决策应结合个人风险承受能力、资金状况和投资目标独立判断，'
              '必要时咨询持牌专业机构。过往表现不预示未来收益。')
