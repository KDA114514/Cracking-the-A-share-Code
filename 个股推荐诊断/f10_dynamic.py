# -*- coding: utf-8 -*-
"""
动态个股画像模块（联网抓取，零第三方依赖）
================================================
解决「档案库外的个股只能做行业泛推、搜不到真实资料」的问题。

对未收录于 STOCK_KB 的个股，实时抓取东方财富 F10 公开接口：
  1) CompanySurvey       —— 公司简介 / 经营范围 / 行业 / 法人 / 董事长 / 员工数
  2) BusinessAnalysis    —— 主营构成（各业务收入占比 + 毛利率）+ 经营评述
  3) CoreConception      —— 所属板块 + 核心题材
  4) RPT_F10_FINANCE_MAINFINADATA —— 财务主指标（营收/净利/增速/毛利率/ROE/负债率/EPS/BPS）
  5) ShareholderResearch —— 十大股东 + 机构持仓汇总 + 股东户数/集中度

再把抓到的硬数据按 STOCK_KB 同构的字段组装成「个股级画像」，
并带当天磁盘缓存（同一天重复查询秒回）。任一接口失败均容错降级，不阻塞整体。
"""
import json, os, re, gzip, datetime, urllib.request, urllib.parse

UA = {
    'User-Agent': 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36',
    'Referer': 'https://emweb.securities.eastmoney.com/',
}

BASE = os.path.dirname(os.path.abspath(__file__))
CACHE_DIR = os.path.join(BASE, 'cache')
_TODAY = datetime.date.today().isoformat()


# ---------------- 基础工具 ----------------

def secucode_of(code):
    if code[0] == '6':
        return code + '.SH'
    if code[0] in ('4', '8', '9'):
        return code + '.BJ'
    return code + '.SZ'


def _emweb_json(url):
    """东财 emweb F10 接口，自动 gzip 解压。失败返回 {}"""
    try:
        req = urllib.request.Request(url, headers=UA)
        raw = urllib.request.urlopen(req, timeout=8).read()
        if raw[:2] == b'\x1f\x8b':
            raw = gzip.decompress(raw)
        return json.loads(raw.decode('utf-8', 'ignore'))
    except Exception:
        return {}


def _dc_json(report, code, ps=10, sort=''):
    """东财 datacenter 接口。失败返回 []"""
    secucode = secucode_of(code)
    filt = '(SECUCODE="%s")' % secucode
    url = ('https://datacenter.eastmoney.com/securities/api/data/v1/get?'
           'reportName=%s&columns=ALL&filter=%s&pageNumber=1&pageSize=%d&source=HSF10&client=PC'
           % (report, urllib.parse.quote(filt), ps))
    if sort:
        url += '&sortTypes=-1&sortColumns=%s' % sort
    try:
        req = urllib.request.Request(url, headers=UA)
        d = json.loads(urllib.request.urlopen(req, timeout=8).read().decode('utf-8', 'ignore'))
        r = d.get('result')
        if isinstance(r, dict):
            return r.get('data') or []
    except Exception:
        pass
    return []


# ---------------- F10 抓取 ----------------

def f10_survey(code):
    d = _emweb_json('https://emweb.securities.eastmoney.com/PC_HSF10/CompanySurvey/PageAjax?code=%s'
                    % secucode_of(code))
    jbzl = (d.get('jbzl') or [{}])[0]
    return {
        'org_name': jbzl.get('ORG_NAME'),
        'profile': (jbzl.get('ORG_PROFILE') or '').strip(),
        'scope': (jbzl.get('BUSINESS_SCOPE') or '').strip(),
        'industry': jbzl.get('EM2016') or '',
        'chairman': jbzl.get('CHAIRMAN') or '',
        'legal': jbzl.get('LEGAL_PERSON') or '',
        'emp_num': jbzl.get('EMP_NUM') or '',
        'list_date': jbzl.get('LISTING_DATE') or '',
    }


def f10_business(code):
    d = _emweb_json('https://emweb.securities.eastmoney.com/PC_HSF10/BusinessAnalysis/PageAjax?code=%s'
                    % secucode_of(code))
    zygcfx = d.get('zygcfx') or []
    jyps = (d.get('jyps') or [{}])[0]
    review = (jyps.get('BUSINESS_REVIEW') or '').strip()
    items = []
    if zygcfx:
        dates = [z.get('REPORT_DATE') for z in zygcfx if z.get('REPORT_DATE')]
        latest = max(dates) if dates else None
        cur = [z for z in zygcfx if z.get('REPORT_DATE') == latest] if latest else zygcfx
        # 只取「按产品/业务」分类（MAINOP_TYPE=='2'），排除行业大类('1')与地区('3')
        biz = [z for z in cur if str(z.get('MAINOP_TYPE')) == '2'] or \
              [z for z in cur if str(z.get('MAINOP_TYPE')) == '1'] or cur
        seen = {}
        for z in biz:
            n = z.get('ITEM_NAME')
            if n and n not in seen:
                seen[n] = z
        for z in sorted(seen.values(), key=lambda x: -(x.get('MBI_RATIO') or 0))[:5]:
            items.append({
                'name': z.get('ITEM_NAME'),
                'ratio': z.get('MBI_RATIO'),
                'gpm': z.get('GROSS_RPOFIT_RATIO'),
            })
    return {'items': items, 'review': review}


def f10_concept(code):
    d = _emweb_json('https://emweb.securities.eastmoney.com/PC_HSF10/CoreConception/PageAjax?code=%s'
                    % secucode_of(code))
    boards = [x.get('BOARD_NAME') for x in (d.get('ssbk') or []) if x.get('BOARD_NAME')]
    topics = [x.get('KEYWORD') for x in (d.get('hxtc') or [])
              if x.get('KEYWORD') and x.get('KEYWORD') != '经营范围']
    return {'boards': boards, 'topics': topics}


def f10_finance(code):
    data = _dc_json('RPT_F10_FINANCE_MAINFINADATA', code, 2, 'REPORT_DATE')
    if not data:
        return {}
    r = data[0]

    def g(k):
        return r.get(k)

    return {
        'report_date': g('REPORT_DATE_NAME'),
        'revenue': g('TOTALOPERATEREVE'),
        'net_profit': g('PARENTNETPROFIT'),
        'rev_yoy': g('TOTALOPERATEREVETZ'),
        'np_yoy': g('PARENTNETPROFITTZ'),
        'gpm': g('XSMLL'),
        'npm': g('XSJLL'),
        'roe': g('ROEJQ'),
        'debt_ratio': g('ZCFZL'),
        'roa': g('ZZCJLL'),
        'eps': g('EPSJB'),
        'bps': g('BPS'),
    }


def f10_shareholder(code):
    """十大股东 + 机构持仓 + 股东集中度（一次抓取）"""
    d = _emweb_json('https://emweb.securities.eastmoney.com/PC_HSF10/ShareholderResearch/PageAjax?code=%s'
                    % secucode_of(code))
    sdgd = d.get('sdgd') or []
    holders = []
    for r in sdgd:
        nm = r.get('HOLDER_NAME') or ''
        if '香港中央结算' in nm or 'HKSCC' in nm.upper():  # H 股托管 / 陆股通通道，非真实法人股东
            continue
        holders.append({
            'name': nm,
            'ratio': r.get('HOLD_NUM_RATIO'),       # 已是百分数
            'rank': r.get('HOLDER_RANK'),
            'change': r.get('CHANGE_RATIO'),
        })
        if len(holders) >= 5:
            break
    jgcc = d.get('jgcc') or []
    org = next((r for r in jgcc if r.get('ORG_TYPE') == '00'), None)
    gdrs = (d.get('gdrs') or [{}])[0]
    return {
        'holders': holders,
        'org_num': org.get('TOTAL_ORG_NUM') if org else None,
        'org_ratio': org.get('TOTAL_SHARES_RATIO') if org else None,
        'holder_num': gdrs.get('HOLDER_TOTAL_NUM'),
        'focus': gdrs.get('HOLD_FOCUS'),
    }


# ---------------- 格式化 ----------------

def _yi(v):
    """元 → 亿字符串"""
    try:
        return '%.1f亿' % (float(v) / 1e8)
    except Exception:
        return '—'


def _pct(v):
    """已为百分数的数值 → 百分比字符串"""
    try:
        return '%.2f%%' % float(v)
    except Exception:
        return '—'


def _ratio(v):
    """0~1 占比小数 → 百分比字符串"""
    try:
        return '%.2f%%' % (float(v) * 100)
    except Exception:
        return '—'


def _short(s, n=12):
    s = s or ''
    return s if len(s) <= n else s[:n] + '…'


def _mv_class(mv):
    if mv is None:
        return '未知市值'
    if mv >= 1000e8:
        return '大盘股'
    if mv >= 200e8:
        return '中盘股'
    if mv >= 50e8:
        return '中小盘'
    return '小盘股'


def _pe_level(pe):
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


def _index_link(mv):
    if mv is None:
        return '市值口径未获取，指数归属无法判断'
    if mv >= 1000e8:
        return '沪深300 / 上证50 等大盘权重指数成分（市值口径）'
    if mv >= 200e8:
        return '中证500 / 沪深300 交界，机构与量化均可能参与'
    if mv >= 50e8:
        return '中证1000 / 中证500 等中小盘指数成分'
    return '小盘，指数容量有限，走势与中证1000 / 题材板块高度相关'


# ---------------- 行业锚定龙头映射 ----------------

LEADER_MAP = [
    ('银行', '银行板块看招商银行 / 工商银行为锚，股份行弹性看宁波银行 / 平安银行'),
    ('白酒', '白酒看贵州茅台 / 五粮液，次高端看山西汾酒 / 泸州老窖'),
    ('证券', '券商看中信证券 / 东方财富，弹性看同花顺 / 指南针'),
    ('保险', '看中国平安 / 中国人寿'),
    ('半导体', '看中芯国际 / 北方华创，封测看长电科技 / 通富微电'),
    ('光伏', '看隆基绿能 / 阳光电源，逆变器看德业股份'),
    ('电池', '看宁德时代 / 亿纬锂能'),
    ('医药', '创新药看恒瑞医药 / 百济神州，CXO 看药明康德'),
    ('汽车', '看比亚迪 / 长城汽车，零部件看拓普集团'),
    ('通信', '看中兴通讯 / 中际旭创（光模块）'),
    ('软件', '看金山办公 / 科大讯飞'),
    ('计算机', '看科大讯飞 / 中科曙光'),
    ('电力', '看长江电力 / 华能国际，绿电看三峡能源'),
    ('军工', '看中航沈飞 / 中航光电'),
    ('食品', '看伊利股份 / 海天味业'),
    ('家电', '看美的集团 / 格力电器'),
    ('地产', '看保利发展 / 招商蛇口'),
    ('有色', '看紫金矿业 / 洛阳钼业'),
    ('煤炭', '看中国神华 / 陕西煤业'),
    ('钢铁', '看宝钢股份'),
    ('化工', '看万华化学'),
    ('机械', '看三一重工 / 恒立液压'),
    ('电子', '看立讯精密 / 韦尔股份'),
    ('传媒', '看分众传媒 / 芒果超媒'),
    ('农业', '看牧原股份 / 海大集团'),
    ('航空', '看中国国航 / 春秋航空'),
    ('航运', '看中远海控'),
    ('石油', '看中国石油 / 中国海油'),
    ('建筑', '看中国建筑 / 中国交建'),
    ('建材', '看海螺水泥 / 东方雨虹'),
    ('环保', '看瀚蓝环境 / 伟明环保'),
    ('纺织', '看华利集团 / 申洲国际'),
    ('零售', '看永辉超市 / 王府井'),
]


def _leader_of(industry):
    for k, v in LEADER_MAP:
        if k in industry:
            return v
    return ''


# ---------------- 组装 ----------------

def _classify_tag(meta, f, ind):
    pe = meta.get('pe')
    pb = meta.get('pb')
    mv = meta.get('total_mv')
    roe = f.get('roe')
    np_yoy = f.get('np_yoy')
    rev_yoy = f.get('rev_yoy')
    defensive = any(k in ind for k in ['银行', '保险', '证券', '公用', '电力', '高速',
                                       '港口', '煤炭', '钢铁', '石油', '石化', '建筑'])
    if pe is not None and pe <= 0:
        return '困境反转 / 题材驱动（当前亏损或微利）'
    if np_yoy is not None and np_yoy >= 30:
        return '高增长 / 预期驱动'
    if roe is not None and roe >= 15 and np_yoy is not None and np_yoy >= 0:
        return '稳定 / 高ROE / 机构重仓'
    if defensive and pb is not None and pb < 1.5:
        return '低估值 / 高股息 / 防御型'
    if np_yoy is not None and np_yoy >= 30:
        return '高增长 / 预期驱动'
    if np_yoy is not None and np_yoy >= 10 and rev_yoy is not None and rev_yoy >= 0:
        return '稳健成长 / 机构关注'
    if mv is not None and mv < 100e8:
        return '小盘 / 弹性驱动（题材属性）'
    return '弹性驱动 / 逻辑半明牌'


def _strategy_of(tag):
    if '稳定' in tag or '防御' in tag or '高股息' in tag:
        return ('以估值安全边际与股息率为锚的左侧低吸为主：回调至关键均线 / 前平台分批，'
                '放量突破前不追高；作为底仓型配置，用时间换空间的思路，'
                '不因单日涨跌频繁换手。')
    if '高增长' in tag or '预期驱动' in tag:
        return ('右侧趋势确认后参与，业绩验证窗口（财报 / 订单 / 政策落地）前控制仓位，'
                '逻辑证伪或增速不及预期即离场，不恋战、不补仓摊薄。')
    if '小盘' in tag or '题材' in tag or '困境' in tag:
        return ('严格止损、快进快出的题材博弈思路：只做有催化、有量能的阶段，'
                '题材退潮 / 放量滞涨立即离场，不把短线票当长线拿。')
    return ('右侧信号确认前控制仓位：逻辑明牌型波段低吸、题材弹性型严格止损，'
            '以量价与板块资金确认方向，不以单日涨跌定多空。')


def build_dynamic_kb(code, name, industry, meta=None):
    """组装个股级画像。成功返回 (kb_dict, True)，失败返回 (None, False)。"""
    meta = meta or {}

    cached = _cache_get(code)
    if cached:
        return cached, True

    s = f10_survey(code)
    b = f10_business(code)
    c = f10_concept(code)
    f = f10_finance(code)
    sh = f10_shareholder(code)

    if not (s.get('profile') or s.get('scope') or b.get('items') or f):
        return None, False

    ind = s.get('industry') or industry or ''
    ind_short = ind.split('-')[-1] if ind else ''

    # 财务格式化（同比/毛利率/ROE/负债率已是百分数，用 _pct）
    rev = _yi(f.get('revenue'))
    np_ = _yi(f.get('net_profit'))
    rev_yoy = _pct(f.get('rev_yoy'))
    np_yoy = _pct(f.get('np_yoy'))
    gpm = _pct(f.get('gpm'))
    npm = _pct(f.get('npm'))
    roe = _pct(f.get('roe'))
    debt = _pct(f.get('debt_ratio'))
    report = f.get('report_date') or '最新报告期'

    # 主营构成（ratio/gpm 是 0~1 小数，用 _ratio）
    items = b.get('items') or []
    top_items = items[:3]
    item_str = '、'.join('%s（占比%s）' % (it['name'], _ratio(it['ratio']))
                         for it in top_items if it.get('name')) or '未获取主营构成'

    # 简介提炼（前 1-2 句）
    intro = ''
    if s.get('profile'):
        prof = re.sub(r'\s+', '', s['profile'])
        parts = [p for p in re.split(r'[。；]', prof) if p][:2]
        intro = '。'.join(parts)

    # 题材（去重 + 过滤与行业同名的泛词）
    boards = (c.get('boards') or [])[:6]
    ind_segs = [x for x in ind.split('-') if x]
    topics = []
    for t in (c.get('topics') or []):
        if t in ('经营范围',) or t in ind_segs:
            continue
        if t not in topics:
            topics.append(t)
    topics = topics[:6]

    # 股东
    holders = sh.get('holders') or []
    anchor_holders = holders[:3]

    tag = _classify_tag(meta, f, ind)

    # ---- 一句话本质 ----
    one_liner = ''
    if intro:
        one_liner += intro + '。'
    if items:
        one_liner += '收入结构：%s。' % item_str
    if f:
        one_liner += '%s营收%s（同比%s）、归母净利%s（同比%s）' % (report, rev, rev_yoy, np_, np_yoy)
        if f.get('roe') is not None:
            one_liner += '、加权ROE %s' % roe
        one_liner += '。'
    one_liner = one_liner or '公司基本面数据未获取，以下仅基于行情与行业口径。'

    # ---- 产业链位置 ----
    chain = '%s · 主营构成：%s。' % (ind or '行业未获取', item_str)
    if ind_short and items:
        chain += '从收入结构看，其产业链位置与盈利重心在「%s」。' % (' + '.join(
            it['name'] for it in top_items[:2] if it.get('name')))

    # ---- 利润空间 ----
    profit_parts = []
    if f.get('gpm') is not None:
        profit_parts.append('销售毛利率 %s' % gpm)
    if f.get('npm') is not None:
        profit_parts.append('销售净利率 %s' % npm)
    if f.get('roe') is not None:
        profit_parts.append('加权ROE %s（%s累计）' % (roe, report))
    if items and items[0].get('gpm') is not None:
        profit_parts.append('第一大主营「%s」毛利率 %s' % (items[0]['name'], _ratio(items[0]['gpm'])))
    profit = '；'.join(profit_parts) or '财务指标未获取。'

    # ---- 想象力 ----
    imag_parts = []
    if topics:
        imag_parts.append('题材标签：%s' % '、'.join(topics))
    if f.get('rev_yoy') is not None and f.get('np_yoy') is not None:
        imag_parts.append('增长：营收同比%s、净利同比%s' % (rev_yoy, np_yoy))
    imagination = '；'.join(imag_parts) or '题材与增长信号未获取。'

    # ---- 客户 / 股东绑定 ----
    if anchor_holders:
        ah = '、'.join('%s（持股%s）' % (_short(x['name']), _pct(x['ratio'])) for x in anchor_holders)
        anchor = '前十大股东中：%s。' % ah
    else:
        anchor = '十大股东数据未获取，客户与股东绑定关系需以公司公告为准。'

    # ---- 股价驱动链条 ----
    drivers = []
    if topics:
        drivers.append('题材驱动：%s' % '、'.join(topics))
    if f.get('np_yoy') is not None or f.get('rev_yoy') is not None:
        drivers.append('业绩驱动：%s营收同比%s、归母净利同比%s' % (report, rev_yoy, np_yoy))
    if b.get('review'):
        rv = re.sub(r'\s+', '', b['review'])
        drivers.append('经营驱动：%s' % rv[:60] + ('…' if len(rv) > 60 else ''))
    if not drivers:
        drivers.append('驱动信号未获取，需以公告 / 题材事件进一步验证')

    # ---- 逻辑明牌度 ----
    if items:
        top_ratio = items[0].get('ratio') or 0
        if top_ratio >= 0.5:
            bright = '主营高度集中（第一大业务占比%s），逻辑相对明牌' % _ratio(top_ratio)
        elif top_ratio >= 0.3:
            bright = '主营较集中（第一大业务占比%s），明牌度中等' % _ratio(top_ratio)
        else:
            bright = '主营分散，明牌度较低、想象与验证并存'
    else:
        bright = '主营构成未获取，明牌度无法判断'

    # ---- 弹性 ----
    el_parts = []
    mv = meta.get('total_mv')
    if mv is not None:
        el_parts.append('总市值%s（%s）' % (_yi(mv), _mv_class(mv)))
    if meta.get('turnover') is not None:
        el_parts.append('换手%.2f%%' % meta['turnover'])
    if meta.get('amp') is not None:
        el_parts.append('振幅%.2f%%' % meta['amp'])
    elasticity = '；'.join(el_parts) if el_parts else '弹性数据未获取。'
    if mv is not None and mv >= 1000e8:
        elasticity += '。大盘权重属性，弹性天然弱于同题材小盘票。'

    # ---- 指数关联 ----
    index_link = _index_link(mv)

    # ---- 资金参与方式 ----
    turn = meta.get('turnover')
    org_num = sh.get('org_num')
    org_ratio = sh.get('org_ratio')
    if turn is not None and turn >= 5:
        capital = '换手率%.2f%% 偏高，叠加题材属性，游资 / 量化参与概率高' % turn
    elif org_num is not None and org_ratio is not None:
        capital = '机构持仓 %d 家、合计持股 %.2f%%，机构定价权较高' % (org_num, org_ratio)
    elif mv is not None and mv >= 1000e8:
        capital = '大盘权重（总市值%s），机构定价为主，北向 / 公募参与度高' % _yi(mv)
    else:
        capital = '资金结构需结合龙虎榜与机构持仓进一步确认'
    if sh.get('focus'):
        capital += '；股东户数口径 %s' % sh['focus']

    # ---- 板块内位置 / 锚定谁 ----
    peer = '所属板块：%s。' % ('、'.join(boards) if boards else ind_short or '未获取')
    leader = _leader_of(ind)
    if leader:
        peer += '板块内锚定：%s。' % leader

    # ---- 估值与位置 ----
    pe = meta.get('pe')
    pb = meta.get('pb')
    pos_parts = []
    if pe is not None:
        pos_parts.append('PE-TTM %.2f（%s水位）' % (pe, _pe_level(pe)) if pe > 0
                         else '当前亏损（PE 为负）')
    if pb is not None:
        pos_parts.append('PB %.2f%s' % (pb, '（破净）' if pb < 1 else ''))
    if f:
        pos_parts.append('%s：营收%s（同比%s）、归母净利%s（同比%s）' % (report, rev, rev_yoy, np_, np_yoy))
    position = '；'.join(pos_parts) or '估值数据未获取。'

    # ---- 风险 ----
    risks = []
    if f.get('debt_ratio') is not None and f['debt_ratio'] > 80 and not any(
            k in ind for k in ['银行', '保险', '证券', '地产']):
        risks.append('资产负债率%s，杠杆偏高（对非金融行业需警惕）' % debt)
    if f.get('np_yoy') is not None and f['np_yoy'] < 0:
        risks.append('%s归母净利同比%s，增长失速' % (report, np_yoy))
    if f.get('rev_yoy') is not None and f.get('np_yoy') is not None \
            and f['rev_yoy'] > 0 > f['np_yoy']:
        risks.append('增收不增利（营收增长但净利下滑），盈利质量需关注')
    if pe is not None and pe <= 0:
        risks.append('当前亏损，估值无法用 PE 衡量，风险收益比依赖题材催化')
    if not risks:
        risks.append('暂未从公开财务指标识别到明显财务风险，但仍需结合公告 / 减持 / 订单进一步验证')
    risks.append('动态抓取口径可能与该股实际业务结构存在偏差，关键结论请以公告 / 年报为准')

    # ---- 来源 ----
    sources = [
        '东方财富 F10：公司资料 / 主营构成 / 核心题材 / 财务主指标 / 十大股东（联网动态抓取，时点 %s）' % _TODAY,
        '财务数据报告期：%s（数据来源：东财 F10 主要财务指标接口）' % report,
        '实时行情：新浪财经 / 东方财富 / 腾讯行情（见数据时点）',
    ]

    kb = {
        'name': name or s.get('org_name') or code,
        'tag': tag + '（联网动态画像）',
        'one_liner': one_liner,
        'chain': chain,
        'profit': profit,
        'imagination': imagination,
        'rigid': any(k in ind for k in ['银行', '公用', '电力', '食品', '医药', '高速']),
        'anchor': anchor,
        'driver': drivers,
        'bright': bright,
        'elasticity': elasticity,
        'index_link': index_link,
        'capital': capital,
        'peer': peer,
        'position': position,
        'strategy': _strategy_of(tag),
        'risk': risks,
        'sources': sources,
    }
    _cache_put(code, kb)
    return kb, True


# ---------------- 磁盘缓存（当天有效） ----------------

def _cache_get(code):
    try:
        fp = os.path.join(CACHE_DIR, code + '.json')
        if os.path.exists(fp):
            with open(fp, encoding='utf-8') as f:
                d = json.load(f)
            if d.get('date') == _TODAY:
                return d.get('kb')
    except Exception:
        pass
    return None


def _cache_put(code, kb):
    try:
        os.makedirs(CACHE_DIR, exist_ok=True)
        fp = os.path.join(CACHE_DIR, code + '.json')
        with open(fp, 'w', encoding='utf-8') as f:
            json.dump({'date': _TODAY, 'kb': kb}, f, ensure_ascii=False)
    except Exception:
        pass
