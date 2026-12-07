import '../knowledge/knowledge_store.dart';
import '../services/f10_service.dart';
import 'format.dart';

/// 档案装配：本地个股档案 → 联网动态画像 → 行业口径兜底。

String classifyTag(Map<String, dynamic> meta, Map<String, dynamic> f, String ind) {
  final pe = meta['pe'] as double?;
  final pb = meta['pb'] as double?;
  final mv = meta['total_mv'] as double?;
  final roe = f['roe'] as num?;
  final npYoy = f['np_yoy'] as num?;
  final revYoy = f['rev_yoy'] as num?;
  final defensive = ['银行', '保险', '证券', '公用', '电力', '高速', '港口', '煤炭', '钢铁', '石油', '石化', '建筑']
      .any((k) => ind.contains(k));

  if (pe != null && pe <= 0) return '困境反转 / 题材驱动（当前亏损或微利）';
  if (npYoy != null && npYoy >= 30) return '高增长 / 预期驱动';
  if (roe != null && roe >= 15 && npYoy != null && npYoy >= 0) return '稳定 / 高ROE / 机构重仓';
  if (defensive && pb != null && pb < 1.5) return '低估值 / 高股息 / 防御型';
  if (npYoy != null && npYoy >= 10 && revYoy != null && revYoy >= 0) return '稳健成长 / 机构关注';
  if (mv != null && mv < 100e8) return '小盘 / 弹性驱动（题材属性）';
  return '弹性驱动 / 逻辑半明牌';
}

String strategyOf(String tag) {
  if (tag.contains('稳定') || tag.contains('防御') || tag.contains('高股息')) {
    return '以估值安全边际与股息率为锚的左侧低吸为主：回调至关键均线/前平台分批，放量突破前不追高；作为底仓型配置，用时间换空间，不因单日涨跌频繁换手。';
  }
  if (tag.contains('高增长') || tag.contains('预期驱动')) {
    return '右侧趋势确认后参与，业绩验证窗口（财报/订单/政策落地）前控制仓位，逻辑证伪或增速不及预期即离场，不恋战、不补仓摊薄。';
  }
  if (tag.contains('小盘') || tag.contains('题材') || tag.contains('困境')) {
    return '严格止损、快进快出的题材博弈思路：只做有催化、有量能的阶段，题材退潮/放量滞涨立即离场，不把短线票当长线拿。';
  }
  return '右侧信号确认前控制仓位：逻辑明牌型波段低吸、题材弹性型严格止损，以量价与板块资金确认方向。';
}

Map<String, dynamic> fallbackKb(String code, String name, String industry) {
  final prof = KnowledgeStore.sectorProfile(industry);
  final rigid = prof['rigid'] == true;
  final tag = rigid ? '稳定 / 刚需 / 逻辑相对明牌' : '弹性驱动 / 逻辑半明牌';
  return {
    'name': name.isNotEmpty ? name : code,
    'tag': '$tag（行业口径推演）',
    'one_liner': '该股暂无个股级资料，以下按「$industry」的行业共性推演，不代入客户/股东/订单细节。',
    'chain': '$industry · ${prof['position']}。${prof['feature']}。',
    'profit': '利润空间${prof['profit']}、稳定性${prof['stability']}。',
    'imagination': '想象力${prof['imagination']}。',
    'anchor': '未获取该公司的客户与股东信息。',
    'driver': ['行业层面：${prof['feature']}', '个股层面：需以公告/财报验证'],
    'bright': '无法判断（缺少个股级资料）。',
    'elasticity': '按行业口径：${prof['feature']}。',
    'index_link': '跟随 $industry 所属板块 beta。',
    'capital': '未获取资金结构。',
    'peer': '未获取板块内可比公司。',
    'position': '见实时行情快照。',
    'strategy': '右侧信号确认前控制仓位，不以单日涨跌定方向。',
    'risk': ['个股级资料缺失', '行业口径可能与该股实际业务结构不符'],
    'sources': ['行业产业链知识库（口径截至 ${KnowledgeStore.asof}）'],
  };
}

Future<Map<String, dynamic>?> buildDynamicKb(
    String code, String name, String industry, Map<String, dynamic> meta) async {
  // 5 个 F10 接口互不依赖，并发请求（原来串行约 1 秒，现在约 200ms）
  final rs = await Future.wait([
    F10Service.survey(code),
    F10Service.business(code),
    F10Service.concept(code),
    F10Service.finance(code),
    F10Service.shareholder(code),
  ]);
  final s = rs[0];
  final b = rs[1];
  final c = rs[2];
  final f = rs[3];
  final sh = rs[4];

  final hasData = (s['profile']?.toString().isNotEmpty ?? false) ||
      (s['scope']?.toString().isNotEmpty ?? false) ||
      (b['items'] as List?)?.isNotEmpty == true ||
      f.isNotEmpty;
  if (!hasData) return null;

  final ind = (s['industry']?.toString().isNotEmpty ?? false)
      ? s['industry'].toString()
      : industry;
  final indShort = ind.contains('-') ? ind.split('-').last : ind;

  final report = f['report_date']?.toString() ?? '最新报告期';
  final rev = yi(f['revenue']);
  final np = yi(f['net_profit']);
  final revYoy = pct(f['rev_yoy']);
  final npYoy = pct(f['np_yoy']);
  final gpm = pct(f['gpm']);
  final npm = pct(f['npm']);
  final roe = pct(f['roe']);
  final debt = pct(f['debt_ratio']);

  final items = ((b['items'] as List?) ?? [])
      .map((e) => Map<String, dynamic>.from(e as Map))
      .toList();
  final topItems = items.take(3).toList();
  final itemStr = topItems.map((it) => '${it['name']}（占比${ratio(it['ratio'])}）').join('、');

  // 简介提炼
  var intro = '';
  final profile = s['profile']?.toString() ?? '';
  if (profile.isNotEmpty) {
    final prof = profile.replaceAll(RegExp(r'\s+'), '');
    final parts = prof.split(RegExp(r'[。；]')).where((p) => p.isNotEmpty).take(2).toList();
    intro = parts.join('。');
  }

  // 题材去重 + 过滤
  final boards = (c['boards'] as List?)?.cast<String>().take(6).toList() ?? [];
  final indSegs = ind.split('-').where((x) => x.isNotEmpty).toList();
  final topics = <String>[];
  for (final t in (c['topics'] as List?)?.cast<String>() ?? []) {
    if (t == '经营范围' || indSegs.contains(t)) continue;
    if (!topics.contains(t)) topics.add(t);
    if (topics.length >= 6) break;
  }

  final holders = ((sh['holders'] as List?) ?? [])
      .map((e) => Map<String, dynamic>.from(e as Map))
      .toList();
  final anchorHolders = holders.take(3).toList();

  final tag = classifyTag(meta, f, ind);

  // 一句话本质
  var oneLiner = '';
  if (intro.isNotEmpty) oneLiner += '$intro。';
  if (items.isNotEmpty) oneLiner += '收入结构：${itemStr.isEmpty ? '未获取主营构成' : itemStr}。';
  if (f.isNotEmpty) {
    oneLiner += '$report营收$rev（同比$revYoy）、归母净利$np（同比$npYoy）';
    if (f['roe'] != null) oneLiner += '、加权ROE $roe';
    oneLiner += '。';
  }
  if (oneLiner.isEmpty) oneLiner = '公司基本面数据未获取，以下仅基于行情与行业口径。';

  // 产业链
  var chain = '${ind.isEmpty ? '行业未获取' : ind} · 主营构成：${itemStr.isEmpty ? '未获取主营构成' : itemStr}。';
  if (indShort.isNotEmpty && items.isNotEmpty) {
    final names = topItems.take(2).map((it) => it['name']).join(' + ');
    chain += '从收入结构看，其产业链位置与盈利重心在「$names」。';
  }

  // 利润空间
  final profitParts = <String>[];
  if (f['gpm'] != null) profitParts.add('销售毛利率 $gpm');
  if (f['npm'] != null) profitParts.add('销售净利率 $npm');
  if (f['roe'] != null) profitParts.add('加权ROE $roe（$report累计）');
  if (items.isNotEmpty && items.first['gpm'] != null) {
    profitParts.add('第一大主营「${items.first['name']}」毛利率 ${ratio(items.first['gpm'])}');
  }

  // 想象力
  final imagParts = <String>[];
  if (topics.isNotEmpty) imagParts.add('题材标签：${topics.join('、')}');
  if (f['rev_yoy'] != null && f['np_yoy'] != null) {
    imagParts.add('增长：营收同比$revYoy、净利同比$npYoy');
  }

  // 股东
  var anchor = '十大股东数据未获取。';
  if (anchorHolders.isNotEmpty) {
    anchor = '前十大股东中：' +
        anchorHolders.map((x) => '${shortText(x['name'].toString())}（持股${pct(x['ratio'])}）').join('、') +
        '。';
  }

  // 驱动
  final drivers = <String>[];
  if (topics.isNotEmpty) drivers.add('题材驱动：${topics.join('、')}');
  if (f['np_yoy'] != null || f['rev_yoy'] != null) {
    drivers.add('业绩驱动：$report营收同比$revYoy、归母净利同比$npYoy');
  }
  final review = b['review']?.toString() ?? '';
  if (review.isNotEmpty) {
    final rv = review.replaceAll(RegExp(r'\s+'), '');
    drivers.add('经营驱动：${rv.length > 60 ? '${rv.substring(0, 60)}…' : rv}');
  }
  if (drivers.isEmpty) drivers.add('驱动信号未获取，需以公告/题材事件进一步验证');

  // 明牌度
  var bright = '主营构成未获取，明牌度无法判断';
  if (items.isNotEmpty) {
    final topRatio = items.first['ratio'] as num? ?? 0;
    if (topRatio >= 0.5) {
      bright = '主营高度集中（第一大业务占比${ratio(topRatio)}），逻辑相对明牌';
    } else if (topRatio >= 0.3) {
      bright = '主营较集中（第一大业务占比${ratio(topRatio)}），明牌度中等';
    } else {
      bright = '主营分散，明牌度较低、想象与验证并存';
    }
  }

  // 弹性
  final mv = meta['total_mv'] as double?;
  final elParts = <String>[];
  if (mv != null) elParts.add('总市值${yi(mv)}（${mvClass(mv)}）');
  if (meta['turnover'] != null) elParts.add('换手${(meta['turnover'] as num).toStringAsFixed(2)}%');
  if (meta['amp'] != null) elParts.add('振幅${(meta['amp'] as num).toStringAsFixed(2)}%');
  var elasticity = elParts.isNotEmpty ? elParts.join('；') : '弹性数据未获取。';
  if (mv != null && mv >= 1000e8) elasticity += '。大盘权重属性，弹性天然弱于同题材小盘票。';

  // 资金参与
  final turn = meta['turnover'] as double?;
  final orgNum = sh['org_num'];
  final orgRatio = sh['org_ratio'];
  var capital = '资金结构需结合龙虎榜与机构持仓进一步确认';
  if (turn != null && turn >= 5) {
    capital = '换手率${turn.toStringAsFixed(2)}% 偏高，叠加题材属性，游资/量化参与概率高';
  } else if (orgNum != null && orgRatio != null) {
    capital = '机构持仓 $orgNum 家、合计持股 ${pct(orgRatio)}，机构定价权较高';
  } else if (mv != null && mv >= 1000e8) {
    capital = '大盘权重（总市值${yi(mv)}），机构定价为主，北向/公募参与度高';
  }
  if (sh['focus'] != null) capital += '；股东户数口径 ${sh['focus']}';

  // 板块位置
  var peer = '所属板块：${boards.isNotEmpty ? boards.join('、') : (indShort.isNotEmpty ? indShort : '未获取')}。';
  final leader = KnowledgeStore.leaderOf(ind);
  if (leader.isNotEmpty) peer += '板块内锚定：$leader。';

  // 估值位置
  final pe = meta['pe'] as double?;
  final pb = meta['pb'] as double?;
  final posParts = <String>[];
  if (pe != null) {
    posParts.add(pe > 0 ? 'PE-TTM ${pe.toStringAsFixed(2)}（${peLevel(pe)}水位）' : '当前亏损（PE 为负）');
  }
  if (pb != null) posParts.add('PB ${pb.toStringAsFixed(2)}${pb < 1 ? '（破净）' : ''}');
  if (f.isNotEmpty) {
    posParts.add('$report：营收$rev（同比$revYoy）、归母净利$np（同比$npYoy）');
  }

  // 风险
  final risks = <String>[];
  final debtN = f['debt_ratio'] as num?;
  final npYoyN = f['np_yoy'] as num?;
  final revYoyN = f['rev_yoy'] as num?;
  final isFin = ['银行', '保险', '证券', '地产'].any((k) => ind.contains(k));
  if (debtN != null && debtN > 80 && !isFin) {
    risks.add('资产负债率$debt，杠杆偏高（对非金融行业需警惕）');
  }
  if (npYoyN != null && npYoyN < 0) risks.add('$report归母净利同比$npYoy，增长失速');
  if (revYoyN != null && npYoyN != null && revYoyN > 0 && npYoyN < 0) {
    risks.add('增收不增利（营收增长但净利下滑），盈利质量需关注');
  }
  if (pe != null && pe <= 0) risks.add('当前亏损，估值无法用 PE 衡量，风险收益比依赖题材催化');
  if (risks.isEmpty) risks.add('暂未从公开财务指标识别到明显财务风险，但仍需结合公告/减持/订单进一步验证');
  risks.add('动态抓取口径可能与该股实际业务结构存在偏差，关键结论请以公告/年报为准');

  final today = DateTime.now().toIso8601String().substring(0, 10);
  final sources = [
    '东方财富 F10：公司资料/主营构成/核心题材/财务主指标/十大股东（联网动态抓取，时点 $today）',
    '财务数据报告期：$report',
    '实时行情：东方财富/新浪财经（见数据时点）',
  ];

  return {
    'name': name.isNotEmpty ? name : (s['org_name']?.toString() ?? code),
    'tag': '$tag（联网动态画像）',
    'one_liner': oneLiner,
    'chain': chain,
    'profit': profitParts.isNotEmpty ? profitParts.join('；') : '财务指标未获取。',
    'imagination': imagParts.isNotEmpty ? imagParts.join('；') : '题材与增长信号未获取。',
    'anchor': anchor,
    'driver': drivers,
    'bright': bright,
    'elasticity': elasticity,
    'index_link': indexLink(mv),
    'capital': capital,
    'peer': peer,
    'position': posParts.isNotEmpty ? posParts.join('；') : '估值数据未获取。',
    'strategy': strategyOf(tag),
    'risk': risks,
    'sources': sources,
  };
}
