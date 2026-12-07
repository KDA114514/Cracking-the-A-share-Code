// 临时自检：模拟「手机不在局域网」（桥地址不可达），看诊断取数是否仍可用。
// 运行：dart run tool/offline_check.dart
import 'dart:async';

import '../lib/services/quote_service.dart';

Future<void> main() async {
  // 不可达地址：等同于手机用 5G、电脑端没开
  QuoteService.bridgeHost = '10.255.255.1';
  QuoteService.bridgePort = 9010;

  Future<void> step(String label, Future<String?> Function() fn) async {
    final sw = Stopwatch()..start();
    String note;
    try {
      note = await fn() ?? '';
    } catch (e) {
      note = 'EXC $e';
    }
    sw.stop();
    print('${label.padRight(16)} ${sw.elapsedMilliseconds.toString().padLeft(5)} ms  $note');
  }

  await step('quote 600519', () async {
    final q = await QuoteService.quote('600519');
    if (q == null) return 'null';
    return '${q['name']} ${q['price']} pe=${q['pe']} ind=${q['industry']} src=${q['src']}';
  });

  await step('indices', () async {
    final m = await QuoteService.sinaIndices(
        ['sh000001', 'sz399001', 'sz399006', 'sh000905', 'sh000852', 'sh000300']);
    return '${m.length} 条';
  });

  await step('sectorRank', () async {
    final r = await QuoteService.sectorRank();
    return '领涨 ${r.$1.length} / 领跌 ${r.$2.length} / 源 ${r.$3}';
  });

  await step('suggest 茅台', () async {
    final l = await QuoteService.suggestMulti('茅台');
    return '${l.length} 个候选 ${l.isEmpty ? '' : l.first}';
  });
}
