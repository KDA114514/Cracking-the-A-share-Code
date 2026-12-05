# -*- coding: utf-8 -*-
"""
个股推荐 / 诊断程序 —— 本地服务（零第三方依赖）
================================================
- 推荐系统：读取「推荐池.json」（由定时任务生成）
- 诊断系统：支持【股票名称】或 6 位代码 → 实时行情 + 个股级深度档案 → 三部分长文诊断
- 档案知识库：stock_kb.py（STOCK_KB / MARKET_CONTEXT / SECTOR_KB / NAME_MAP）

双击「启动.bat」即可打开。
"""
import gzip, json, os, re, time, datetime, urllib.request, urllib.parse
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

from stock_kb import (ASOF, MARKET_CONTEXT, SECTOR_KB, STOCK_KB, NAME_MAP,
                      HK_NAME_MAP, HK_INDUSTRIES)
from f10_dynamic import build_dynamic_kb, LEADER_MAP
import tdx_bridge  # 通达信本地数据桥（Go 服务），不可用时自动降级到公网 HTTP 接口

BASE = os.path.dirname(os.path.abspath(__file__))
STATIC = os.path.join(BASE, 'static')
POOL = os.path.join(BASE, '推荐池.json')
ROOT = os.path.dirname(BASE)  # 上级目录 E:\AA_Daily_A_Shares（收盘报告/政策舆情报告/个股推荐 输出根）

UA = {'User-Agent': 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36',
      'Referer': 'https://quote.eastmoney.com/'}

DISCLAIMER = ('免责声明：以上内容基于公开数据和量化分析，仅供参考，不构成投资建议。'
              '市场有风险，投资需谨慎。任何投资决策应结合个人风险承受能力、资金状况和投资目标独立判断，'
              '必要时咨询持牌专业机构。过往表现不预示未来收益。')


def http_get(url, headers=None, decode='utf-8', timeout=9):
    h = dict(UA)
    h.update(headers or {})
    req = urllib.request.Request(url, headers=h)
    with urllib.request.urlopen(req, timeout=timeout) as r:
        raw = r.read()
        if r.headers.get('Content-Encoding', '').lower() == 'gzip':
            raw = gzip.decompress(raw)
        return raw.decode(decode, 'ignore')


TDX_BASE = 'http://127.0.0.1:8770'


def tdx_get(path, timeout=6):
    try:
        with urllib.request.urlopen(TDX_BASE + path, timeout=timeout) as r:
            return json.loads(r.read().decode('utf-8', 'ignore'))
    except Exception:
        return None


# ---------------- 名称 / 代码解析 ----------------

def market_of(code):
    c0 = code[0]
    if c0 in ('4', '8', '9'):
        return 'bj'
    if c0 == '6':
        return 'sh'
    return 'sz'


def secid_of(code):
    if code[0] == '6':
        return '1.' + code
    return '0.' + code


def valid_code(c):
    return bool(re.fullmatch(r'\d{6}', c or ''))


_STOCK_PREFIX3 = {'600', '601', '603', '605', '688', '689',   # 沪市主板 / 科创板
                  '000', '001', '002', '003', '300', '301',   # 深市主板 / 创业板
                  '920'}                                     # 北交所新代码
_STOCK_PREFIX2 = {'43', '83', '87', '88'}                    # 北交所 430/83x/87x/88x


def is_stock_code(c):
    """是不是 A 股个股（按真实代码段判断）。

    只放行沪深主板/科创板/创业板/北交所个股；ETF/LOF/基金/债券
    （如 487001 港股50R、510300、100700）一律 False。
    """
    c = (c or '').strip()
    if not re.fullmatch(r'\d{6}', c):
        return False
    return c[:3] in _STOCK_PREFIX3 or c[:2] in _STOCK_PREFIX2


def em_suggest_multi(keyword, count=20):
    """东方财富搜索联想：返回候选列表 [{name,code,market,classify}]。

    只收 A 股（6 位）；港股已下线（2026-12-05 用户要求），期货/美股 OTC/ADR 等噪音一律过滤。
    """
    try:
        url = ('https://searchapi.eastmoney.com/api/suggest/get?input='
               + urllib.parse.quote(keyword)
               + '&type=14&token=D43BF722C8E33BDC906FB84D85E326E8&count=' + str(count))
        d = json.loads(http_get(url, {'Referer': 'https://www.eastmoney.com/'}))
        rows = ((d.get('QuotationCodeTable') or {}).get('Data') or [])
        out = []
        seen = set()
        # 噪音类别：期货/美股OTC/基金/板块/可转债等一律排除
        noise = {'HKSTOCKF', 'OTCBB', 'OTCFUND', 'BK', 'BC', 'CFF', 'SF', 'EF',
                 'FF', 'ZS', 'ZQ', 'HJ', 'WH', 'FUND', 'ETF', 'TRUST', '34', 'INDEX'}
        for it in rows:
            cls = it.get('Classify') or ''
            code = str(it.get('Code') or '').strip()
            name = (it.get('Name') or '').strip()
            if not name or cls in noise:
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


def cn_only(s):
    """只保留汉字，去掉字母/数字/标点及 -W/-S/-B 等后缀"""
    return re.sub(r'[^\u4e00-\u9fff]', '', s or '')


def suggest_candidates(text, limit=10):
    """模糊搜索：返回候选列表 [{name,code,market,src,exact}]。

    本地 A 股名称库优先，东方财富在线联想兜底；精确匹配排最前。
    供搜索框下拉/候选列表使用，用户可从中点选。
    """
    t = (text or '').strip()
    if not t:
        return []
    key = re.sub(r'[\s\*（(].*$', '', t).strip()
    key_cn = cn_only(key)
    out = []
    seen = set()

    def add(name, code, market, src, exact):
        k = (market, code)
        if k in seen:
            return
        seen.add(k)
        out.append({'name': name, 'code': code, 'market': market,
                    'src': src, 'exact': bool(exact)})

    # 本地精确
    if t in NAME_MAP and is_stock_code(NAME_MAP[t]):
        add(t, NAME_MAP[t], 'a', '本地名称库', True)
    # 本地模糊（查询 ⊆ 名称，避免「比亚迪股份」误配 A 股「比亚迪」）
    if key_cn:
        for n, c in NAME_MAP.items():
            if not is_stock_code(c):
                continue
            n_cn = cn_only(n)
            if n_cn and (n_cn == key_cn or (len(key_cn) >= 2 and key_cn in n_cn)):
                add(n, c, 'a', '本地名称库', n == t)
    # 在线联想
    for it in em_suggest_multi(t):
        add(it['name'], it['code'], it['market'], '东方财富在线联想', False)
    # 精确优先
    out.sort(key=lambda x: 0 if x['exact'] else 1)
    return out[:limit]


def hk_code(code):
    c = (code or '').strip()
    return '0' * max(0, 5 - len(c)) + c


def em_hk_stock(code, tries=2):
    """东财港股估值；push2 不可用时返回空，由调用方回退名称库行业。"""
    for _ in range(tries):
        try:
            c = hk_code(code)
            d = json.loads(http_get(
                f'http://push2.eastmoney.com/api/qt/stock/get?secid=116.{c}'
                f'&fields=f43,f57,f58,f116,f117,f127,f128,f162,f167,f168,f48'))
            data = d.get('data') or {}
            if not data:
                continue

            def x2(v):
                try:
                    return float(v) / 100.0
                except Exception:
                    return None

            def f1(v):
                try:
                    return float(v)
                except Exception:
                    return None

            return {'total_mv': f1(data.get('f116')), 'float_mv': f1(data.get('f117')),
                    'industry': data.get('f127') or '', 'board': data.get('f128') or '',
                    'name': data.get('f58') or '', 'pe': x2(data.get('f162')),
                    'pb': x2(data.get('f167')), 'turnover': x2(data.get('f168')),
                    'amount': f1(data.get('f48'))}
        except Exception:
            time.sleep(0.5)
    return {}


def hk_industry_of(name):
    for words, industry in HK_INDUSTRIES:
        if any(w in (name or '') for w in words):
            return industry
    return ''


def hk_stock(code):
    """腾讯港股行情；通达信代码表不含港股，港股固定走公网接口。"""
    try:
        c = hk_code(code)
        txt = http_get(f'http://qt.gtimg.cn/q=hk{c}', {'Referer': 'https://gu.qq.com/'}, 'gbk')
        m = re.search(r'="([^"]*)"', txt)
        if not m:
            return None
        f = m.group(1).split('~')
        if len(f) < 35 or not f[1]:
            return None

        def fnum(i):
            try:
                return float(f[i])
            except Exception:
                return 0.0

        price = fnum(3)
        prev = fnum(4)
        if not prev:
            return None
        high = fnum(33) or price
        low = fnum(34) or price
        chg = price - prev
        return {'name': f[1], 'code': c, 'market': 'hk', 'price': price, 'prev_close': prev,
                'open': fnum(5) or price, 'high': high, 'low': low,
                'volume': fnum(6), 'amount': None, 'date': '', 'time': '',
                'chg': chg, 'chg_pct': chg / prev * 100,
                'pe': fnum(39) or None, 'total_mv': (fnum(45) * 1e8) or None}
    except Exception:
        return None


def resolve_code(text):
    """返回 (code, matched_name, source, market)；market 为 'a' 或 'hk'；无法解析返回 None"""
    t = (text or '').strip()
    if not t:
        return None
    m_hk = re.fullmatch(r'(?:hk[.\s]*)?(\d{1,5})', t, re.I)
    if m_hk:
        return (hk_code(m_hk.group(1)), '', '港股代码直输', 'hk')
    # 纯数字但不是 6 位且不是港股写法 → 无法识别，
    # 否则会落到东财联想里被误配成 100700 之类的基金代码。
    if re.fullmatch(r'\d+', t) and len(t) != 6:
        return None
    # A股 6 位个股代码（1/2/5 开头是基金/债券/ETF，不支持）
    if valid_code(t):
        return (t, '', '代码直输', 'a') if is_stock_code(t) else None
    # 文本中带 6 位代码
    m = re.search(r'(?<!\d)(\d{6})(?!\d)', t)
    if m:
        return (m.group(1), t, '文本内代码解析', 'a')
    # 本地 A 股名称库（精确 + 汉字模糊：查询 ⊆ 名称）
    key = re.sub(r'[\s\*（(].*$', '', t).strip()
    if t in NAME_MAP and is_stock_code(NAME_MAP[t]):
        return (NAME_MAP[t], t, '本地名称库', 'a')
    key_cn = cn_only(key)
    if key_cn and len(key_cn) >= 2:
        for n, c in NAME_MAP.items():
            if not is_stock_code(c):
                continue
            n_cn = cn_only(n)
            if n_cn and key_cn in n_cn:
                return (c, n, '本地名称库（汉字模糊）', 'a')
    if t in HK_NAME_MAP:
        return (HK_NAME_MAP[t], t, '港股名称库', 'hk')
    if key_cn and len(key_cn) >= 2:
        for n, c in HK_NAME_MAP.items():
            n_cn = cn_only(n)
            if n_cn and key_cn in n_cn:
                return (c, n, '港股名称库（汉字模糊）', 'hk')
    # 东方财富在线检索（只认 A 股）
    t_cn = cn_only(t)
    cands = em_suggest_multi(t)
    for it in cands:
        if t_cn and it['name'] and cn_only(it['name']) == t_cn:
            return (it['code'], it['name'], '东方财富在线检索', it['market'])
    for it in cands:
        if it['market'] == 'a':
            return (it['code'], it['name'], '东方财富在线检索', 'a')
    return None


# ---------------- 数据源（全部容错） ----------------

def sina_stock(code):
    d = tdx_get('/quote?codes=' + code)
    if d and d.get('ok') and d.get('data'):
        q = d['data'][0]
        price = q.get('close') or 0.0
        prev = q.get('last_close') or 0.0
        chg = price - prev
        chg_pct = chg / prev * 100 if prev else 0.0
        name = ''
        sg = tdx_get('/suggest?q=' + code)
        if sg and sg.get('ok'):
            for it in sg.get('candidates') or []:
                if it.get('code') == code:
                    name = it.get('name') or ''
                    break
        return {'name': name, 'price': price, 'prev_close': prev, 'open': q.get('open') or 0.0,
                'high': q.get('high') or 0.0, 'low': q.get('low') or 0.0,
                'volume': float(q.get('volume') or 0), 'amount': float(q.get('amount') or 0),
                'chg': chg, 'chg_pct': chg_pct, 'date': '', 'time': ''}
    try:
        txt = http_get(f"http://hq.sinajs.cn/list={market_of(code)}{code}",
                       {'Referer': 'https://finance.sina.com.cn'}, 'gbk')
        m = re.search(r'="([^"]*)"', txt)
        if not m:
            return None
        f = m.group(1).split(',')
        if len(f) < 32 or not f[0]:
            return None
        price = float(f[3]); prev = float(f[2]); openp = float(f[1])
        chg = price - prev
        chg_pct = chg / prev * 100 if prev else 0.0
        return {'name': f[0], 'price': price, 'prev_close': prev, 'open': openp,
                'high': float(f[4]), 'low': float(f[5]),
                'volume': float(f[8]), 'amount': float(f[9]),
                'chg': chg, 'chg_pct': chg_pct, 'date': f[30], 'time': f[31]}
    except Exception:
        return None


def sina_index(sym):
    """单只指数（新浪简版，兜底用）。"""
    try:
        txt = http_get(f"http://hq.sinajs.cn/list=s_{sym}",
                       {'Referer': 'https://finance.sina.com.cn'}, 'gbk')
        m = re.search(r'="([^"]*)"', txt)
        if not m:
            return None
        f = m.group(1).split(',')
        if len(f) < 4:
            return None
        # 新浪指数 s_ 格式：名称,当前点位,涨跌额,涨跌幅%,成交量(手),成交额(万)
        return {'name': f[0], 'price': float(f[1]), 'chg': float(f[2]), 'chg_pct': float(f[3])}
    except Exception:
        return None


def sina_indices(syms):
    """批量指数行情（新浪全量格式，带日期/时间/成交额，一次请求取全）。

    休市时返回最近一个交易日的收盘快照；开市时返回最新盘中快照。
    """
    out = {}
    d = tdx_get('/index?codes=' + ",".join(s[2:] for s in syms))
    if d and d.get('ok') and d.get('data'):
        names = {}
        sg_all = tdx_get('/codes')
        if sg_all and sg_all.get('ok'):
            for it in sg_all.get('data') or []:
                names[it.get('code')] = it.get('name')
        for q in d['data']:
            code = q.get('code') or ''
            price = q.get('close') or 0.0
            prev = q.get('last_close') or 0.0
            chg = price - prev if prev else 0.0
            nm = names.get(code) or code
            out[nm] = {
                'name': nm, 'price': price, 'chg': chg,
                'chg_pct': (chg / prev * 100) if prev else 0.0,
                'amount': float(q.get('amount') or 0),
                'date': '', 'time': '',
            }
        if out:
            return out
    try:
        txt = http_get("http://hq.sinajs.cn/list=" + ",".join(syms),
                       {'Referer': 'https://finance.sina.com.cn'}, 'gbk')
        for line in txt.splitlines():
            m = re.search(r'hq_str_([a-z0-9]+)="([^"]*)"', line)
            if not m:
                continue
            f = m.group(2).split(',')
            # 全量格式：0名称,1今开,2昨收,3现价,...,9成交额,...,30日期,31时间
            if len(f) < 32 or not f[0] or not f[3]:
                continue
            prev = float(f[2]) if f[2] else 0.0
            price = float(f[3])
            chg = price - prev if prev else 0.0
            out[f[0]] = {
                'name': f[0], 'price': price, 'chg': chg,
                'chg_pct': (chg / prev * 100) if prev else 0.0,
                'amount': float(f[9]) if f[9] else 0.0,
                'date': f[30], 'time': f[31],
            }
    except Exception:
        out = {}
    if not out:
        for sym in syms:
            idx = sina_index(sym)
            if idx:
                out[idx['name']] = idx
    return out


_WEEK_CN = ['周一', '周二', '周三', '周四', '周五', '周六', '周日']


def bridge_indices():
    """通达信桥指数行情 → 与 sina_indices 相同结构（dict: 名称 → 行情）。

    桥不可用时返回 None，由调用方回退新浪。
    """
    try:
        rows = tdx_bridge.indices('000001,399001,399006,000905,000852,000300')
    except Exception:
        return None
    if not rows:
        return None
    out = {}
    for r in rows:
        nm = (r or {}).get('name') or ''
        if not nm:
            continue
        out[nm] = {'name': nm, 'price': r.get('price'),
                   'chg': r.get('chg'), 'chg_pct': r.get('chg_pct') or 0.0,
                   'amount': r.get('amount'), 'date': r.get('date') or ''}
    return out or None


def _date_cn(d):
    try:
        dt = datetime.datetime.strptime(d, '%Y-%m-%d')
        return f"{d}（{_WEEK_CN[dt.weekday()]}）"
    except Exception:
        return d


def build_market_env(market, q=None):
    """按最新指数行情生成「市场环境」：开市=最新盘中，休市=最近收盘。

    返回 (日期标签, 风格判断, 指数+成交额说明)。
    """
    if not market:
        return (MARKET_CONTEXT['date'], MARKET_CONTEXT['style'],
                '指数行情未获取，以下沿用最近收盘报告语境')

    first = market.get('上证指数') or next(iter(market.values()))
    d = first.get('date') or ((q or {}).get('date') or '')
    t = first.get('time') or ((q or {}).get('time') or '')
    now = datetime.datetime.now(datetime.timezone(datetime.timedelta(hours=8)))
    today = now.strftime('%Y-%m-%d')

    phase = '最近收盘'
    if d == today:
        hm = t[:5] if t else now.strftime('%H:%M')
        if hm < '09:30':
            phase = '盘前'
        elif hm <= '11:30' or ('13:00' <= hm <= '15:00'):
            phase = '盘中实时'
        elif '11:30' < hm < '13:00':
            phase = '午间休市'
        else:
            phase = '收盘'

    date_label = _date_cn(d) if d else _date_cn(today)
    note = '，'.join(f"{n} {v['chg_pct']:+.2f}%" for n, v in market.items())
    amt = ((market.get('上证指数', {}).get('amount') or 0)
           + (market.get('深证成指', {}).get('amount') or 0))
    if amt > 0:
        suffix = '（当日累计）' if phase in ('盘中实时', '午间休市') else ''
        note += f"；两市成交约 {amt / 1e12:.2f} 万亿{suffix}"
    note += f"（{phase}）"

    def _p(name):
        return market.get(name, {}).get('chg_pct')

    hs300, zz500, zz1000 = _p('沪深300'), _p('中证500'), _p('中证1000')
    if None not in (hs300, zz500, zz1000):
        if zz1000 > zz500 > hs300:
            style = '小盘强于大盘（中证1000 > 中证500 > 沪深300），小盘/题材相对活跃'
        elif hs300 > zz500 > zz1000:
            style = '大盘权重相对抗跌（沪深300 > 中证500 > 中证1000），小盘成长承压'
        else:
            style = '大小盘分化不明显（按上述指数涨跌幅排序）'
    else:
        style = '风格分化以指数涨跌幅为准'
    return (date_label, style, note)


def sina_sector_rank():
    """新浪行业板块涨跌（东财不稳定时的兜底源）。"""
    txt = http_get('http://vip.stock.finance.sina.com.cn/q/view/newSinaHy.php',
                   {'Referer': 'https://finance.sina.com.cn'}, 'gbk')
    body = txt[txt.find('{'):txt.rfind('}') + 1]
    rows = []
    for _, v in json.loads(body).items():
        f = v.split(',')
        if len(f) >= 6:
            try:
                rows.append((f[1].strip(), float(f[5])))
            except Exception:
                pass
    rows.sort(key=lambda x: x[1], reverse=True)
    if not rows:
        return [], []
    return rows[:5], rows[-5:][::-1]


def _em_sector_page(po, pz=10):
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


def sector_rank(tries=2):
    """行业板块涨跌幅排行：东财优先，新浪兜底。

    返回 (领涨, 领跌, 数据源)。最新交易日收盘或盘中实时，随行情节拍。
    东财单页最多 100 条，因此领涨取降序页、领跌取升序页，避免「跌幅榜」取到
    涨幅榜尾部（仍是上涨板块）的错误。
    """
    for i in range(tries):
        try:
            hot = _em_sector_page(1, 10)[:5]
            cold = _em_sector_page(0, 10)[:5]
            if hot:
                return hot, cold, '东方财富行业板块'
        except Exception:
            pass
        if i < tries - 1:
            time.sleep(0.3)
    try:
        hot, cold = sina_sector_rank()
        if hot or cold:
            return hot, cold, '新浪行业板块'
    except Exception:
        pass
    return [], [], ''


def _sector_hit(industry, rows):
    """在板块排行里找个股所属行业（名称包含 / 2 字片段兜底）。"""
    ind = (industry or '').strip()
    if not ind or ind in ('未获取', '—'):
        return None
    for n, c in rows:
        if n == ind or n in ind or ind in n:
            return (n, c)
    for n, c in rows:
        for i in range(len(ind) - 1):
            if ind[i:i + 2] in n:
                return (n, c)
    return None


def em_stock(code, tries=3):
    out = {}
    q = tdx_get('/quote?codes=' + code)
    f = tdx_get('/finance?code=' + code)
    if q and q.get('ok') and q.get('data') and f and f.get('ok') and f.get('data'):
        quote = q['data'][0]
        fin = f['data']
        price = quote.get('close') or 0.0
        total_shares = float(fin.get('总股本') or 0)
        float_shares = float(fin.get('流通股本') or 0)
        if price > 0 and total_shares > 0:
            out['total_mv'] = total_shares * price
            out['float_mv'] = float_shares * price
        sg = tdx_get('/suggest?q=' + code)
        if sg and sg.get('ok'):
            for it in sg.get('candidates') or []:
                if it.get('code') == code:
                    out['name'] = it.get('name') or ''
                    break

    for _ in range(tries):
        try:
            d = json.loads(http_get(
                f"http://push2.eastmoney.com/api/qt/stock/get?secid={secid_of(code)}"
                f"&fields=f43,f57,f58,f116,f117,f127,f128,f162,f167"))
            data = d.get('data') or {}

            def x2(v):
                try:
                    return float(v) / 100.0
                except Exception:
                    return None
            em = {'total_mv': data.get('f116'), 'float_mv': data.get('f117'),
                  'industry': data.get('f127') or '', 'board': data.get('f128') or '',
                  'pe': x2(data.get('f162')), 'pb': x2(data.get('f167')),
                  'name': data.get('f58') or ''}
            for k, v in em.items():
                if out.get(k) in (None, '', 0):
                    out[k] = v
            return out
        except Exception:
            time.sleep(0.5)
    return out


def em_quote(code, tries=2):
    """东财个股行情（A股/科创板/北交所，UTF-8 JSON）。新浪缺价时兜底。"""
    d = tdx_get('/quote?codes=' + code)
    if d and d.get('ok') and d.get('data'):
        q = d['data'][0]
        price = q.get('close') or 0.0
        prev = q.get('last_close') or 0.0
        if price > 0 and prev > 0:
            name = ''
            sg = tdx_get('/suggest?q=' + code)
            if sg and sg.get('ok'):
                for it in sg.get('candidates') or []:
                    if it.get('code') == code:
                        name = it.get('name') or ''
                        break
            return {'name': name, 'code': code,
                    'price': price, 'prev_close': prev,
                    'open': q.get('open') or price,
                    'high': q.get('high') or price,
                    'low': q.get('low') or price,
                    'volume': q.get('volume'), 'amount': q.get('amount'),
                    'chg': price - prev, 'chg_pct': (price - prev) / prev * 100}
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


def tencent_stock(code):
    try:
        txt = http_get(f"http://qt.gtimg.cn/q={market_of(code)}{code}",
                       {'Referer': 'https://gu.qq.com/'}, 'gbk')
        m = re.search(r'="([^"]*)"', txt)
        if not m:
            return {}
        f = m.group(1).split('~')
        if len(f) < 50:
            return {}

        def fnum(i):
            try:
                return float(f[i])
            except Exception:
                return None
        return {'pe': fnum(39), 'pb': fnum(46),
                'float_mv': (fnum(44) * 1e8) if fnum(44) is not None else None,
                'total_mv': (fnum(45) * 1e8) if fnum(45) is not None else None,
                'turnover': fnum(38), 'amp': fnum(43), 'vol_ratio': fnum(49)}
    except Exception:
        return {}


def f10_industry(code):
    d = tdx_get('/f10?code=' + code + '&name=' + urllib.parse.quote('公司概况'))
    if d and d.get('ok') and d.get('content'):
        m = re.search(r'通达信研究行业│([^│]+)│', d['content'])
        if m:
            tdx_hy = m.group(1).strip()
            short = tdx_hy.split('-')[-1].strip() if tdx_hy else ''
            m2 = re.search(r'证监会行业│([^│]+)│', d['content'])
            csrc = m2.group(1).strip() if m2 else ''
            return {'industry3': tdx_hy, 'industry_short': short, 'csrc': csrc}
    try:
        pref = 'BJ' if code[0] in '489' else ('SH' if code[0] == '6' else 'SZ')
        d = json.loads(http_get(
            f"https://emweb.securities.eastmoney.com/PC_HSF10/CompanySurvey/PageAjax?code={pref}{code}",
            {'Referer': 'https://emweb.securities.eastmoney.com/'}))
        jbzl = (d.get('jbzl') or [{}])[0]
        em2016 = jbzl.get('EM2016') or ''
        return {'industry3': em2016, 'industry_short': em2016.split('-')[-1] if em2016 else '',
                'csrc': jbzl.get('INDUSTRYCSRC1') or ''}
    except Exception:
        return {}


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


# ---------------- 档案装配 ----------------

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
        'anchor': '未获取该公司的客户集中度、大股东与锚定龙头信息，不做推断。',
        'driver': [f"行业层面：{prof['feature']}", '个股层面：需以公司订单/公告/财报验证'],
        'bright': '无法判断（缺少个股级资料）。',
        'elasticity': f"按行业口径：{prof['feature']}。",
        'index_link': f"跟随 {industry} 所属板块 beta。",
        'capital': '未获取该股资金结构，不做推断。',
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


# ---------------- 诊断主流程 ----------------

def build_hk_diagnosis(code, matched, resolve_src, text):
    q = hk_stock(code)
    if not q or (q.get('price') or 0) <= 0:
        return {'ok': False, 'msg': f'{code} 未查到有效港股行情。'}

    e = em_hk_stock(code)
    name = q.get('name') or e.get('name') or matched or code
    name = re.sub(r'[（(](?:已迁移|已切换|已退市|退市|已转板)[）)]$', '', name).strip() or name

    total_mv = e.get('total_mv') or q.get('total_mv')
    float_mv = e.get('float_mv')
    pe = e.get('pe') if e.get('pe') else q.get('pe')
    pb = e.get('pb')
    turnover = e.get('turnover')
    if q.get('amount') is not None:
        q['amount'] = e.get('amount') or q.get('amount')
    amp = ((q['high'] - q['low']) / q['prev_close'] * 100
           if q.get('prev_close') and q.get('high') and q.get('low') else None)

    def pe_level():
        if pe is None:
            return '未知'
        if pe <= 0:
            return '亏损'
        if pe <= 15:
            return '低'
        if pe <= 30:
            return '中'
        if pe <= 50:
            return '偏高'
        return '高'

    industry = hk_industry_of(name) or e.get('industry') or '港股'
    meta = {'pe': pe, 'pb': pb, 'total_mv': total_mv, 'float_mv': float_mv,
            'industry': industry, 'board': e.get('board') or '—',
            'pe_level': pe_level(), 'mv_class': classify_mv(total_mv),
            'turnover': turnover, 'amp': amp}

    kb, _ = fallback_kb(code, name, industry, sector_profile(industry))
    deep = False
    mode = 'fallback'

    market = bridge_indices() or sina_indices(
        ['sh000001', 'sz399001', 'sz399006',
         'sh000905', 'sh000852', 'sh000300'])
    env_date, env_style, market_note = build_market_env(market, q)
    hot, cold, sec_src = sector_rank()

    return {
        'ok': True, 'code': code, 'name': name, 'deep': deep, 'kb_mode': mode,
        'resolve': resolve_src, 'matched': matched,
        'quote': q,
        'extra': {'industry': industry, 'board': meta['board'],
                  'total_mv': fmt_yi(total_mv), 'float_mv': fmt_yi(float_mv),
                  'pe': pe, 'pb': pb, 'pe_level': meta['pe_level'],
                  'turnover': round(turnover, 2) if turnover else None,
                  'mv_class': meta['mv_class'],
                  'amp': round(amp, 2) if amp else None},
        'part1': _part1(kb, q, meta, market, market_note, deep, env_date, env_style,
                        hot, cold, sec_src),
        'part2': _part2(kb, q, meta, deep),
        'part3': _part3(kb, q, meta, deep),
        'market': market,
        'market_env': {'date': env_date, 'style': env_style, 'note': market_note,
                       'hot': hot, 'cold': cold, 'sector_src': sec_src},
        'asof': '港股实时行情（最新）',
        'kb_sources': kb.get('sources', []),
    }


def build_diagnosis(text):
    r = resolve_code(text)
    if not r:
        return {'ok': False, 'msg': f'未能识别「{text}」。可输入股票名称或 6 位 A 股代码（如 贵州茅台 / 600519）。'}
    code, matched, resolve_src, mkt = r

    if mkt == 'hk':
        return build_hk_diagnosis(code, matched, resolve_src, text)

    if not valid_code(code):
        return {'ok': False, 'msg': f'解析到的代码 {code} 不是有效的 6 位 A 股代码。'}
    # A 股优先走通达信桥（行情+市值+PE/PB+换手+行业一次取全），失败再回退公网接口
    b = tdx_bridge.stock(code)
    e = {}
    t = {}
    if b and (b.get('price') or 0) > 0:
        q = {k: b.get(k) for k in ('name', 'code', 'price', 'prev_close', 'open',
                                   'high', 'low', 'volume', 'amount', 'chg',
                                   'chg_pct', 'date', 'time')}
        q['date'] = q.get('date') or datetime.datetime.now().strftime('%Y-%m-%d')
        q['time'] = q.get('time') or datetime.datetime.now().strftime('%H:%M:%S')
        e = {'total_mv': b.get('total_mv'), 'float_mv': b.get('float_mv'),
             'industry': b.get('industry') or '', 'board': b.get('board') or '',
             'pe': b.get('pe'), 'pb': b.get('pb'),
             'turnover': b.get('turnover'), 'amount': b.get('amount'),
             'name': b.get('name') or ''}
        t = {'turnover': b.get('turnover')}
        if not e['industry'] or not e['name'] or not q.get('name'):
            # 通达信代码表不含北交所 920 段，缺名称或行业时回退公网接口补齐
            _em = em_stock(code)
            e['industry'] = e['industry'] or (_em or {}).get('industry') or ''
            e['name'] = e['name'] or (_em or {}).get('name') or ''
            if not q.get('name') or not e['name']:
                _sq = sina_stock(code)
                _nm = (_sq or {}).get('name') or ''
                q['name'] = q.get('name') or _nm
                e['name'] = e['name'] or _nm
            if not e['industry']:
                _f10 = f10_industry(code)
                e['industry'] = _f10.get('industry3') or _f10.get('industry_short') or ''
    else:
        q = sina_stock(code)
        # 北交所老代码（4/8 开头）新浪常返回 0 价，用东财行情兜底
        if not q or (q.get('price') or 0) <= 0:
            q = em_quote(code)
        e = em_stock(code)
        t = tencent_stock(code)
    tdx_mv = b if b and (b.get('price') or 0) > 0 else (tdx_bridge.stock(code) or {})
    if not t.get('pe'):
        tk = tencent_stock(code)
        t = {**tk, **{k: v for k, v in t.items() if v is not None}}
    industry = e.get('industry') or tdx_mv.get('industry_short') or ''
    if not industry:
        f10 = f10_industry(code)
        industry = f10.get('industry_short') or f10.get('industry3') or ''
    if not q or (q.get('price') or 0) <= 0:
        # 北交所老代码（430/83x/87x/88x）已迁移到 920 段：新浪能给出名称但价格为 0，
        # 用名称重新解析到新代码再取一次行情。
        if is_stock_code(code):
            _sq = sina_stock(code)
            _nm = (_sq or {}).get('name') or ''
            if _nm:
                _r = resolve_code(_nm)
                if _r and _r[0] != code and _r[3] == 'a':
                    code = _r[0]
                    matched = _r[1] or matched
                    resolve_src = f'{resolve_src}（{_r[2]}）'
                    q = sina_stock(code)
                    if not q or (q.get('price') or 0) <= 0:
                        q = em_quote(code)
                    e = em_stock(code)
                    t = tencent_stock(code)
                    b = tdx_bridge.stock(code) or {}
                    tdx_mv = b if (b.get('price') or 0) > 0 else {}
                    if not t.get('pe'):
                        tk = tencent_stock(code)
                        t = {**tk, **{k: v for k, v in t.items() if v is not None}}
                    industry = e.get('industry') or tdx_mv.get('industry_short') or ''
                    if not industry:
                        f10 = f10_industry(code)
                        industry = f10.get('industry3') or f10.get('industry_short') or ''
    if not q or (q.get('price') or 0) <= 0:
        return {'ok': False,
                'msg': f'{code} 未查到有效行情。请确认是 A 股个股代码'
                       f'（6 位；688 科创板、4/8/9 北交所），ETF/基金/债券不支持诊断。'}

    name = (q or {}).get('name') or matched or e.get('name') or STOCK_KB.get(code, {}).get('name') or code
    name = re.sub(r'[（(](?:已迁移|已切换|已退市|退市|已转板)[）)]$', '', name).strip() or name

    total_mv = e.get('total_mv') or t.get('total_mv') or tdx_mv.get('total_mv')
    float_mv = e.get('float_mv') or t.get('float_mv') or tdx_mv.get('float_mv')
    pe = e.get('pe') if e.get('pe') is not None else t.get('pe')
    pb = e.get('pb') if e.get('pb') is not None else t.get('pb')
    turnover = t.get('turnover')
    if turnover is None and float_mv and q:
        turnover = (q.get('amount') or 0) / float_mv * 100
    amp = t.get('amp')
    if amp is None and q and q.get('prev_close') and q.get('high') and q.get('low'):
        amp = (q['high'] - q['low']) / q['prev_close'] * 100

    def pe_level():
        if pe is None:
            return '未知'
        if pe <= 0:
            return '亏损'
        if pe <= 15:
            return '低'
        if pe <= 30:
            return '中'
        if pe <= 50:
            return '偏高'
        return '高'

    meta = {'pe': pe, 'pb': pb, 'total_mv': total_mv, 'float_mv': float_mv,
            'industry': industry, 'board': e.get('board') or '—',
            'pe_level': pe_level(), 'mv_class': classify_mv(total_mv),
            'turnover': turnover, 'amp': amp}

    kb, deep, mode = load_kb(code, name, industry, meta)

    # 指数：优先通达信桥（一次取全，不走公网反爬），失败回退新浪
    market = bridge_indices() or sina_indices(
        ['sh000001', 'sz399001', 'sz399006',
         'sh000905', 'sh000852', 'sh000300'])
    env_date, env_style, market_note = build_market_env(market, q)
    hot, cold, sec_src = sector_rank()

    part1 = _part1(kb, q, meta, market, market_note, deep, env_date, env_style,
                   hot, cold, sec_src)
    part2 = _part2(kb, q, meta, deep)
    part3 = _part3(kb, q, meta, deep)

    return {
        'ok': True, 'code': code, 'name': name, 'deep': deep, 'kb_mode': mode,
        'resolve': resolve_src, 'matched': matched,
        'quote': q,
        'extra': {'industry': industry, 'board': meta['board'],
                  'total_mv': fmt_yi(total_mv), 'float_mv': fmt_yi(float_mv),
                  'pe': pe, 'pb': pb, 'pe_level': meta['pe_level'],
                  'turnover': round(turnover, 2) if turnover else None,
                  'mv_class': meta['mv_class'],
                  'amp': round(amp, 2) if amp else None},
        'part1': part1, 'part2': part2, 'part3': part3,
        'market': market,
        'market_env': {'date': env_date, 'style': env_style, 'note': market_note,
                       'hot': hot, 'cold': cold, 'sector_src': sec_src},
        'asof': (f"{q['date']} {q['time']}" if q and q.get('date')
                 else f"档案资料截至 {ASOF}"),
        'kb_sources': kb.get('sources', []),
    }


def _q_snapshot(q, meta):
    if not q:
        return ('实时行情未获取（可能非交易时段或接口限流），'
                '以下价格相关的短线判断请务必以行情终端为准；档案与逻辑部分不受影响。')
    return (f"现价 {q['price']:.2f} 元（{q['chg']:+.2f} / {q['chg_pct']:+.2f}%），"
            f"昨收 {q['prev_close']:.2f}、今开 {q['open']:.2f}，"
            f"最高/最低 {q['high']:.2f}/{q['low']:.2f}，成交额 {fmt_yi(q['amount'])}，"
            f"换手率 {meta['turnover']:.2f}%" if meta.get('turnover') is not None else
            f"现价 {q['price']:.2f} 元（{q['chg_pct']:+.2f}%），成交额 {fmt_yi(q['amount'])}")


# ---- 第一部分：市场行为影响 ----
def _mainline_hint(industry, name, hot=None, cold=None):
    """按最新板块涨跌排行判断个股所属行业是否处在资金主线。"""
    hot = hot or []
    cold = cold or []
    h = _sector_hit(industry, hot)
    if h:
        return (f"{name} 所属「{h[0]}」板块今日领涨（{h[1]:+.2f}%），"
                f"正处在资金主线方向。")
    c = _sector_hit(industry, cold)
    if c:
        return (f"{name} 所属「{c[0]}」板块今日领跌（{c[1]:+.2f}%），"
                f"短线承压，需等资金回流。")
    if industry and industry not in ('未获取', '—'):
        return (f"{name} 所属「{industry}」不在今日领涨/领跌前列，"
                f"跟随大盘与板块自身节奏，缺少板块级合力。")
    return f"{name} 所属行业未获取，主线定位以板块资金流为准。"


def _sector_note(hot, cold, src=''):
    if not hot and not cold:
        return '板块排行未获取'
    seg = []
    if hot:
        seg.append('领涨 ' + '、'.join(f"{n} {c:+.2f}%" for n, c in hot[:3]))
    if cold:
        seg.append('领跌 ' + '、'.join(f"{n} {c:+.2f}%" for n, c in cold[:2]))
    return '；'.join(seg) + (f"（{src}，最新时点）" if src else '')


def _part1(kb, q, meta, market, market_note, deep, env_date=None, env_style=None,
           hot=None, cold=None, sec_src=''):
    L = []
    L.append(f"【市场环境】{env_date or MARKET_CONTEXT['date']} {market_note}；"
             f"{env_style or MARKET_CONTEXT['style']}。")
    L.append(f"【板块温度】{_sector_note(hot, cold, sec_src)}。")
    L.append(f"【主线定位】{_mainline_hint(meta['industry'], kb['name'], hot, cold)}")
    L.append(f"【个股当日】{_q_snapshot(q, meta)}。行业 {meta['industry']}，"
             f"总市值 {fmt_yi(meta['total_mv'])}（{meta['mv_class']}）、"
             f"PE {meta['pe'] if meta['pe'] is not None else '—'}（{meta['pe_level']}水位）。")
    return L


# ---- 第二部分：自身炒作逻辑 ----
def _part2(kb, q, meta, deep):
    L = []
    L.append(f"【一句话本质】{kb['one_liner']}")
    L.append(f"【标签】{kb['tag']}")
    L.append(f"【产业链】{kb['chain']}")
    L.append(f"【利润空间】{kb['profit']}")
    L.append(f"【想象力】{kb['imagination']}")
    L.append(f"【客户/股东】{kb['anchor']}")
    L.append("【驱动】" + "".join(f"（{i+1}）{d}。" for i, d in enumerate(kb.get('driver', []))))
    L.append(f"【明牌度】{kb['bright']}")
    L.append(f"【弹性】{kb['elasticity']}")
    L.append(f"【指数关联】{kb['index_link']}")
    L.append(f"【资金参与】{kb['capital']}")
    L.append(f"【板块位置】{kb['peer']}")
    L.append(f"【估值位置】{kb['position']}"
             + (f" 实时：{_q_snapshot(q, meta)}。" if q else ""))
    L.append("【风险】" + "".join(f"（{i+1}）{r}。" for i, r in enumerate(kb.get('risk', []))))
    L.append("【来源】" + '；'.join(kb.get('sources', [])) + f"（数据截止 {ASOF}）")
    return L


# ---- 第三部分：短线交易策略 ----
def _part3(kb, q, meta, deep):
    L = []
    chg = q['chg_pct'] if q else None
    if chg is None:
        pos = '无法判定（实时行情未获取）'
        pos_note = '请以行情终端确认位置后再套用下方情景。'
    elif chg >= 6:
        pos = '强势启动 / 接近高位加速'
        pos_note = '远离 5 日线且放量，追高赔率变差，重点是次日承接。'
    elif chg >= 2:
        pos = '偏强启动（趋势中继或右侧确认）'
        pos_note = '需确认放量突破与板块资金同步净流入。'
    elif chg > -2:
        pos = '震荡整固 / 方向未明'
        pos_note = '正常换手，不宜无信号加仓。'
    else:
        pos = '走弱 / 下跌反抽待验证'
        pos_note = '5 日线下方无量的反弹通常是反抽而非反转。'

    L.append(f"【当前位置】{pos}。{pos_note}")
    L.append(f"【策略基调】{kb['strategy']}")
    L.append(f"【估值约束】PE {meta['pe'] if meta['pe'] is not None else '—'}（{meta['pe_level']}）、"
             f"总市值 {fmt_yi(meta['total_mv'])}（{meta['mv_class']}）、行业 {meta['industry']}。")

    hi = f"{q['high']:.2f}" if q else '今日高点'
    lo = f"{q['low']:.2f}" if q else '今日低点'
    L.append(f"【强势延续】放量站稳 {hi} 上方且板块资金续净流入 → 持仓续持，空仓只用 10-20% 试错仓参与，"
             f"止损放 {lo} 或 5 日线；换手 >15% 且放量滞涨先减一半。")
    L.append(f"【震荡整固】缩量横盘、不破 {lo} → 维持底仓，以 5/10 日线为生命线；"
             f"连续 3-5 日不涨（时间止损）则降仓换主线。")
    L.append(f"【走弱破位】放量跌破 {lo}，或催化证伪 / 板块转弱 / 锚定龙头负反馈 → "
             f"短线离场，等回踩 MA20/MA60 再评估；不补仓摊薄。")

    L.append("【分仓】试错 10-20% → 确认 +20-30% → 加仓 +20-30%；重仓 >70% 仅「极强势 + 大盘支持」同时成立才考虑。")
    L.append("【失效】" + "".join(f"（{i+1}）{r}；" for i, r in enumerate(kb.get('risk', [])[:3])) +
             "或板块资金持续净流出、锚定龙头负反馈。任一触发按走弱破位处理。")
    L.append(DISCLAIMER)
    return L


# ---------------- HTTP 服务 ----------------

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


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass

    def _send(self, body, ctype='application/json; charset=utf-8', code=200):
        data = body.encode('utf-8') if isinstance(body, str) else body
        self.send_response(code)
        self.send_header('Content-Type', ctype)
        self.send_header('Content-Length', str(len(data)))
        self.send_header('Access-Control-Allow-Origin', '*')
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):
        u = urllib.parse.urlparse(self.path)
        path = u.path
        qs = urllib.parse.parse_qs(u.query)
        if path in ('/', '/index.html'):
            self._serve_file(os.path.join(STATIC, 'index.html'), 'text/html; charset=utf-8')
        elif path.startswith('/static/'):
            fp = os.path.join(BASE, path.lstrip('/').replace('/', os.sep))
            self._serve_file(fp, 'text/css' if fp.endswith('.css') else 'application/javascript')
        elif path == '/api/recommend':
            self._send(self._recommend())
        elif path == '/api/suggest':
            kw = (qs.get('q', [''])[0]).strip()
            cands = suggest_candidates(kw) if kw else []
            self._send(json.dumps({'ok': True, 'candidates': cands,
                                   'names': [c['name'] for c in cands]},
                                  ensure_ascii=False))
        elif path == '/api/diagnose':
            raw = (qs.get('q', [''])[0] or qs.get('code', [''])[0]).strip()
            if not raw:
                self._send(json.dumps({'ok': False, 'msg': '请输入股票名称或 6 位 A 股代码'}, ensure_ascii=False))
                return
            self._send(json.dumps(build_diagnosis(raw), ensure_ascii=False))
        elif path == '/api/market':
            m = {}
            for sym in ['sh000001', 'sz399001', 'sz399006']:
                idx = sina_index(sym)
                if idx:
                    m[idx['name']] = idx
            self._send(json.dumps(m, ensure_ascii=False))
        elif path == '/api/knowledge':
            kf = os.path.join(ROOT, 'stock_diagnose', 'assets', 'knowledge.json')
            if os.path.exists(kf):
                self._serve_file(kf, 'application/json; charset=utf-8')
            else:
                self._send(knowledge_payload())
        elif path == '/api/pool':
            self._serve_file(POOL, 'application/json; charset=utf-8')
        elif path.startswith('/report/'):
            self._serve_report(path[len('/report/'):])
        else:
            self._send('not found', 'text/plain', 404)

    def _serve_file(self, fp, ctype):
        if not os.path.exists(fp):
            self._send('not found', 'text/plain', 404)
            return
        with open(fp, 'rb') as f:
            self._send(f.read(), ctype)

    REPORT_DIRS = {'close': ('收盘报告', '收盘简报'),
                   'policy': ('政策舆情报告', '政策舆情雷达'),
                   'recommend': ('个股推荐', '推荐池')}

    def _serve_report(self, kind):
        """供手机 app 用 WebView 拉取电脑端生成的完整 HTML 报告（取最新一份）。"""
        if kind not in self.REPORT_DIRS:
            self._send('未知报告类型', 'text/plain', 404)
            return
        subdir, prefix = self.REPORT_DIRS[kind]
        d = os.path.join(ROOT, subdir)
        if not os.path.isdir(d):
            self._send('报告目录不存在', 'text/plain', 404)
            return
        files = [f for f in os.listdir(d)
                 if f.startswith(prefix) and f.endswith('.html')]
        if not files:
            self._send('报告尚未生成', 'text/plain', 404)
            return
        files.sort(reverse=True)
        self._serve_file(os.path.join(d, files[0]), 'text/html; charset=utf-8')

    def _recommend(self):
        if not os.path.exists(POOL):
            return json.dumps({'ok': True, 'pool': None, 'msg': '推荐池尚未生成'}, ensure_ascii=False)
        try:
            with open(POOL, encoding='utf-8') as f:
                data = json.load(f)
            return json.dumps({'ok': True, 'pool': data}, ensure_ascii=False)
        except Exception as e:
            return json.dumps({'ok': False, 'msg': f'推荐池读取失败：{e}'}, ensure_ascii=False)


def main():
    port = int(os.environ.get("STOCK_PORT", 8765))
    srv = ThreadingHTTPServer(('0.0.0.0', port), Handler)
    print(f'玩转A股 · 个股推荐/诊断程序已启动： http://0.0.0.0:{port}（局域网访问 http://<本机IP>:{port}）')
    srv.serve_forever()


if __name__ == '__main__':
    main()
