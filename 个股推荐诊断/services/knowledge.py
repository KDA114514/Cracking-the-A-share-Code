# -*- coding: utf-8 -*-
"""档案装配：本地个股档案 → 联网动态画像 → 行业口径兜底。

这里是「一个股票怎么得到 kb」的唯一入口，诊断流程只调用 load_kb。
"""
import json

from f10_dynamic import LEADER_MAP, build_dynamic_kb
from stock_kb import ASOF, MARKET_CONTEXT, NAME_MAP, SECTOR_KB, STOCK_KB


def sector_profile(industry):
    if industry in SECTOR_KB:
        pos, profit, imag, stb, rigid, feat = SECTOR_KB[industry]
        return dict(position=pos, profit=profit, imagination=imag,
                    stability=stb, rigid=rigid, feature=feat)
    for k, v in SECTOR_KB.items():
        if k and (k in industry or industry in k):
            pos, profit, imag, stb, rigid, feat = v
            return dict(position=pos, profit=profit, imagination=imag,
                        stability=stb, rigid=rigid, feature=feat)
    return dict(position='（未收录，按通用口径）', profit='中', imagination='中',
                stability='中', rigid=False, feature='跟随所属板块 beta')


def fmt_yi(v):
    return '—' if v is None else f"{v/1e8:.1f}亿"


def classify_mv(mv):
    if mv is None:
        return '未知市值'
    if mv >= 1000e8:
        return '大盘股'
    if mv >= 200e8:
        return '中盘股'
    if mv >= 50e8:
        return '中小盘'
    return '小盘股'


def fallback_kb(code, name, industry, prof):
    """未收录个股：按行业口径生成结构一致的档案，明确标注为推演"""
    rigid = prof['rigid']
    tag = '稳定 / 刚需 / 逻辑相对明牌' if rigid else '弹性驱动 / 逻辑半明牌'
    return {
        'name': name or code,
        'tag': tag + '（行业口径推演，暂无个股级档案）',
        'one_liner': f"由于本地档案库尚未收录 {name or code} 的个股级资料，"
                     f"以下判断按「{industry}」的行业共性推演，"
                     f"不代入该公司的客户绑定、股东结构与订单细节；请以公司公告与研报为准。",
        'chain': f"{industry} · {prof['position']}。{prof['feature']}。",
        'profit': f"利润空间{prof['profit']}、稳定性{prof['stability']}。",
        'imagination': f"想象力{prof['imagination']}。",
        'rigid': rigid,
        'anchor': '客户集中度、大股东与锚定龙头：免费源暂不可得（已排查东财港股股东报表 '
                  'RPT_HKF10_*HOLDER* 全部返回 9501），不做推断。',
        'driver': [f"行业层面：{prof['feature']}", '个股层面：需以公司订单/公告/财报验证'],
        'bright': '无法判断（缺少个股级资料）。',
        'elasticity': f"按行业口径：{prof['feature']}。",
        'index_link': f"跟随 {industry} 所属板块 beta。",
        'capital': '资金参与方式：免费源暂不可得（已排查东财资金流接口 fflow 对港股返回 '
                   'data:null），不做推断。',
        'peer': '未获取板块内可比公司与锚定龙头，不做推断。',
        'position': '见下方实时行情快照（若未获取则以行情终端为准）。',
        'strategy': '行业口径下的通用基调：右侧信号确认前控制仓位，'
                    '逻辑明牌型宜波段低吸、题材弹性型宜严格止损，不以单日涨跌定方向。',
        'risk': ['个股级资料缺失，本诊断不含客户/股东/订单层面的风险识别',
                 '行业口径可能与该个股实际业务结构不符'],
        'sources': [f"行业产业链知识库 SECTOR_KB（口径截至 {ASOF}）",
                    '实时行情：新浪财经 / 东方财富 / 腾讯行情（见数据时点）'],
    }, False


def load_kb(code, name, industry, meta):
    """三级档案装配：本地 STOCK_KB → 联网动态画像 → 行业口径兜底。
    返回 (kb, deep, mode)，mode ∈ {local, dynamic, fallback}。"""
    if code in STOCK_KB:
        return STOCK_KB[code], True, 'local'
    dyn, ok = build_dynamic_kb(code, name, industry, meta)
    if ok:
        return dyn, True, 'dynamic'
    fb, _ = fallback_kb(code, name, industry, sector_profile(industry))
    return fb, False, 'fallback'


def knowledge_payload():
    """与 export_kb.py 同构的诊断知识库 JSON（供 app 云端拉取，每日随档案更新）。"""
    sector_kb = {}
    for k, v in SECTOR_KB.items():
        pos, profit, imag, stb, rigid, feat = v
        sector_kb[k] = {'position': pos, 'profit': profit, 'imagination': imag,
                        'stability': stb, 'rigid': rigid, 'feature': feat}
    leader_map = [[k, v] for k, v in LEADER_MAP]
    return json.dumps({
        'asof': ASOF,
        'stock_kb': STOCK_KB,
        'sector_kb': sector_kb,
        'name_map': NAME_MAP,
        'market_context': MARKET_CONTEXT,
        'leader_map': leader_map,
    }, ensure_ascii=False)
