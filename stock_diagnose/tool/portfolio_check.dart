// 临时自检：手机端独立取数（不依赖电脑端桥/服务）。
// 运行：dart run tool/portfolio_check.dart
import '../lib/services/f10_service.dart';
import '../lib/services/quote_service.dart';

Future<void> main() async {
  final sw = Stopwatch()..start();
  final k = await QuoteService.kline('600519', count: 5);
  print('kline 600519: ${k.length} 条, 最后 ${k.isEmpty ? "—" : k.last["date"]} '
      'close=${k.isEmpty ? "—" : k.last["close"]}  ${sw.elapsedMilliseconds}ms');

  sw.reset();
  final idx = await QuoteService.kline('sh000001', count: 5, index: true);
  print('index sh000001: ${idx.length} 条, 最后 ${idx.isEmpty ? "—" : idx.last["date"]} '
      'close=${idx.isEmpty ? "—" : idx.last["close"]}  ${sw.elapsedMilliseconds}ms');

  sw.reset();
  final q = await QuoteService.quote('600519');
  print('quote: ${q?["name"]} price=${q?["price"]} pe=${q?["pe"]} '
      'industry=${q?["industry"]}  ${sw.elapsedMilliseconds}ms');

  sw.reset();
  final sug = await QuoteService.suggestMulti('茅台');
  print('suggest 茅台: ${sug.length} 个, 首个 ${sug.isEmpty ? "—" : sug.first}  ${sw.elapsedMilliseconds}ms');

  sw.reset();
  final t = await QuoteService.tencent('600519');
  print('tencent: pe=${t?["pe"]} pb=${t?["pb"]}  ${sw.elapsedMilliseconds}ms');

  sw.reset();
  final f10 = await F10Service.survey('600519');
  print('f10 industry: ${f10["industry"]}  ${sw.elapsedMilliseconds}ms');
}
