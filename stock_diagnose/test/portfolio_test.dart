import 'package:flutter_test/flutter_test.dart';
import 'package:stock_diagnose/logic/portfolio.dart';

void main() {
  test('均线与趋势判断', () {
    final closes = List<double>.generate(60, (i) => (i + 1).toDouble());
    expect(ma(closes, 20), closeTo(50.5, 0.001));
    expect(trendOf(100, 90, 80), '多头');
    expect(trendOf(70, 80, 90), '空头');
    expect(trendOf(85, 90, 80), '震荡');
    expect(trendOf(null, 90, 80), '数据不足');
  });

  test('单票超 30% → 减仓', () {
    final h = <String, dynamic>{
      'code': '600519', 'name': '贵州茅台', 'shares': 200, 'cost': 1450.0,
      'price': 1500.0, 'ma20': 1480.0, 'ma60': 1400.0, 'low20': 1380.0,
      'industry': '白酒', 'pe': 22.0, 'closes': [1400.0, 1500.0],
    };
    final r = evaluateHolding(h, 400000, '防守');
    expect(r['action'], '减仓');
    expect((r['weight'] as num) > 30, true);
    expect(r['reasons'].toString(), contains('30.0%'));
  });

  test('深套 ≥20% 不允许补仓', () {
    final h = <String, dynamic>{
      'code': '000858', 'name': '五粮液', 'shares': 100, 'cost': 200.0,
      'price': 100.0, 'ma20': 101.0, 'ma60': 99.0, 'low20': 95.0,
      'industry': '白酒', 'pe': 15.0, 'closes': [95.0, 100.0],
    };
    final r = evaluateHolding(h, 200000, '防守');
    expect(['减仓', '止损'], contains(r['action']));
    expect(r['reasons'].toString(), contains('深套'));
  });

  test('空头排列 + 亏损 → 止损或减仓', () {
    final h = <String, dynamic>{
      'code': '300750', 'name': '宁德时代', 'shares': 300, 'cost': 260.0,
      'price': 230.0, 'ma20': 240.0, 'ma60': 255.0, 'low20': 225.0,
      'industry': '电池', 'pe': 25.0, 'closes': [250.0, 230.0],
    };
    final r = evaluateHolding(h, 300000, '防守');
    expect(['减仓', '止损'], contains(r['action']));
    expect(r['reasons'].toString(), contains('空头'));
  });

  test('风险汇总取单笔最大，不累加', () {
    final rows = <Map<String, dynamic>>[
      {'market_value': 100000.0, 'weight': 50.0, 'industry': '白酒', 'risk_pct_of_total': 0.8},
      {'market_value': 50000.0, 'weight': 25.0, 'industry': '银行', 'risk_pct_of_total': 1.5},
    ];
    final s = summarize(rows, 50000);
    expect(s['risk_max_pct'], 1.5);
    expect(s['risk_status'], '在预算内');
  });

  test('大盘均线判定', () {
    final up = List<Map<String, dynamic>>.generate(
        80,
        (i) => {
              'date': '2026-01-${(i % 28 + 1).toString().padLeft(2, '0')}',
              'open': 3000.0 + i, 'high': 3010.0 + i, 'low': 2990.0 + i,
              'close': 3000.0 + i, 'volume': 1.0,
            });
    final r = marketRegime(up);
    expect(r['label'], '进攻');

    final down = List<Map<String, dynamic>>.generate(
        80,
        (i) => {
              'date': '2026-01-01',
              'open': 3200.0 - i, 'high': 3210.0 - i, 'low': 3190.0 - i,
              'close': 3200.0 - i, 'volume': 1.0,
            });
    expect(marketRegime(down)['label'], '防守');
  });
}
