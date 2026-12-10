# -*- coding: utf-8 -*-
"""东方财富数据源：搜索联想、个股行情、估值/行业、F10 行业、行业板块排行单页。

所有函数失败都返回空值（[] / {} / None），不向上抛异常。
"""
import datetime as _dt
import json
import os
import re
import time
import urllib.parse

from core.config import BASE, UA
from core.codes import is_stock_code, market_of, secid_of
from core.net import http_get


def em_suggest_multi(keyword, count=20):
    """东方财富搜索联想：返回候选列表 [{name,code,market,classify}]。

    收 A 股（6 位）与港股（5 位）；期货/美股 OTC/ADR 等噪音一律过滤。
    """
    try:
        url = ('https://searchapi.eastmoney.com/api/suggest/get?input='
               + urllib.parse.quote(keyword)
               + '&type=14&token=D43BF722C8E33BDC906FB84D85E326E8&count=' + str(count))
        d = json.loads(http_get(url, {'Referer': 'https://www.eastmoney.com/'}))
        rows = ((d.get('QuotationCodeTable') or {}).get('Data') or [])
        out = []
        seen = set()
        # 噪音类别：期货/美股OTC/基金/板块/可转债等一律排除。
        # 东财返回的 'Classify' 是首字母大写（'Index'/'Fund'），不是全大写，比较前统一转小写。
        noise = {'hkstockf', 'otcbb', 'otcfund', 'bk', 'bc', 'cff', 'sf', 'ef',
                 'ff', 'zs', 'zq', 'hj', 'wh', 'fund', 'etf', 'trust', '34', 'index'}
        for it in rows:
            cls = (it.get('Classify') or '').strip().lower()
            code = str(it.get('Code') or '').strip()
            name = (it.get('Name') or '').strip()
            if not name or cls in noise:
                continue
            is_hk = bool(re.fullmatch(r"\d{5}", code))
            # 港股窝轮/牛熊证/人民币柜台：名称带这些标记的一律不是正股
            hk_noise = ("购", "沽", "牛", "熊", "-R", "-WR", "股权", "债", "证")
            if is_hk and any(w in name for w in hk_noise):
                continue
            if is_hk:
                key = ("hk", code)
                if key in seen:
                    continue
                seen.add(key)
                out.append({"name": name, "code": code, "market": "hk", "classify": cls})
                continue
            if not is_stock_code(code):
                continue
            # A股主板(0/3/6) + 科创板(688) + 北交所(4/8/9)
            key = ('a', code)
            if key in seen:
                continue
            seen.add(key)
            out.append({'name': name, 'code': key[1], 'market': key[0], 'classify': cls})
        return out
    except Exception:
        return []


def em_suggest(keyword):
    """兼容旧调用：优先返回 A 股 6 位代码。"""
    for it in em_suggest_multi(keyword):
        if it['market'] == 'a':
            return it['code']
    return None


def em_stock(code, tries=3):
    """东财个股估值/行业快照：{total_mv,float_mv,industry,board,pe,pb,name}。"""
    for _ in range(tries):
        try:
            d = json.loads(http_get(
                f"http://push2.eastmoney.com/api/qt/stock/get?secid={secid_of(code)}"
                f"&fields=f43,f57,f58,f116,f117,f127,f128,f162,f167"))
            data = d.get('data') or {}

            def x2(v):
                """东财把「没有值」写成 0。PE/PB 为 0 在经济上不可能，
                所以 0 一律当缺失，返回 None，别让 0.0 冒充真实估值。"""
                try:
                    n = float(v) / 100.0
                except Exception:
                    return None
                return n if n else None
            return {'total_mv': data.get('f116'), 'float_mv': data.get('f117'),
                    'industry': data.get('f127') or '', 'board': data.get('f128') or '',
                    'pe': x2(data.get('f162')), 'pb': x2(data.get('f167')),
                    'name': data.get('f58') or ''}
        except Exception:
            time.sleep(0.5)
    return {}


# push2 熔断：整域名不可用时，重试只会把 1.3 秒拖成 2.5 秒。
# 首次失败后进入冷却期，期间直接返回 {}，不再发请求。
_HK_STOCK_COOLDOWN = {'until': 0.0}
_COOLDOWN_SEC = 300


def em_hk_stock(code, tries=3):
    """东财港股估值/行业快照；push2 不可用时返回 {}，由调用方回退名称库行业。

    港股 secid 前缀是 116，与 A 股的 0/1 不同。

    2026-12-10 实测：push2 整域名对港股与 A 股一律 `RemoteDisconnected`，
    单次调用固定浪费 1.3s（两次重试）却必然返回空。这种「整站不可用」不是
    重试能救的，所以加熔断：失败一次后 5 分钟内直接跳过，把耗时还给诊断本身。
    """
    if time.time() < _HK_STOCK_COOLDOWN['until']:
        return {}
    for attempt in range(tries):
        try:
            c = '0' * max(0, 5 - len((code or '').strip())) + (code or '').strip()
            d = json.loads(http_get(
                f'http://push2.eastmoney.com/api/qt/stock/get?secid=116.{c}'
                f'&fields=f43,f57,f58,f116,f117,f127,f128,f162,f167,f168,f48'))
            data = d.get('data') or {}
            if not data:
                continue

            def x2(v):
                # 同 em_stock：0 是「没有值」，不是「估值为 0」。
                try:
                    n = float(v) / 100.0
                except Exception:
                    return None
                return n if n else None

            def f1(v):
                try:
                    return float(v)
                except Exception:
                    return None

            _HK_STOCK_COOLDOWN['until'] = 0.0  # 通了就解除熔断
            return {'total_mv': f1(data.get('f116')), 'float_mv': f1(data.get('f117')),
                    'industry': data.get('f127') or '', 'board': data.get('f128') or '',
                    'name': data.get('f58') or '', 'pe': x2(data.get('f162')),
                    'pb': x2(data.get('f167')), 'turnover': x2(data.get('f168')),
                    'amount': f1(data.get('f48'))}
        except Exception as e:
            # `RemoteDisconnected` 说明对端根本不接这个连接（整站/整域名拒服务），
            # 退避重试只是把 1.3s 拖成 3.1s。这种错误直接熔断，不再重试。
            if 'RemoteDisconnected' in type(e).__name__ or 'RemoteDisconnected' in str(e):
                _HK_STOCK_COOLDOWN['until'] = time.time() + _COOLDOWN_SEC
                return {}
            time.sleep(0.4 * (2 ** attempt))
    # 重试用尽仍无数据 → 也进冷却，避免下一次再做同样的无用功
    _HK_STOCK_COOLDOWN['until'] = time.time() + _COOLDOWN_SEC
    return {}

def em_quote(code, tries=2):
    """东财个股行情（A股/科创板/北交所，UTF-8 JSON）。新浪缺价时兜底。"""
    for _ in range(tries):
        try:
            d = json.loads(http_get(
                f"http://push2.eastmoney.com/api/qt/stock/get?secid={secid_of(code)}"
                f"&fields=f43,f44,f45,f46,f47,f48,f57,f58,f60"))
            data = d.get('data') or {}

            def x(v):
                try:
                    return float(v) / 100.0
                except Exception:
                    return None
            price = x(data.get('f43'))
            prev = x(data.get('f60'))
            if price is None or prev is None or price <= 0 or prev <= 0:
                continue
            return {'name': data.get('f58') or '', 'code': data.get('f57') or code,
                    'price': price, 'prev_close': prev,
                    'open': x(data.get('f46')) or price,
                    'high': x(data.get('f44')) or price,
                    'low': x(data.get('f45')) or price,
                    'volume': data.get('f47'), 'amount': data.get('f48'),
                    'chg': price - prev, 'chg_pct': (price - prev) / prev * 100,
                    'date': '', 'time': '', 'market': market_of(code)}
        except Exception:
            time.sleep(0.4)
    return None


def f10_industry(code):
    """东财 F10 公司概况里的行业（东财 push2 没给行业时兜底）。"""
    try:
        pref = 'SH' if code[0] == '6' else 'SZ'
        d = json.loads(http_get(
            f"https://emweb.securities.eastmoney.com/PC_HSF10/CompanySurvey/PageAjax?code={pref}{code}",
            {'Referer': 'https://emweb.securities.eastmoney.com/'}))
        jbzl = (d.get('jbzl') or [{}])[0]
        em2016 = jbzl.get('EM2016') or ''
        return {'industry3': em2016, 'industry_short': em2016.split('-')[-1] if em2016 else '',
                'csrc': jbzl.get('INDUSTRYCSRC1') or ''}
    except Exception:
        return {}


def sector_page(po, pz=10):
    """东财行业板块排行单页。po=1 降序（领涨），po=0 升序（领跌）。"""
    url = ("http://push2.eastmoney.com/api/qt/clist/get?pn=1&pz=" + str(pz) +
           "&po=" + str(po) + "&np=1&fltt=2&invt=2&fid=f3&fs=m:90+t:2"
           "&fields=f3,f12,f14")
    txt = http_get(url, UA)
    diff = ((json.loads(txt).get('data') or {}).get('diff') or [])
    rows = []
    for d in diff:
        v = d.get('f3')
        if isinstance(v, (int, float)) and d.get('f14'):
            rows.append((d['f14'].strip(), float(v)))
    rows.sort(key=lambda x: x[1], reverse=(po == 1))
    return rows


_HK_F10_CACHE = {}
_HK_F10_DIR = os.path.join(BASE, 'cache', 'hk-f10')


def _hk_f10_read(code, today):
    """F10 是慢变数据，当天取到过就别再打；失败也记一天，别每次诊断都重试。"""
    hit = _HK_F10_CACHE.get(code)
    if hit and hit[0] == today:
        return True, hit[1]
    try:
        with open(os.path.join(_HK_F10_DIR, code + '.json'), encoding='utf-8') as f:
            d = json.load(f)
        if d.get('date') == today:
            out = d.get('value') or {}
            _HK_F10_CACHE[code] = (today, out)
            return True, out
    except Exception:
        pass
    return False, None


def _hk_f10_write(code, today, value):
    _HK_F10_CACHE[code] = (today, value)
    try:
        os.makedirs(_HK_F10_DIR, exist_ok=True)
        with open(os.path.join(_HK_F10_DIR, code + '.json'), 'w', encoding='utf-8') as f:
            json.dump({'date': today, 'value': value}, f, ensure_ascii=False)
    except Exception:
        pass


def em_hk_f10(code):
    """东财港股 F10 公司资料；取不到返回 {}。

    港股没有本地档案，这块是「一句话本质」唯一能落到真实业务的来源。
    F10 是慢变数据：当天结果（含空结果）落 cache/hk-f10/，重启后不必重拉。
    """
    c = '0' * max(0, 5 - len((code or '').strip())) + (code or '').strip()
    today = _dt.date.today().isoformat()
    hit, cached = _hk_f10_read(c, today)
    if hit:
        return cached
    try:
        url = ('https://datacenter.eastmoney.com/securities/api/data/v1/get'
               '?reportName=RPT_HKF10_INFO_ORGPROFILE&columns=ALL'
               '&filter=' + urllib.parse.quote(f'(SECUCODE="{c}.HK")'))
        d = json.loads(http_get(url, {'Referer': 'https://emweb.securities.eastmoney.com/'}))
        rows = ((d.get('result') or {}).get('data')) or []
        if not rows:
            _hk_f10_write(c, today, {})
            return {}
        r = rows[0]
        out = {
            'name': (r.get('SECURITY_NAME_ABBR') or '').strip(),
            'org_name': (r.get('ORG_NAME') or '').strip(),
            'industry': (r.get('BELONG_INDUSTRY') or '').strip(),
            'listing_date': (r.get('LISTING_DATE') or '')[:10],
            'employees': r.get('EMP_NUM'),
            'reg_place': (r.get('REG_PLACE') or '').strip(),
            'web': (r.get('ORG_WEB') or '').strip(),
            'profile': (r.get('ORG_PROFILE') or '').strip(),
            'main_business': (r.get('MAIN_BUSINESS') or '').strip(),
        }
        _hk_f10_write(c, today, out)
        return out
    except Exception:
        _HK_F10_CACHE[c] = {}
        return {}
