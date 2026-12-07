import 'dart:async';
import 'dart:convert';
import 'package:http/http.dart' as http;

/// 电脑端报告服务：本地 HTTP（内网）与公网 COS **并发竞速**，谁先返回用谁。
///
/// 旧实现是「先等本地 4 秒，失败再等 COS 15 秒」——电脑没开或换网络时，
/// 最长要干等 4 秒才出内容。现在两边同时发，首个成功即返回：
/// 局域网内约 50~150 ms，走 COS 一般 200~600 ms，都在 1 秒内。
///
/// 报告类型：close=收盘报告 / policy=政策舆情雷达 / recommend=个股推荐。
class ReportServer {
  // 电脑端局域网 IP / 端口（可在 app 内「设置」修改，本次运行生效）
  static String host = '10.202.33.172';
  static int port = 8765;

  // 腾讯云 COS 公网地址（电脑端定时任务生成后上传）
  static const String cloudUrl =
      'https://stockdiagnose-1343929157.cos.ap-guangzhou.myqcloud.com';

  static String get baseUrl => 'http://$host:$port';

  /// 只保留最新一份的报告类型：云端只有固定名 `<type>.html`，没有按日期归档。
  /// 因此这类报告永远忽略 date，否则会去取 `recommend-20261204.html` 而 404。
  static const Set<String> latestOnly = {'recommend', 'weekly'};

  /// 本地超时：内网还连不上就说明电脑没开/不在同一网，快速放弃
  static const Duration _localTimeout = Duration(milliseconds: 900);
  /// 公网超时：给 CDN 留足余量
  static const Duration _cloudTimeout = Duration(seconds: 8);

  /// 拉取某类报告的最新 HTML（date 为空取最新，否则取该交易日/该期）。失败返回 null。
  static Future<String?> fetchHtml(String type, {String? date}) async {
    final bool useDate =
        date != null && date.isNotEmpty && !latestOnly.contains(type);
    final localPath =
        useDate ? '/report/$type?date=$date' : '/report/$type';
    final cloudFile = useDate ? '$type-$date.html' : '$type.html';
    return _firstOk(<Future<String?>>[
      _fetch('$baseUrl$localPath', _localTimeout),
      _fetch('$cloudUrl/$cloudFile', _cloudTimeout),
    ]);
  }

  /// 可查看的报告列表（收盘=上周五~本周、雷达=近5次、其余最新）。
  /// 返回 [{'date':'20261204','label':'12-04 周五'}]，失败返回空列表。
  ///
  /// 局域网与 COS 并发竞速：手机不在同一网段时不再先干等 900ms。
  static Future<List<Map<String, String>>> fetchReportList(String type) async {
    final items = await _firstOk<List<Map<String, String>>>(<Future<List<Map<String, String>>?>>[
      _fetchJson('$baseUrl/api/report_list?type=$type', _localTimeout).then((j) {
        final it = _itemsOf(j);
        return it.isEmpty ? null : it;
      }),
      _fetchJson('$cloudUrl/reports_index.json', _cloudTimeout).then((j) {
        final it = _itemsOf(j, type: type);
        return it.isEmpty ? null : it;
      }),
    ]);
    return items ?? const [];
  }

  static List<Map<String, String>> _itemsOf(dynamic obj, {String? type}) {
    List? rows;
    if (obj is Map && obj['items'] is List) {
      rows = obj['items'] as List;
    } else if (obj is Map && obj['reports'] is Map && type != null) {
      final r = (obj['reports'] as Map)[type];
      if (r is List) rows = r;
    }
    if (rows == null) return const [];
    final out = <Map<String, String>>[];
    for (final it in rows) {
      if (it is! Map) continue;
      final d = (it['date'] ?? '').toString();
      if (d.isEmpty) continue;
      out.add({'date': d, 'label': (it['label'] ?? d).toString()});
    }
    return out;
  }

  static Future<String?> _fetch(String url, Duration timeout) async {
    try {
      final resp = await http.get(Uri.parse(url)).timeout(timeout);
      if (resp.statusCode != 200) return null;
      final body = utf8.decode(resp.bodyBytes);
      return body.trimLeft().startsWith('<') ? body : null;
    } catch (_) {
      return null;
    }
  }

  /// 拉取 JSON（本地 8765 与 COS 并发竞速）。失败返回 null。
  static Future<Map<String, dynamic>?> fetchJson(
      String localPath, String cloudFile) async {
    return _firstMap(<Future<Map<String, dynamic>?>>[
      _fetchJson('$baseUrl$localPath', _localTimeout),
      _fetchJson('$cloudUrl/$cloudFile', _cloudTimeout),
    ]);
  }

  static Future<Map<String, dynamic>?> _fetchJson(String url, Duration timeout) async {
    try {
      final resp = await http.get(Uri.parse(url)).timeout(timeout);
      if (resp.statusCode != 200) return null;
      final obj = json.decode(utf8.decode(resp.bodyBytes));
      return obj is Map<String, dynamic> ? obj : null;
    } catch (_) {
      return null;
    }
  }

  /// 多个请求并发，首个「非 null」结果胜出；全部失败才返回 null。
  static Future<T?> _firstOk<T>(List<Future<T?>> futures) {
    if (futures.isEmpty) return Future<T?>.value(null);
    final completer = Completer<T?>();
    var pending = futures.length;
    for (final f in futures) {
      f.then((v) {
        if (v != null && !completer.isCompleted) completer.complete(v);
      }).whenComplete(() {
        pending--;
        if (pending == 0 && !completer.isCompleted) completer.complete(null);
      });
    }
    return completer.future;
  }

  static Future<Map<String, dynamic>?> _firstMap(
          List<Future<Map<String, dynamic>?>> futures) =>
      _firstOk<Map<String, dynamic>>(futures);

  /// 诊断知识库（个股档案 / 行业 / 名称映射），云端每日更新，app 无需重装
  static Future<Map<String, dynamic>?> fetchKnowledge() =>
      fetchJson('/api/knowledge', 'knowledge.json');

  /// 推荐池快照（云端每日更新）
  static Future<Map<String, dynamic>?> fetchPool() =>
      fetchJson('/api/pool', 'recommend_pool.json');
}
