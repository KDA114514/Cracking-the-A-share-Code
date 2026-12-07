import '../knowledge/knowledge_store.dart';
import '../services/quote_service.dart';
import 'format.dart';
import 'kb_builder.dart';
import 'market.dart';
import 'naming.dart' as naming;
import 'report_parts.dart';

/// 诊断主流程（编排层）。
///
/// 拆分后的边界：
///   format.dart        纯格式化 / 代码规则
///   naming.dart        输入 → 代码、搜索候选
///   kb_builder.dart    档案装配（本地 → 动态 → 行业兜底）
///   market.dart        指数环境 / 板块温度
///   report_parts.dart  三段式文案
///   diagnose.dart      只做「取数 → 装配 → 生成」的编排
class DiagnoseLogic {
  /// 搜索框候选（保持旧入口不变）
  static Future<List<Map<String, String>>> suggestCandidates(String text) =>
      naming.suggestCandidates(text);

  /// 输入 → 代码（保持旧入口不变）
  static Future<Map<String, String>?> resolveCode(String text) =>
      naming.resolveCode(text);

  static Future<Map<String, dynamic>> diagnose(String text) async {
    await KnowledgeStore.load();
    final r = await resolveCode(text);
    if (r == null) {
      return {'ok': false, 'msg': '未能识别「$text」。可输入股票名称或 6 位 A 股代码（如 贵州茅台 / 600519）。'};
    }
    final code = r['code']!;
    final q = await QuoteService.quote(code);
    final px = q?['price'];
    if (q == null || px is! num || px <= 0) {
      return {
        'ok': false,
        'msg': '$code 的行情暂时取不到（东方财富 / 新浪 / 通达信都未返回）。\n'
            '这通常是手机网络问题：换个网络或稍后重试即可，不需要电脑端在线。'
      };
    }

    final localKb = KnowledgeStore.stockKb[code] is Map
        ? Map<String, dynamic>.from(KnowledgeStore.stockKb[code] as Map)
        : null;

    final qName = q['name']?.toString() ?? '';
    String name;
    if (qName.isNotEmpty) {
      name = qName;
    } else if (r['name']!.isNotEmpty) {
      name = r['name']!;
    } else if (localKb != null && (localKb['name']?.toString().isNotEmpty ?? false)) {
      name = localKb['name'].toString();
    } else {
      name = code;
    }

    final meta = <String, dynamic>{
      'pe': q['pe'],
      'pb': q['pb'],
      'total_mv': q['total_mv'],
      'float_mv': q['float_mv'],
      'industry': q['industry'] ?? '',
      'board': q['board'] ?? '',
      'turnover': q['turnover'],
      'amp': q['amp'],
    };
    final industry = meta['industry']?.toString() ?? '';

    // 三级装配：本地档案 → 联网动态画像 → 行业兜底
    Map<String, dynamic> kb;
    String mode;
    if (localKb != null) {
      kb = localKb;
      mode = 'local';
    } else {
      final dyn = await buildDynamicKb(code, name, industry, meta);
      if (dyn != null) {
        kb = dyn;
        mode = 'dynamic';
      } else {
        kb = fallbackKb(code, name, industry);
        mode = 'fallback';
      }
    }

    final indices = await QuoteService.sinaIndices([
      'sh000001', 'sz399001', 'sz399006',
      'sh000905', 'sh000852', 'sh000300',
    ]);
    final env = marketEnv(indices, q);
    final ranks = await QuoteService.sectorRank();
    final hot = ranks.$1;
    final cold = ranks.$2;
    final p1 = part1(kb, q, meta, env['note'] ?? '', env, hot, cold, ranks.$3);
    final p2 = part2(kb, q, meta);
    final p3 = part3(kb, q, meta);

    return {
      'ok': true,
      'code': code,
      'name': name,
      'kb_mode': mode,
      'resolve': r['src'],
      'quote': q,
      'extra': {
        'industry': industry,
        'board': meta['board'],
        'total_mv': yi(meta['total_mv']),
        'pe': meta['pe'],
        'pb': meta['pb'],
        'pe_level': peLevel(meta['pe'] as double?),
        'turnover': meta['turnover'],
        'mv_class': mvClass(meta['total_mv'] as double?),
      },
      'part1': p1,
      'part2': p2,
      'part3': p3,
      'kb_sources': kb['sources'],
    };
  }
}
