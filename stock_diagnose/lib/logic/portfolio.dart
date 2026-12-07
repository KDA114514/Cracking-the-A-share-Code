import '../knowledge/knowledge_store.dart';
import '../services/f10_service.dart';
import '../services/quote_service.dart';

/// 持仓评估引擎（纯客户端，手机可独立运行，不依赖电脑端）。
///
/// 原则：
/// - 《专业投机原理》：单笔风险 ≤ 总资产 2%；浮亏 >8% 且空头排列止损；
///   深套 ≥20% 不补仓、反弹减；顺势（MA20/MA60）；小仓弱票用机会成本清理。
/// - 《穷查理宝典》：能力圈（亏损/资料缺失先观察）、安全边际（偏离 MA20 超 12%
///   且浮盈 20% 分批止盈）、集中但不过度（单票 30% / 前三 60% / 单行业 40%）。

const double riskPerTrade = 0.02;
const double maxSingleWeight = 0.30;
const double maxTop3Weight = 0.60;
const double maxIndustryWeight = 0.40;

const String portfolioDisclaimer =
    '免责声明：持仓评估基于公开行情与你录入的持仓数据，仅作风险纪律与配置结构的参考，'
    '不构成投资建议或买卖指令。市场有风险，投资需谨慎。';

const List<String> portfolioPrinciples = [
  '《专业投机原理》：单笔风险 ≤ 总资产 2%；浮亏超 8% 且空头排列止损；深套不补仓；顺势而为。',
  '《穷查理宝典》：只做能力圈内的事；要求安全边际；用机会成本筛选；集中但不豪赌单一标的。',
];

double? ma(List<double> closes, int n) {
  if (closes.length < n) return null;
  final window = closes.sublist(closes.length - n);
  return window.reduce((a, b) => a + b) / n;
}

double? pctOf(double? a, double? b) {
  if (a == null || b == null || b == 0) return null;
  return (a - b) / b * 100;
}

String trendOf(double? price, double? ma20, double? ma60) {
  if (price == null || ma20 == null || ma60 == null) return '数据不足';
  if (price > ma20 && ma20 > ma60) return '多头';
  if (price < ma20 && ma20 < ma60) return '空头';
  return '震荡';
}

double? drawdownFromHigh(List<double> closes, [int n = 60]) {
  if (closes.isEmpty) return null;
  final window = closes.length > n ? closes.sublist(closes.length - n) : closes;
  final hi = window.reduce((a, b) => a > b ? a : b);
  if (hi <= 0) return null;
  return (window.last - hi) / hi * 100;
}

double _r(double v, [int d = 2]) {
  final p = d == 0 ? 1 : (d == 1 ? 10 : 100);
  return (v * p).roundToDouble() / p;
}

const Map<String, int> _rank = {
  '持有观察': 0,
  '观察': 1,
  '分批止盈': 2,
  '减仓': 3,
  '清理': 3,
  '止损': 4,
};

Map<String, dynamic> evaluateHolding(
    Map<String, dynamic> h, double totalAssets, String regime) {
  final price = (h['price'] as num?)?.toDouble();
  final cost = (h['cost'] as num?)?.toDouble();
  final shares = (h['shares'] as num?)?.toDouble() ?? 0;
  final mv = price != null ? price * shares : 0.0;
  final weight = totalAssets > 0 ? mv / totalAssets : 0.0;
  final pnlPct = (cost != null && cost > 0) ? pctOf(price, cost) : null;

  final ma20 = (h['ma20'] as num?)?.toDouble();
  final ma60 = (h['ma60'] as num?)?.toDouble();
  final trend = trendOf(price, ma20, ma60);
  final low20 = (h['low20'] as num?)?.toDouble();
  double? stop;
  if (price != null && low20 != null) {
    stop = low20 * 0.98;
  } else if (price != null && ma20 != null && price >= ma20) {
    stop = ma20 * 0.98;
  }
  double? riskPct;
  if (price != null && price > 0 && stop != null) {
    final perShare = price - stop;
    if (perShare > 0) riskPct = perShare / price * weight * 100;
  }

  final reasons = <String>[];
  final watch = <String>[];
  var action = '持有观察';
  void raiseTo(String a) {
    if ((_rank[a] ?? 0) > (_rank[action] ?? 0)) action = a;
  }

  final industry = (h['industry'] ?? '').toString();
  final pe = (h['pe'] as num?)?.toDouble();

  if (industry.isEmpty) {
    raiseTo('观察');
    reasons.add('行业资料未获取，处在能力圈之外：看不懂的仓位不重仓，先补齐认知');
  }
  if (pe != null && pe <= 0) {
    raiseTo('观察');
    reasons.add('公司当前亏损（PE ≤ 0），不符合「看得懂再持有」的能力圈原则');
  }

  if (weight > maxSingleWeight) {
    raiseTo('减仓');
    reasons.add('单票占比 ${_pctText(weight)}，超过 ${_pctText(maxSingleWeight)} 上限；'
        '《穷查理宝典》主张集中，但集中必须建立在深度理解与安全边际上，'
        '单票超过三成意味着一次判断失误就足以伤及本金');
  }

  if (trend == '空头') {
    raiseTo('减仓');
    reasons.add('价格跌破 MA20 且 MA20 在 MA60 下方（空头排列），违背「顺势而为」');
    if (pnlPct != null && pnlPct < -8) {
      raiseTo('止损');
      reasons.add('浮亏 ${pnlPct.toStringAsFixed(1)}%，已越过 8% 纪律线；不摊平亏损');
    }
  } else if (trend == '多头') {
    reasons.add('价格站上 MA20 且 MA20 在 MA60 上方（多头排列），趋势未破');
    if (ma20 != null) watch.add('移动止损参考 MA20（当前 ${ma20.toStringAsFixed(2)}）');
  } else if (trend == '震荡') {
    reasons.add('均线纠缠，方向未明；等放量选择方向再加仓');
  }

  if (pnlPct != null && pnlPct <= -20) {
    raiseTo('减仓');
    reasons.add('浮亏 ${pnlPct.toStringAsFixed(1)}%，属于深套：不补仓摊平，'
        '反弹到 MA20/MA60 分批退出');
  }

  if (riskPct != null && riskPct > riskPerTrade * 100) {
    raiseTo('减仓');
    reasons.add('按止损位计算的本笔风险约占总资产 ${riskPct.toStringAsFixed(2)}%，超过 2% 上限；'
        '《专业投机原理》要求单笔风险不超过总资金 2%');
  }

  if (pnlPct != null && pnlPct >= 20 && ma20 != null && price != null && price > ma20 * 1.12) {
    raiseTo('分批止盈');
    reasons.add('浮盈 ${pnlPct.toStringAsFixed(1)}% 且价格偏离 MA20 超 12%，'
        '短线过热，宜分批锁定利润');
  }

  if (weight < 0.03 && trend == '空头') {
    raiseTo('清理');
    reasons.add('仓位不足 3% 且趋势走弱，占用注意力却不贡献收益；'
        '《穷查理宝典》把机会成本当作最重要的筛选器');
  }

  if (regime == '防守' && trend != '多头') {
    watch.add('大盘处于防守状态，反弹到 MA20 附近优先减仓而不是加仓');
  }

  if (reasons.isEmpty) reasons.add('结构暂无异常，按纪律持有');

  final closes = (h['closes'] as List?)?.cast<num>().map((e) => e.toDouble()).toList() ?? [];

  return {
    'code': h['code'],
    'name': h['name'] ?? h['code'],
    'shares': shares,
    'lots': _r(shares / 100),
    'cost': cost,
    'price': price,
    'weight': _r(weight * 100),
    'market_value': _r(mv),
    'pnl_pct': pnlPct == null ? null : _r(pnlPct),
    'pnl_amount': (price != null && cost != null) ? _r((price - cost) * shares) : null,
    'trend': trend,
    'ma20': ma20 == null ? null : _r(ma20),
    'ma60': ma60 == null ? null : _r(ma60),
    'drawdown60': closes.isEmpty ? null : _r(drawdownFromHigh(closes) ?? 0),
    'stop': stop == null ? null : _r(stop),
    'risk_pct_of_total': riskPct == null ? null : _r(riskPct),
    'industry': industry,
    'pe': pe,
    'action': action,
    'reasons': reasons,
    'watch': watch,
  };
}

String _pctText(double v) => '${(v * 100).toStringAsFixed(1)}%';

Map<String, dynamic> summarize(List<Map<String, dynamic>> rows, double cash) {
  final mv = rows.fold<double>(0, (a, r) => a + ((r['market_value'] as num?)?.toDouble() ?? 0));
  final total = mv + cash;
  final weights = rows.map((r) => (r['weight'] as num?)?.toDouble() ?? 0).toList()
    ..sort((a, b) => b.compareTo(a));
  final top1 = weights.isEmpty ? 0.0 : weights.first;
  final top3 = weights.take(3).fold<double>(0, (a, b) => a + b);

  final ind = <String, double>{};
  for (final r in rows) {
    final k = (r['industry'] ?? '').toString();
    if (k.isEmpty) continue;
    ind[k] = (ind[k] ?? 0) + ((r['weight'] as num?)?.toDouble() ?? 0);
  }
  var indName = '未获取';
  var indWeight = 0.0;
  if (ind.isNotEmpty) {
    final e = ind.entries.reduce((a, b) => a.value >= b.value ? a : b);
    indName = e.key;
    indWeight = e.value;
  }

  final risks = rows.map((r) => (r['risk_pct_of_total'] as num?)?.toDouble() ?? 0).toList();
  final riskMax = risks.isEmpty ? 0.0 : risks.reduce((a, b) => a > b ? a : b);
  final riskSum = risks.fold<double>(0, (a, b) => a + b);

  return {
    'market_value': _r(mv),
    'cash': _r(cash),
    'total_assets': _r(total),
    'position_ratio': total > 0 ? _r(mv / total * 100) : 0,
    'top1_weight': _r(top1),
    'top3_weight': _r(top3),
    'industry_top': {'name': indName, 'weight': _r(indWeight)},
    'risk_max_pct': _r(riskMax),
    'risk_sum_pct': _r(riskSum),
    'risk_limit_pct': riskPerTrade * 100,
    'risk_status': riskMax > riskPerTrade * 100 ? '超预算' : '在预算内',
    'flags': {
      'single_concentrated': top1 > maxSingleWeight * 100,
      'top3_concentrated': top3 > maxTop3Weight * 100,
      'industry_concentrated': indWeight > maxIndustryWeight * 100,
    },
  };
}

Map<String, dynamic> marketRegime(List<Map<String, dynamic>> rows) {
  final closes = rows.map((r) => (r['close'] as num).toDouble()).toList();
  final price = closes.isEmpty ? null : closes.last;
  final m20 = ma(closes, 20);
  final m60 = ma(closes, 60);
  final trend = trendOf(price, m20, m60);
  final label = const {'多头': '进攻', '空头': '防守', '震荡': '震荡', '数据不足': '数据不足'}[trend]!;
  final last20 = rows.length >= 20 ? rows.sublist(rows.length - 20) : rows;
  double? hi20;
  double? lo20;
  if (last20.isNotEmpty) {
    hi20 = last20.map((r) => (r['high'] as num).toDouble()).reduce((a, b) => a > b ? a : b);
    lo20 = last20.map((r) => (r['low'] as num).toDouble()).reduce((a, b) => a < b ? a : b);
  }

  String note;
  List<Map<String, String>> scenarios;
  if (label == '进攻') {
    note = '指数在 MA20/MA60 上方，趋势偏多；回踩 MA20 不破可维持仓位，跌破 MA60 转防守。';
    scenarios = [
      {'case': '回踩 MA20 不破且缩量', 'action': '维持仓位，强于大盘的持仓优先保留'},
      {'case': '放量跌破 MA60', 'action': '降仓，优先减掉空头排列与高波动小票'},
    ];
  } else if (label == '防守') {
    note = '指数在 MA20/MA60 下方，趋势偏空；以控制回撤为先，反弹到 MA20 附近是减仓窗口。';
    scenarios = [
      {'case': '反弹触及 MA20 后回落', 'action': '减仓窗口，不追反弹'},
      {'case': '放量站上 MA20 并站稳 3 天', 'action': '再谈加仓，先看领涨板块是否持续'},
    ];
  } else {
    note = '指数处于均线纠缠区，方向未明；区间上沿不追、下沿不恐慌，等放量选择方向。';
    scenarios = [
      {'case': '放量突破 20 日高点', 'action': '确认后再加，优先选已创新高的主线'},
      {'case': '跌破 20 日低点', 'action': '先减仓，等缩量止跌再评估'},
    ];
  }

  return {
    'label': label,
    'note': note,
    'price': price == null ? null : _r(price),
    'ma20': m20 == null ? null : _r(m20),
    'ma60': m60 == null ? null : _r(m60),
    'high20': hi20 == null ? null : _r(hi20),
    'low20': lo20 == null ? null : _r(lo20),
    'asof': rows.isEmpty ? null : rows.last['date'],
    'scenarios': scenarios,
  };
}

/// raw: [{code, name, lots, cost}] → 拉行情/K 线 → 评估。
Future<Map<String, dynamic>> analyze(
    List<Map<String, dynamic>> raw, double cash) async {
  await KnowledgeStore.load();
  final holdings = <Map<String, dynamic>>[];
  for (final it in raw) {
    final code = (it['code'] ?? '').toString();
    final lots = (it['lots'] as num?)?.toDouble() ?? 0;
    if (code.isEmpty || lots <= 0) continue;
    final shares = lots * 100;
    final results = await Future.wait<dynamic>([
      QuoteService.sina(code),
      QuoteService.kline(code, count: 120),
      QuoteService.tencent(code),
      F10Service.survey(code),
    ]);
    final q = results[0] as Map<String, dynamic>?;
    final k = (results[1] as List).cast<Map<String, dynamic>>();
    final t = results[2] as Map<String, dynamic>?;
    final f10 = results[3] as Map<String, dynamic>;
    final closes = k.map((e) => (e['close'] as num).toDouble()).toList();
    final price = (q?['price'] as num?)?.toDouble() ??
        (closes.isNotEmpty ? closes.last : null);
    final kb = KnowledgeStore.stockKb[code];
    final qIndustry = (q?['industry'] ?? '').toString();
    final f10Industry = (f10['industry'] ?? '').toString();
    final kbIndustry = (kb is Map ? kb['industry'] : '') ?? '';
    final industry = qIndustry.isNotEmpty
        ? qIndustry
        : (f10Industry.isNotEmpty ? f10Industry : kbIndustry.toString());
    final industryShort = industry.contains('-') ? industry.split('-').last : industry;
    final pe = (q?['pe'] as num?)?.toDouble() ?? (t?['pe'] as num?)?.toDouble();
    final name = (q?['name'] ?? it['name'] ?? code).toString();
    holdings.add({
      'code': code,
      'name': name.replaceAll(RegExp(r'\s+'), ''),
      'shares': shares,
      'cost': (it['cost'] as num?)?.toDouble(),
      'price': price,
      'closes': closes,
      'ma20': ma(closes, 20),
      'ma60': ma(closes, 60),
      'low20': k.length >= 20
          ? k.sublist(k.length - 20).map((e) => (e['low'] as num).toDouble()).reduce((a, b) => a < b ? a : b)
          : null,
      'industry': industryShort,
      'pe': pe,
    });
  }

  final idx = await QuoteService.kline('sh000001', count: 120, index: true);
  final regime = marketRegime(idx);
  final total = holdings.fold<double>(
          0, (a, h) => a + ((h['price'] as num?)?.toDouble() ?? 0) * (h['shares'] as num)) +
      cash;
  final rows = holdings.map((h) => evaluateHolding(h, total, regime['label'] as String)).toList()
    ..sort((a, b) => (b['weight'] as num).compareTo(a['weight'] as num));
  final summary = summarize(rows, cash);

  final warnings = <String>[];
  if ((summary['position_ratio'] as num) > 80 && regime['label'] == '防守') {
    warnings.add('总仓位 ${summary['position_ratio']}%，而大盘处于防守状态；'
        '先留出现金，等指数站回 MA20 再谈加仓');
  }
  if (summary['flags']['single_concentrated'] == true) {
    warnings.add('单票超过 30%：一次判断失误就会伤及本金，先降到 20% 以内');
  }
  if (summary['flags']['industry_concentrated'] == true) {
    warnings.add('行业集中在「${summary['industry_top']['name']}」'
        '（${summary['industry_top']['weight']}%），同涨同跌风险高');
  }
  if (summary['risk_status'] == '超预算') {
    warnings.add('单笔最大风险 ${summary['risk_max_pct']}%，超过 2% 上限；按止损位反推应减多少仓位');
  }
  summary['warnings'] = warnings;

  return {
    'ok': true,
    'asof': DateTime.now().toString().substring(0, 16),
    'total_assets': _r(total),
    'summary': summary,
    'holdings': rows,
    'market': regime,
    'principles': portfolioPrinciples,
    'disclaimer': portfolioDisclaimer,
  };
}
