# -*- coding: utf-8 -*-
"""从 推荐池.json 生成存档 HTML（静态单页，无 JS）"""
import json, io, os, html

BASE = r'E:\AA_Daily_A_Shares\个股推荐诊断'
OUT = r'E:\AA_Daily_A_Shares\个股推荐\推荐池-20261202.html'

with io.open(os.path.join(BASE, '推荐池.json'), encoding='utf-8') as f:
    P = json.load(f)

def e(s):
    return html.escape(str(s if s is not None else ''), quote=True)

def chg_cls(c):
    return 'down' if str(c).strip().startswith('-') else 'up'

CAT_CLS = {'1': 'c1', '2': 'c2', '3': 'c3', '4': 'c4'}

parts = []
parts.append('''<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>个股推荐池 · 2026年12月2日（周三）</title>
<style>
  :root{--bg:#f5f6f8;--card:#fff;--ink:#1f2937;--sub:#6b7280;--line:#e5e7eb;
        --up:#d43b3b;--down:#0a8f5b;--accent:#1a5fb4;--accent-bg:#eef4fb;}
  *{box-sizing:border-box;margin:0;padding:0}
  body{background:var(--bg);color:var(--ink);font-family:-apple-system,"PingFang SC","Microsoft YaHei",sans-serif;line-height:1.72;font-size:14px}
  .wrap{max-width:1080px;margin:0 auto;padding:16px 20px 60px}
  .topbar{display:flex;justify-content:space-between;align-items:flex-end;flex-wrap:wrap;gap:8px;padding:6px 0 14px}
  .brand{font-size:17px;font-weight:700}
  .brand small{font-weight:400;color:var(--sub);margin-left:8px;font-size:12.5px}
  .meta{font-size:12px;color:var(--sub);text-align:right}
  .lead{background:var(--accent-bg);border:1px solid #d6e4f5;border-radius:10px;padding:14px 16px;margin-bottom:16px}
  .lead .concl{font-size:15px;font-weight:600;line-height:1.8;margin-bottom:10px}
  .lead b{color:var(--accent)}
  .lead ol{margin:8px 0 0 20px}
  .lead li{margin-bottom:9px}
  .card{background:var(--card);border:1px solid var(--line);border-radius:12px;padding:18px 20px;margin-bottom:16px}
  .card h2{font-size:17px;margin-bottom:12px;padding-left:10px;border-left:4px solid var(--accent);color:#111}
  .card h3{font-size:15px;margin:14px 0 8px;color:#111}
  .up{color:var(--up);font-weight:600}
  .down{color:var(--down);font-weight:600}
  .muted{color:var(--sub);font-size:12.5px}
  table{width:100%;border-collapse:collapse;font-size:13px}
  th,td{padding:8px 10px;text-align:left;border-bottom:1px solid var(--line);vertical-align:top}
  th{background:#fafbfc;color:var(--sub);font-weight:600;white-space:nowrap}
  .cathead{display:flex;justify-content:space-between;align-items:baseline;flex-wrap:wrap;gap:8px;margin-bottom:4px}
  .cathead b{font-size:16px}
  .badge{display:inline-block;padding:2px 9px;border-radius:6px;font-size:12px;font-weight:600;color:#fff}
  .c1{background:#0a8f5b}.c2{background:#b06a00}.c3{background:#d43b3b}.c4{background:#1a5fb4}
  .item{border:1px solid var(--line);border-radius:10px;padding:14px 16px;margin-bottom:14px;background:#fff}
  .item h3{margin:0 0 8px;font-size:15px;color:#111;line-height:1.55}
  .item h3 .code{color:var(--sub);font-size:12.5px;font-weight:400;margin-left:4px}
  .item h3 .px{font-size:13px;margin-left:6px}
  .tag{display:inline-block;padding:1px 8px;border-radius:6px;font-size:12px;font-weight:600;background:#eef2f9;color:#1a5fb4;margin-bottom:8px}
  .kv{margin:6px 0;font-size:13px}
  .kv .k{color:var(--sub);font-weight:600;margin-right:6px}
  .src{font-size:11.5px;color:var(--sub);margin-top:8px;line-height:1.7}
  .note{font-size:12px;color:var(--sub);margin-top:8px}
  .warn{background:#fff8f0;border:1px solid #f3d9b5;border-radius:10px;padding:12px 14px;font-size:13px;line-height:1.85}
  .disclaimer{background:#fafbfc;border:1px solid var(--line);border-radius:10px;padding:14px 16px;font-size:12.5px;color:#4b5563;line-height:1.9}
  .foot{font-size:12px;color:var(--sub);border-top:1px solid var(--line);margin-top:24px;padding-top:16px;line-height:1.85}
</style>
</head>
<body>
<div class="wrap">
''')

parts.append(f'''  <div class="topbar">
    <div class="brand">个股推荐池<small>2026年12月2日 · 周三 · 数据截至 12-02 收盘</small></div>
    <div class="meta">更新时点：{e(P['updatedAt'])}（GMT+8）<br>共 4 类 / 12 只标的</div>
  </div>
''')

parts.append('''  <div class="lead">
    <div class="concl">一句话结论：今天最值得记的不是「算力又涨停了」，而是<b>资金在 12-02 已经开始读虚拟电厂那份文件，却仍然没读它最该读的那一段</b>——板块 +2.07%、主力净流入 9.18 亿，涨的是东方电子、协鑫能科这类弹性载体，而条款最硬、链条最短的国电南瑞反而 -0.57%。</div>
    <ol>
      <li><b>被忽略的预期差：</b>《虚拟电厂参与电力市场交易工作指引》里「同一聚合资源同一合同周期仅可签一家运营商」+「合理拉大电力现货限价范围」，不是补贴，是交易规则。前者把分散负荷变成「先签先得」的稀缺牌照，后者解开行业五年「有政策、没商业模式」的死结。12-01 板块 -1.02%、主力仅 +2.11 亿；12-02 已 +2.07%、+9.18 亿，但近 10 日主力仍净流出 10.61 亿——属事件驱动型入场，不是中期订单兑现。</li>
      <li><b>生物制造的路线筛子还没被读：</b>「非粮原料占比 &gt; 15%」「研发投入强度 5%」是硬考核，不是方向性表述。12-01 市场炒的是蔚蓝生物三连板这类标题受益，12-02 板块退潮（凯赛 -2.81%、川宁 -4.14%）。真正跑通百万吨级非粮精炼的圣泉集团、唯一越过 5% 研发红线的凯赛生物，都还在左侧。</li>
      <li><b>今日主线的链内分歧要尊重：</b>机构超大单买计算机 +56.68 亿 / 电子 +33.70 亿，游资大单买半导体设备 +13.48 亿，但游资在数字芯片设计 -10.48 亿、元件 -6.68 亿、PCB -5.72 亿反向流出。鳄鱼派明确「只做设备端（华工/深南/兴森），不碰整机（光模块）」。同时两融三日累计 +825 亿全堆算力，这是右侧标的必须写进失效条件的拥挤度风险。</li>
    </ol>
    <div class="muted" style="margin-top:10px">本期按用户要求做一次<b>手动补更（周三）</b>：按设计规范，类型 1 / 2 例行更新只在周日，类型 3 / 4 每次运行更新；本次四类一并更新，依据为今日《收盘简报》与《政策舆情雷达》。</div>
  </div>
''')

# 依据卡
b = P['basis']
parts.append(f'''  <div class="card">
    <h2>更新依据与数据口径</h2>
    <table>
      <tr><th style="width:130px">依据</th><th>内容</th></tr>
      <tr><td>今日收盘点评</td><td>{e(b['closeReport'])}</td></tr>
      <tr><td>政策舆论雷达</td><td>{e(b['policyRadar'])}</td></tr>
      <tr><td>行情时点</td><td>{e(b['quoteSource'])}</td></tr>
      <tr><td>外部检索</td><td>{e(b['research'])}</td></tr>
      <tr><td>更新类型</td><td>{e(b['note'])}</td></tr>
    </table>
    <div class="note">数据源降级说明：本会话无已连接的金融行情类 MCP，按路由降级为 domain_search 多源检索 + 官方文件/券商研报/公司公告核验，行情由新浪财经与 westock 提供；所有关键数据均标注来源与时点，二次转述数据标「需核实原文」。</div>
  </div>
''')

# 四类
for k in ['1', '2', '3', '4']:
    c = P['categories'][k]
    parts.append(f'''  <div class="card">
    <div class="cathead"><div><span class="badge {CAT_CLS[k]}">类型 {k}</span> <b>{e(c['label'])}</b></div>
    <span class="muted">更新于 {e(c['updatedAt'])} · {e(c['rule'])}</span></div>
    <div class="muted" style="margin-bottom:10px">定义：{e(c['definition'])}</div>
''')
    for s in c['stocks']:
        cls = chg_cls(s['chg'])
        parts.append(f'''    <div class="item">
      <h3>{e(s['name'])}<span class="code">（{e(s['code'])}）</span><span class="px {cls}">{e(s['price'])} 元 / {e(s['chg'])}</span></h3>
      <div class="tag">{e(s['tag'])}</div>
      <div class="kv"><span class="k">推荐理由</span>{e(s['logic'])}</div>
      <div class="kv"><span class="k">催化 / 验证信号</span>{e(s['catalyst'])}</div>
      <div class="kv"><span class="k">风险</span>{e(s['risk'])}</div>
      <div class="src">来源：{e(s['source'])}</div>
    </div>
''')
    parts.append('  </div>\n')

# 更新规则
parts.append('''  <div class="card">
    <h2>更新规则与类型边界</h2>
    <table>
      <tr><th>类型</th><th>例行更新</th><th>判断重心</th></tr>
      <tr><td>类型 1 错杀·左侧配置</td><td>仅每周日晚</td><td>不追求确定性，重点是资金尚未为「错杀 + 潜在预期」买单</td></tr>
      <tr><td>类型 2 预期未充分兑现</td><td>仅每周日晚</td><td>重点是不确定性——预期未结束、逻辑未完全明牌</td></tr>
      <tr><td>类型 3 右侧趋势启动</td><td>周一~周四 + 周日 21:30</td><td>政策/舆情/资金/消息共振，能走中长期主升即可，不要求上龙虎榜</td></tr>
      <tr><td>类型 4 短线高胜率</td><td>周一~周四 + 周日 21:30</td><td>更明确的确定性：短期情绪 / 资金轮动 / 政策导向 / 补涨超跌反弹</td></tr>
    </table>
    <div class="note">定时任务与《政策与预期舆情雷达》同步：周一~周四 + 周日 21:30，周五/周六不运行，法定节假日跳过。</div>
  </div>
''')

# 风险
parts.append('''  <div class="card">
    <h2>风险与合规提示</h2>
    <div class="warn">
      <b>1. 推荐池不是买卖指令。</b>文中标的仅用于定位产业环节与逻辑传导方向，不代表评级或目标价；所有「催化 / 验证信号」都是条件，不是已发生的事实。<br>
      <b>2. 政策兑现节奏分化。</b>虚拟电厂省级细则、生物制造集群名单、微短剧审核标准均尚未下发，短期属估值驱动，业绩兑现偏中长期；多数标的的相关业务营收占比仍是个位数。<br>
      <b>3. 拥挤度风险已显式标注。</b>12-02 缩量约 813 亿、主力净卖出，两融三日 +825 亿全堆算力；右侧类型（尤其类型 3）必须把「高标承接失败 + 杠杆平仓集中」写进失效条件。<br>
      <b>4. 口径分歧。</b>12-01 与 12-02 的板块涨跌与资金流方向不同（虚拟电厂 12-01 -1.02% / +2.11 亿，12-02 +2.07% / +9.18 亿），本文分别标注时点，未混用；近 10 日主力仍净流出 10.61 亿，已作为「事件驱动而非趋势」的证据。<br>
      <b>5. 传闻不作依据。</b>政策雷达中的传闻与机构预测（会议窗口、外资赤字率假设等）均未纳入本推荐池的判断链；全部标的的依据都来自已印发文件、已公告事项、公司财报或可核验的行情数据。<br>
      <b>6. 本报告仅覆盖经济政策与市场预期层面</b>，不涉及政治敏感内容。
    </div>
  </div>
''')

# 来源
srcs = ''.join(f'<li>{e(x)}</li>' for x in P['sources'])
parts.append(f'''  <div class="card">
    <h2>来源清单</h2>
    <ul style="padding-left:18px;font-size:13px;line-height:1.9">{srcs}</ul>
  </div>
''')

parts.append(f'''  <div class="card">
    <h2>免责声明</h2>
    <div class="disclaimer">{e(P['disclaimer'])}</div>
    <div class="foot">
      个股推荐池 · 2026 年 12 月 2 日（周三）· 数据截至 2026-12-02 收盘 · 更新时点 {e(P['updatedAt'])}（GMT+8）<br>
      生成依据：《A股收盘报告·2026-12-02》《政策与预期舆情雷达·2026-12-02》+ 外部多源检索（官方文件 / 券商研报 / 公司公告 / 行情接口）。<br>
      配套程序：个股推荐诊断/（推荐系统 + 诊断系统双模式本地网页版）。
    </div>
  </div>
</div>
</body>
</html>
''')

doc = ''.join(parts)
os.makedirs(os.path.dirname(OUT), exist_ok=True)
with io.open(OUT, 'w', encoding='utf-8') as f:
    f.write(doc)

# 标签闭合自检
import re
for tag in ['div', 'table', 'tr', 'td', 'th', 'h2', 'h3', 'ul', 'li', 'ol', 'span', 'b']:
    o = len(re.findall(r'<' + tag + r'[\s>]', doc))
    c = len(re.findall(r'</' + tag + r'>', doc))
    flag = 'OK' if o == c else 'MISMATCH'
    print(f'{tag:6s} open={o:4d} close={c:4d} {flag}')
print('bytes:', len(doc.encode('utf-8')), '->', OUT)
