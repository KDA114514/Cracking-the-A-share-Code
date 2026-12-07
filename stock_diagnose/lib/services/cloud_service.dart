import 'dart:convert';
import 'package:http/http.dart' as http;

/// 云服务数据拉取（每日报告三模块：收盘 / 政策 / 推荐）
class CloudService {
  static const endpoint = 'https://stock-diagnose-15740.app.workbuddy.host';
  static const publishableKey =
      'wbpk_64LGJEqI25nJGSi3753R67_c7iuTVKzwsN3OzS55JO3OnijiXQfuLLS';

  /// 拉取某类型最新一条报告。失败返回 null。
  static Future<Map<String, dynamic>?> fetchLatest(String reportType) async {
    final url = '$endpoint/.cloud/database/rest/daily_reports'
        '?select=*&report_type=eq.$reportType&order=updated_at.desc&limit=1';
    try {
      final resp = await http.get(Uri.parse(url), headers: {
        'x-wb-webapp-access-key': publishableKey,
      }).timeout(const Duration(seconds: 15));
      if (resp.statusCode != 200) return null;
      final data = json.decode(utf8.decode(resp.bodyBytes));
      if (data is List && data.isNotEmpty) {
        return Map<String, dynamic>.from(data.first);
      }
      return null;
    } catch (_) {
      return null;
    }
  }

  /// 解析 content 字段（JSON 字符串）为对象；失败返回 null
  static dynamic parseContent(String? content) {
    if (content == null || content.isEmpty) return null;
    try {
      return json.decode(content);
    } catch (_) {
      return null;
    }
  }
}
