import 'package:flutter_test/flutter_test.dart';
import 'package:stock_diagnose/logic/format.dart';
import 'package:stock_diagnose/logic/market.dart';
import 'package:stock_diagnose/logic/report_parts.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  group('格式化', () {
    test('yi / pct / ratio 对空值与数字都稳定', () {
      expect(yi(null), '—');
      expect(yi(1e8), '1.0亿');
      expect(pct(12.345), '12.35%');
      expect(ratio(0.1234), '12.34%');
      expect(pct('abc'), '—');
    });

    test('市值 / PE 分档', () {
      expect(mvClass(null), '未知市值');
      expect(mvClass(1200e8), '大盘股');
      expect(mvClass(260e8), '中盘股');
      expect(mvClass(60e8), '中小盘');
      expect(mvClass(10e8), '小盘股');
      expect(peLevel(null), '未知');
      expect(peLevel(-3), '亏损');
      expect(peLevel(12), '低');
      expect(peLevel(45), '偏高');
      expect(peLevel(80), '高');
    });
  });

  group('代码规则', () {
    test('只放行 A 股个股代码段', () {
      for (final c in ['600519', '688981', '300750', '920001', '830799']) {
        expect(isStockCode(c), isTrue, reason: c);
      }
      for (final c in ['510300', '487001', '100700', '00700', '60051']) {
        expect(isStockCode(c), isFalse, reason: c);
      }
    });

    test('cnOnly 去掉字母数字与后缀', () {
      expect(cnOnly('阿里巴巴-W'), '阿里巴巴');
      expect(cnOnly('中芯国际 00981'), '中芯国际');
      expect(cnOnly('ABC'), '');
    });
  });

  group('板块温度', () {
    test('sectorHit 名称包含与 2 字片段兜底', () {
      final rows = [const MapEntry('白酒Ⅱ', 2.31), const MapEntry('银行', 0.86)];
      expect(sectorHit('白酒', rows)?.key, '白酒Ⅱ');
      expect(sectorHit('股份制银行', rows)?.key, '银行');
      expect(sectorHit('未获取', rows), isNull);
    });

    test('sectorNote 空数据有兜底文案', () {
      expect(sectorNote(const [], const [], ''), '板块排行未获取');
    });
  });

  group('三部分输出', () {
    test('part3 在无行情时仍返回 9 行且含免责声明', () {
      final kb = <String, dynamic>{
        'strategy': '测试策略',
        'risk': ['风险A', '风险B'],
      };
      final meta = <String, dynamic>{
        'pe': 20.0,
        'total_mv': 100e8,
        'industry': '测试行业',
      };
      final lines = part3(kb, null, meta);
      expect(lines.length, 9);
      expect(lines.first, contains('无法判定'));
      expect(lines.last, contains('免责声明'));
    });
  });
}
