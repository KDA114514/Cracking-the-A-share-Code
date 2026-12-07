import '../services/quote_service.dart';

/// 持仓优化：两种方案，均基于《专业投机原理》的风险预算与《穷查理宝典》的集中/机会成本。
///
/// A. 只调手数：不换标的，把单票/行业占比压到上限内，并按大盘状态决定总仓位。
/// B. 加入均衡标的：在 A 的基础上，从未持有且趋势不弱的行业里补 1~2 只，
///    用新增资金或稀释超配仓位来腾出空间，降低同涨同跌。

const double maxSingle = 0.25;   // 优化后的单票上限（比"评估"的 30% 更保守）
const double maxIndustry = 0.35; // 单行业上限
const double newPosition = 0.08; // 新增标的初始权重

double targetRatio(String regime) =>
    regime == '防守' ? 0.60 : (regime == '进攻' ? 0.80 : 0.70);

const List<Map<String, dynamic>> _pool = [
  {'code': '600036', 'name': '招商银行', 'industry': '银行', 'defensive': true},
  {'code': '600900', 'name': '长江电力', 'industry': '电力', 'defensive': true},
  {'code': '601899', 'name': '紫金矿业', 'industry': '有色', 'defensive': true},
  {'code': '601088', 'name': '中国神华', 'industry': '煤炭', 'defensive': true},
  {'code': '601318', 'name': '中国平安', 'industry': '保险', 'defensive': true},
  {'code': '600276', 'name': '恒瑞医药', 'industry': '医药', 'defensive': false},
  {'code': '002415', 'name': '海康威视', 'industry': '电子', 'defensive': false},
  {'code': '600030', 'name': '中信证券', 'industry': '券商', 'defensive': false},
];

Future<Map<String, dynamic>> optimize({
  required List<Map<String, dynamic>> holdings,
  required double cash,
  required double available,
  required String regime,
}) async {
  final rebalance = _rebalance(holdings, cash, available, regime);
  final diversify = await _diversify(holdings, cash, available, regime);
  return {'ok': true, 'regime': regime, 'rebalance': rebalance, 'diversify': diversify};
}

Map<String, dynamic> _rebalance(
    List<Map<String, dynamic>> holdings, double cash, double available, String regime) {
  final entries = holdings.map((h) {
    final trend = (h['trend'] ?? '震荡').toString();
    final factor = trend == '多头' ? 1.0 : (trend == '空头' ? 0.45 : 0.8);
    return _Entry(
      code: h['code'].toString(),
      name: h['name'].toString(),
      price: (h['price'] as num?)?.toDouble(),
      industry: (h['industry'] ?? '').toString(),
      current: ((h['shares'] as num?)?.toDouble() ?? 0),
      pref: ((h['market_value'] as num?)?.toDouble() ?? 0) * factor,
      trend: trend,
      isNew: false,
    );
  }).toList();
  return _allocate(entries, cash, available, regime, 'rebalance');
}

Future<Map<String, dynamic>> _diversify(
    List<Map<String, dynamic>> holdings, double cash, double available, String regime) async {
  final held = holdings.map((h) => h['code'].toString()).toSet();
  final industries = <String, double>{};
  for (final h in holdings) {
    final k = (h['industry'] ?? '').toString();
    if (k.isEmpty) continue;
    industries[k] = (industries[k] ?? 0) + ((h['weight'] as num?)?.toDouble() ?? 0);
  }

  var candidates = _pool.where((p) {
    if (held.contains(p['code'])) return false;
    final w = industries[p['industry']] ?? 0;
    return w < 20;
  }).toList();

  candidates.sort((a, b) {
    int score(Map<String, dynamic> m) {
      final def = m['defensive'] == true;
      if (regime == '防守') return def ? 0 : 1;
      if (regime == '进攻') return def ? 1 : 0;
      return 0;
    }

    return score(a).compareTo(score(b));
  });

  final entries = holdings.map((h) {
    final trend = (h['trend'] ?? '震荡').toString();
    final factor = trend == '多头' ? 1.0 : (trend == '空头' ? 0.45 : 0.8);
    return _Entry(
      code: h['code'].toString(),
      name: h['name'].toString(),
      price: (h['price'] as num?)?.toDouble(),
      industry: (h['industry'] ?? '').toString(),
      current: ((h['shares'] as num?)?.toDouble() ?? 0),
      pref: ((h['market_value'] as num?)?.toDouble() ?? 0) * factor,
      trend: trend,
      isNew: false,
    );
  }).toList();

  final totalAssets = holdings.fold<double>(
          0, (a, h) => a + ((h['market_value'] as num?)?.toDouble() ?? 0)) +
      cash +
      available;
  final addBudget = totalAssets * targetRatio(regime) * newPosition;
  var added = 0;

  for (final c in candidates) {
    if (added >= 2) break;
    final probe = await _probe(c['code'].toString());
    if (probe == null || probe['trend'] == '空头' || (probe['price'] as double) <= 0) continue;
    entries.add(_Entry(
      code: c['code'].toString(),
      name: c['name'].toString(),
      price: probe['price'] as double,
      industry: c['industry'].toString(),
      current: 0,
      pref: addBudget,
      trend: probe['trend'] as String,
      isNew: true,
    ));
    added++;
  }

  final result = _allocate(entries, cash, available, regime, 'diversify');
  result['added'] = entries.where((e) => e.isNew).map((e) => e.name).toList();
  if (added == 0) {
    result['notes'] = [
      ...(result['notes'] as List),
      '当前没有合适的均衡标的（候选均处于空头或行业已超配），可先用方案 A',
    ];
  }
  return result;
}

Future<Map<String, dynamic>?> _probe(String code) async {
  final results = await Future.wait<dynamic>([
    QuoteService.sina(code),
    QuoteService.kline(code, count: 60),
  ]);
  final q = results[0] as Map<String, dynamic>?;
  final k = (results[1] as List).cast<Map<String, dynamic>>();
  final closes = k.map((e) => (e['close'] as num).toDouble()).toList();
  final price = (q?['price'] as num?)?.toDouble() ??
      (closes.isNotEmpty ? closes.last : null);
  if (price == null || price <= 0) return null;
  final ma20 = _ma(closes, 20);
  final ma60 = _ma(closes, 60);
  final trend = (ma20 != null && ma60 != null)
      ? (price > ma20 && ma20 > ma60
          ? '多头'
          : (price < ma20 && ma20 < ma60 ? '空头' : '震荡'))
      : '数据不足';
  return {'price': price, 'trend': trend};
}

double? _ma(List<double> closes, int n) {
  if (closes.length < n) return null;
  final w = closes.sublist(closes.length - n);
  return w.reduce((a, b) => a + b) / n;
}

class _Entry {
  final String code;
  final String name;
  final double? price;
  final String industry;
  final double current;
  final double pref;
  final String trend;
  final bool isNew;

  _Entry({
    required this.code,
    required this.name,
    required this.price,
    required this.industry,
    required this.current,
    required this.pref,
    required this.trend,
    required this.isNew,
  });
}

Map<String, dynamic> _allocate(
    List<_Entry> entries, double cash, double available, String regime, String mode) {
  final valid = entries.where((e) => (e.price ?? 0) > 0).toList();
  if (valid.isEmpty) {
    return {'rows': const [], 'notes': const ['没有可用行情，无法给出优化建议']};
  }

  final totalAssets = valid.fold<double>(0, (a, e) => a + (e.price! * e.current)) + cash + available;
  final targetMv = totalAssets * targetRatio(regime);

  // 1) 初始权重（按偏好比例）
  final w = <String, double>{};
  final sumPref = valid.fold<double>(0, (a, e) => a + (e.pref > 0 ? e.pref : 1));
  for (final e in valid) {
    w[e.code] = targetMv * ((e.pref > 0 ? e.pref : 1) / sumPref);
  }

  // 2) 单票上限
  _capSingle(w, targetMv * maxSingle);
  // 3) 行业上限
  final groupOf = {for (final e in valid) e.code: (e.industry.isEmpty ? '其他' : e.industry)};
  _capGroups(w, groupOf, targetMv * maxIndustry);

  // 4) 换算手数（100 股整数倍）
  var rows = <Map<String, dynamic>>[];
  var buyCost = 0.0;
  var sellProceeds = 0.0;
  for (final e in valid) {
    final price = e.price!;
    final targetShares = ((w[e.code] ?? 0) / price / 100).round() * 100.0;
    final delta = targetShares - e.current;
    if (delta > 0) buyCost += delta * price;
    if (delta < 0) sellProceeds += -delta * price;
    rows.add({
      'code': e.code,
      'name': e.name,
      'industry': e.industry,
      'price': price,
      'current_lots': (e.current / 100),
      'target_lots': (targetShares / 100),
      'delta_lots': (delta / 100),
      'delta_shares': delta,
      'is_new': e.isNew,
      'trend': e.trend,
      'weight_from': _r((e.price! * e.current) / totalAssets * 100),
      'weight_to': _r((targetShares * price) / totalAssets * 100),
    });
  }

  // 5) 现金约束：买入不能超过 现金 + 新增资金（卖出回款可用）
  final budget = cash + available + sellProceeds;
  if (buyCost > budget && buyCost > 0) {
    final scale = budget / buyCost;
    rows = rows.map((r) {
      final cur = (r['current_lots'] as double) * 100;
      final tgt = (r['target_lots'] as double) * 100;
      if (tgt <= cur) return r;
      final ns = cur + ((tgt - cur) * scale / 100).floor() * 100.0;
      final price = r['price'] as double;
      final delta = ns - cur;
      r['target_lots'] = ns / 100;
      r['delta_lots'] = delta / 100;
      r['delta_shares'] = delta;
      r['weight_to'] = _r((ns * price) / totalAssets * 100);
      return r;
    }).toList();
    buyCost = 0;
    sellProceeds = 0;
    for (final r in rows) {
      final price = r['price'] as double;
      final delta = (r['delta_shares'] as double);
      if (delta > 0) buyCost += delta * price;
      if (delta < 0) sellProceeds += -delta * price;
    }
  }

  // 6) 动作与理由
  for (final r in rows) {
    final d = r['delta_lots'] as double;
    final from = r['weight_from'] as double;
    final to = r['weight_to'] as double;
    final trend = r['trend'] as String;
    if (d.abs() < 0.5) {
      r['action'] = '不动';
    } else if (d > 0) {
      r['action'] = '加 ${d.toStringAsFixed(0)} 手';
    } else {
      r['action'] = '减 ${(-d).toStringAsFixed(0)} 手';
    }
    final reasons = <String>[];
    if (from > maxSingle * 100 + 0.5) {
      reasons.add('单票 ${from.toStringAsFixed(1)}% → ${to.toStringAsFixed(1)}%，'
          '压到 ${(maxSingle * 100).toStringAsFixed(0)}% 上限内');
    }
    if (trend == '空头') reasons.add('空头排列，按「顺势」原则降到低配');
    if (r['is_new'] == true) reasons.add('新增均衡标的，降低同涨同跌');
    if (reasons.isEmpty) reasons.add('占比在纪律范围内，维持');
    r['reasons'] = reasons;
  }

  rows.sort((a, b) => (b['weight_to'] as double).compareTo(a['weight_to'] as double));

  final cashAfter = cash + available + sellProceeds - buyCost;
  final notes = <String>[
    '目标仓位 ${(targetRatio(regime) * 100).toStringAsFixed(0)}%（大盘：$regime）',
    '单票上限 ${(maxSingle * 100).toStringAsFixed(0)}%，单行业上限 ${(maxIndustry * 100).toStringAsFixed(0)}%',
    '买入约 ${_money(buyCost)}，卖出约 ${_money(sellProceeds)}，调整后现金约 ${_money(cashAfter)}',
  ];
  if (mode == 'diversify' && buyCost < 1 && sellProceeds < 1) {
    notes.add('现有结构已在纪律范围内，新增标的以小额试错为主');
  }

  return {
    'rows': rows,
    'target_ratio': _r(targetRatio(regime) * 100),
    'buy_cost': _r(buyCost),
    'sell_proceeds': _r(sellProceeds),
    'cash_after': _r(cashAfter),
    'notes': notes,
  };
}

void _capSingle(Map<String, double> w, double cap) {
  for (var it = 0; it < 30; it++) {
    var excess = 0.0;
    for (final k in w.keys.toList()) {
      if (w[k]! > cap) {
        excess += w[k]! - cap;
        w[k] = cap;
      }
    }
    if (excess < 1) break;
    final under = w.keys.where((k) => w[k]! < cap - 1).toList();
    final sum = under.fold<double>(0, (a, k) => a + w[k]!);
    if (under.isEmpty || sum <= 0) break;
    for (final k in under) {
      w[k] = w[k]! + excess * w[k]! / sum;
    }
  }
}

void _capGroups(Map<String, double> w, Map<String, String> groupOf, double cap) {
  for (var it = 0; it < 30; it++) {
    final sums = <String, double>{};
    for (final k in w.keys) {
      final g = groupOf[k] ?? '其他';
      sums[g] = (sums[g] ?? 0) + w[k]!;
    }
    var excess = 0.0;
    for (final g in sums.keys) {
      if (sums[g]! > cap) {
        final f = cap / sums[g]!;
        for (final k in w.keys) {
          if ((groupOf[k] ?? '其他') == g) w[k] = w[k]! * f;
        }
        excess += sums[g]! - cap;
      }
    }
    if (excess < 1) break;
    final under = w.keys
        .where((k) => (sums[groupOf[k] ?? '其他'] ?? 0) <= cap)
        .toList();
    final sum = under.fold<double>(0, (a, k) => a + w[k]!);
    if (under.isEmpty || sum <= 0) break;
    for (final k in under) {
      w[k] = w[k]! + excess * w[k]! / sum;
    }
  }
}

double _r(double v) => (v * 100).roundToDouble() / 100;

String _money(double v) {
  if (v.abs() >= 10000) return '${(v / 10000).toStringAsFixed(1)}万';
  return v.toStringAsFixed(0);
}
