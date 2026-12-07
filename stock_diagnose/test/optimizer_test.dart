import 'package:flutter_test/flutter_test.dart';
import 'package:stock_diagnose/logic/optimizer.dart';

void main() {
  test('目标仓位随大盘状态变化', () {
    expect(targetRatio('防守'), 0.60);
    expect(targetRatio('震荡'), 0.70);
    expect(targetRatio('进攻'), 0.80);
  });

  test('方案 A 把单票压到 25% 以内、总仓位不超过 70%', () async {
    final holdings = <Map<String, dynamic>>[
      {
        'code': '600519', 'name': '贵州茅台', 'price': 1500.0, 'industry': '白酒',
        'shares': 133.0, 'market_value': 199500.0, 'weight': 66.5, 'trend': '多头',
      },
      {
        'code': '600036', 'name': '招商银行', 'price': 40.0, 'industry': '银行',
        'shares': 2500.0, 'market_value': 100000.0, 'weight': 33.5, 'trend': '震荡',
      },
    ];
    final r = await optimize(holdings: holdings, cash: 0, available: 0, regime: '震荡');
    final plan = (r['rebalance'] as Map).cast<String, dynamic>();
    final rows = (plan['rows'] as List).cast<Map<String, dynamic>>();
    expect(rows.length, 2);
    for (final row in rows) {
      expect((row['weight_to'] as num) <= 26, true, reason: row['name'].toString());
    }
    final sumWeight = rows.fold<double>(0, (a, x) => a + (x['weight_to'] as num).toDouble());
    expect(sumWeight <= 71, true);
    expect((plan['cash_after'] as num) >= -1, true);
  });

  test('单票独大时按 25% 上限减仓，新增资金不会盲目加仓', () async {
    final holdings = <Map<String, dynamic>>[
      {
        'code': '600519', 'name': '贵州茅台', 'price': 1500.0, 'industry': '白酒',
        'shares': 100.0, 'market_value': 150000.0, 'weight': 100.0, 'trend': '多头',
      },
    ];
    final r = await optimize(holdings: holdings, cash: 0, available: 50000, regime: '进攻');
    final plan = (r['rebalance'] as Map).cast<String, dynamic>();
    final rows = (plan['rows'] as List).cast<Map<String, dynamic>>();
    expect((rows.first['weight_to'] as num) <= 26, true);
    expect((rows.first['target_lots'] as num) <= (rows.first['current_lots'] as num), true);
    expect((plan['cash_after'] as num) >= -1, true);
  });
}
