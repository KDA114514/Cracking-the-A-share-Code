import '../services/favorites_store.dart';
import '../services/quote_service.dart';

/// 自选股的每日买入建议（手机端实时计算，跟随推荐每日刷新）。
///
/// 规则来自《专业投机原理》的顺势与 2% 风险预算：
/// - 多头回踩 MA20 → 可分批；
/// - 多头但偏离 MA20 过大 → 不追；
/// - 空头排列 → 不买；
/// - 震荡 → 等放量突破 20 日高点。

Future<List<Map<String, dynamic>>> favoriteAdvice(List<FavoriteStock> list) async {
  final out = <Map<String, dynamic>>[];
  for (final s in list) {
    final results = await Future.wait<dynamic>([
      QuoteService.sina(s.code),
      QuoteService.kline(s.code, count: 120),
    ]);
    final q = results[0] as Map<String, dynamic>?;
    final k = (results[1] as List).cast<Map<String, dynamic>>();
    final closes = k.map((e) => (e['close'] as num).toDouble()).toList();
    final price = (q?['price'] as num?)?.toDouble() ??
        (closes.isNotEmpty ? closes.last : null);
    final ma20 = _ma(closes, 20);
    final ma60 = _ma(closes, 60);
    final trend = _trend(price, ma20, ma60);
    final high20 = k.length >= 20
        ? k.sublist(k.length - 20).map((e) => (e['high'] as num).toDouble()).reduce((a, b) => a > b ? a : b)
        : null;
    final chg = (q?['chg_pct'] as num?)?.toDouble();

    var action = '观察';
    final reasons = <String>[];
    double? entryLow;
    double? entryHigh;
    double? stop;

    if (price == null || ma20 == null || ma60 == null) {
      action = '数据不足';
      reasons.add('行情或 K 线暂未取到，稍后刷新');
    } else if (trend == '空头') {
      action = '暂不买入';
      reasons.add('价格在 MA20 下方且 MA20 < MA60（空头排列），违背「顺势而为」');
    } else if (trend == '多头') {
      if (price <= ma20 * 1.03) {
        action = '可分批买入';
        entryLow = ma20 * 0.98;
        entryHigh = ma20 * 1.03;
        stop = ma20 * 0.97;
        reasons.add('多头排列，价格回踩 MA20（${ma20.toStringAsFixed(2)}）附近，'
            '符合「顺势 + 回踩买」');
      } else if (price > ma20 * 1.08) {
        action = '不追高';
        reasons.add('价格偏离 MA20 超 8%（${(price / ma20 - 1).toStringAsFixed(1)}%），'
            '追高赔率差，等回踩');
        entryLow = ma20 * 0.98;
        entryHigh = ma20 * 1.03;
        stop = ma20 * 0.97;
      } else {
        action = '可小仓试错';
        entryLow = ma20 * 0.98;
        entryHigh = ma20 * 1.05;
        stop = ma20 * 0.97;
        reasons.add('多头趋势中，可小仓试错，跌破 MA20 减仓');
      }
    } else {
      action = '等突破';
      reasons.add('均线纠缠，方向未明；等放量站上 20 日高点'
          '${high20 == null ? '' : '（${high20.toStringAsFixed(2)}）'}再考虑');
      stop = high20 == null ? null : high20 * 0.97;
    }

    if (stop != null && price != null && price > 0) {
      reasons.add('单笔风险 ≤ 总资产 2%：按止损 ${stop.toStringAsFixed(2)} 反推可买仓位');
    }

    out.add({
      'code': s.code,
      'name': (q?['name'] ?? s.name).toString().replaceAll(RegExp(r'\s+'), ''),
      'price': price,
      'chg_pct': chg,
      'trend': trend,
      'ma20': ma20,
      'ma60': ma60,
      'action': action,
      'reasons': reasons,
      'entry_low': entryLow,
      'entry_high': entryHigh,
      'stop': stop,
      'asof': k.isEmpty ? null : k.last['date'],
    });
  }
  return out;
}

double? _ma(List<double> closes, int n) {
  if (closes.length < n) return null;
  final w = closes.sublist(closes.length - n);
  return w.reduce((a, b) => a + b) / n;
}

String _trend(double? price, double? ma20, double? ma60) {
  if (price == null || ma20 == null || ma60 == null) return '数据不足';
  if (price > ma20 && ma20 > ma60) return '多头';
  if (price < ma20 && ma20 < ma60) return '空头';
  return '震荡';
}
