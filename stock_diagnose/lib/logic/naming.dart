import '../knowledge/knowledge_store.dart';
import '../services/quote_service.dart';
import 'format.dart';

/// 名称/代码解析：用户输入 → A 股 6 位代码；以及搜索框候选列表。

Future<Map<String, String>?> resolveCode(String text) async {
  final t = text.trim();
  if (t.isEmpty) return null;
  // 纯数字但不是 6 位（如 00700 / 700 这类港股写法）→ 无法识别，
  // 否则会落到东财联想里被误配成 100700 之类的基金代码。
  if (RegExp(r'^\d+$').hasMatch(t) && t.length != 6) return null;
  // A股 6 位个股代码（1/2/5 开头是基金/债券/ETF，不支持）
  if (RegExp(r'^\d{6}$').hasMatch(t)) {
    if (!isStockCode(t)) return null;
    return {'code': t, 'name': '', 'src': '代码直输', 'market': 'a'};
  }
  final m = RegExp(r'(?<!\d)(\d{6})(?!\d)').firstMatch(t);
  if (m != null) return {'code': m.group(1)!, 'name': t, 'src': '文本内代码', 'market': 'a'};

  final nm = KnowledgeStore.nameMap;
  if (nm.containsKey(t) && isStockCode(nm[t].toString())) {
    return {'code': nm[t].toString(), 'name': t, 'src': '本地名称库', 'market': 'a'};
  }

  // 汉字模糊匹配（A股名称库：查询 ⊆ 名称，避免「比亚迪股份」误配 A 股「比亚迪」）
  final key = t.replaceAll(RegExp(r'[\s\*（(].*$'), '');
  final keyCn = cnOnly(key);
  if (keyCn.isNotEmpty && keyCn.length >= 2) {
    for (final e in nm.entries) {
      if (!isStockCode(e.value.toString())) continue;
      final nCn = cnOnly(e.key);
      if (nCn.isNotEmpty && nCn.contains(keyCn)) {
        return {'code': e.value.toString(), 'name': e.key, 'src': '本地名称库（汉字模糊）', 'market': 'a'};
      }
    }
  }

  // 东方财富在线检索（只认 A 股；同名优先）
  final tCn = cnOnly(t);
  final cands = await QuoteService.suggestMulti(t);
  for (final it in cands) {
    final nmCn = cnOnly(it['name']?.toString() ?? '');
    if (tCn.isNotEmpty && nmCn.isNotEmpty && nmCn == tCn) {
      return {'code': it['code'].toString(), 'name': it['name'].toString(),
              'src': '东方财富在线检索', 'market': it['market'].toString()};
    }
  }
  for (final it in cands) {
    if (it['market'] == 'a') {
      return {'code': it['code'].toString(), 'name': it['name'].toString(),
              'src': '东方财富在线检索', 'market': 'a'};
    }
  }
  return null;
}

/// 模糊搜索：返回候选列表 [{name,code,market,src,exact}]，供搜索框点选。
Future<List<Map<String, String>>> suggestCandidates(String text) async {
  final t = text.trim();
  if (t.isEmpty) return const [];
  final key = t.replaceAll(RegExp(r'[\s\*（(].*$'), '');
  final keyCn = cnOnly(key);
  final out = <Map<String, String>>[];
  final seen = <String>{};
  void add(String name, String code, String market, String src, bool exact) {
    final k = '$market$code';
    if (seen.contains(k)) return;
    seen.add(k);
    out.add({'name': name, 'code': code, 'market': market, 'src': src,
             'exact': exact ? '1' : '0'});
  }

  final nm = KnowledgeStore.nameMap;
  if (nm.containsKey(t) && isStockCode(nm[t].toString())) {
    add(t, nm[t].toString(), 'a', '本地名称库', true);
  }
  if (keyCn.isNotEmpty) {
    for (final e in nm.entries) {
      if (!isStockCode(e.value.toString())) continue;
      final nCn = cnOnly(e.key);
      if (nCn.isNotEmpty && (nCn == keyCn || (keyCn.length >= 2 && nCn.contains(keyCn)))) {
        add(e.key, e.value.toString(), 'a', '本地名称库', e.key == t);
      }
    }
  }
  for (final it in await QuoteService.suggestMulti(t)) {
    add(it['name'].toString(), it['code'].toString(), it['market'].toString(),
        '东方财富在线联想', false);
  }
  out.sort((a, b) {
    final ea = a['exact'] == '1' ? 0 : 1;
    final eb = b['exact'] == '1' ? 0 : 1;
    return ea - eb;
  });
  return out.take(10).toList();
}
