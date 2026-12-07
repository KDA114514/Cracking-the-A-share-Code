import 'dart:convert';
import 'package:flutter/services.dart';
import '../services/report_service.dart';

/// 知识库加载（assets/knowledge.json + assets/recommend_pool.json）
///
/// 内置资产只是「首次安装的兜底」，正式数据每次启动/回到前台都会从云端
/// （本地 8765 → 公网 COS）拉取并覆盖，因此安装一次 apk 后无需重装，
/// 每天都能拿到最新知识库。
class KnowledgeStore {
  static Map<String, dynamic> _kb = {};
  static Map<String, dynamic> _pool = {};
  static bool _loaded = false;
  static DateTime? _lastCloud;

  static Future<void> load() async {
    if (_loaded) return;
    _loaded = true;
    await _loadBundled();
  }

  static Future<void> _loadBundled() async {
    try {
      final kbStr = await rootBundle.loadString('assets/knowledge.json');
      _kb = json.decode(kbStr) as Map<String, dynamic>;
    } catch (_) {
      _kb = {};
    }
    try {
      final poolStr = await rootBundle.loadString('assets/recommend_pool.json');
      _pool = json.decode(poolStr) as Map<String, dynamic>;
    } catch (_) {
      _pool = {};
    }
  }

  /// 从云端拉最新知识库/推荐池，覆盖内置或上次缓存。失败保持原值。
  /// 60 秒内重复调用直接跳过，避免频繁联网。
  static Future<void> refreshFromCloud() async {
    if (_lastCloud != null &&
        DateTime.now().difference(_lastCloud!) < const Duration(seconds: 60)) {
      return;
    }
    _lastCloud = DateTime.now();
    final kb = await ReportServer.fetchKnowledge();
    if (kb != null && kb.isNotEmpty) _kb = kb;
    final pool = await ReportServer.fetchPool();
    if (pool != null && pool.isNotEmpty) _pool = pool;
  }

  static String get asof => _kb['asof']?.toString() ?? '';

  static Map<String, dynamic> get stockKb =>
      _kb['stock_kb'] is Map ? Map<String, dynamic>.from(_kb['stock_kb'] as Map) : {};

  static Map<String, dynamic> get sectorKb =>
      _kb['sector_kb'] is Map ? Map<String, dynamic>.from(_kb['sector_kb'] as Map) : {};

  static Map<String, dynamic> get nameMap =>
      _kb['name_map'] is Map ? Map<String, dynamic>.from(_kb['name_map'] as Map) : {};

  static Map<String, dynamic> get marketContext =>
      _kb['market_context'] is Map ? Map<String, dynamic>.from(_kb['market_context'] as Map) : {};

  static List get leaderMap => _kb['leader_map'] is List ? _kb['leader_map'] as List : [];

  static Map<String, dynamic> get pool => _pool;

  /// SECTOR_KB 行业口径兜底
  static Map<String, dynamic> sectorProfile(String industry) {
    final sk = sectorKb;
    if (sk.containsKey(industry)) return Map<String, dynamic>.from(sk[industry] as Map);
    for (final e in sk.entries) {
      final k = e.key;
      if (k.isNotEmpty && (k.contains(industry) || industry.contains(k))) {
        return Map<String, dynamic>.from(e.value as Map);
      }
    }
    return {
      'position': '（未收录，按通用口径）',
      'profit': '中',
      'imagination': '中',
      'stability': '中',
      'rigid': false,
      'feature': '跟随所属板块 beta',
    };
  }

  /// 行业锚定龙头
  static String leaderOf(String industry) {
    for (final e in leaderMap) {
      if (e is List && e.isNotEmpty && industry.contains(e[0].toString())) {
        return e.length > 1 ? e[1].toString() : '';
      }
    }
    return '';
  }
}
