import 'dart:convert';

import 'package:flutter/foundation.dart';
import 'package:shared_preferences/shared_preferences.dart';

/// 自选股（本地收藏，跟随推荐每日刷新买入建议）。
class FavoriteStock {
  final String code;
  final String name;

  const FavoriteStock({required this.code, required this.name});

  Map<String, dynamic> toJson() => {'code': code, 'name': name};

  static FavoriteStock fromJson(Map<String, dynamic> m) => FavoriteStock(
        code: (m['code'] ?? '').toString(),
        name: (m['name'] ?? '').toString(),
      );
}

class FavoritesStore {
  static const _key = 'favorites_v1';

  /// 收藏变化通知：推荐页监听它，收藏/删除后无需切换/重进就能刷新。
  static final ValueNotifier<int> revision = ValueNotifier<int>(0);

  static Future<List<FavoriteStock>> load() async {
    final p = await SharedPreferences.getInstance();
    final raw = p.getString(_key);
    if (raw == null || raw.isEmpty) return <FavoriteStock>[];
    try {
      final list = jsonDecode(raw);
      if (list is! List) return <FavoriteStock>[];
      return list
          .whereType<Map>()
          .map((e) => FavoriteStock.fromJson(e.cast<String, dynamic>()))
          .where((e) => e.code.isNotEmpty)
          .toList();
    } catch (_) {
      return <FavoriteStock>[];
    }
  }

  static Future<bool> contains(String code) async {
    final list = await load();
    return list.any((e) => e.code == code);
  }

  static Future<void> _write(List<FavoriteStock> list) async {
    final p = await SharedPreferences.getInstance();
    await p.setString(_key, jsonEncode(list.map((e) => e.toJson()).toList()));
    revision.value++;
  }

  /// 收藏/取消收藏，返回操作后的完整列表。
  static Future<List<FavoriteStock>> toggle(FavoriteStock s) async {
    final list = List<FavoriteStock>.of(await load());
    final idx = list.indexWhere((e) => e.code == s.code);
    if (idx >= 0) {
      list.removeAt(idx);
    } else {
      list.add(s);
    }
    await _write(list);
    return list;
  }

  /// 主动删除某只自选（推荐页的删除按钮用）。
  static Future<List<FavoriteStock>> remove(String code) async {
    final list = List<FavoriteStock>.of(await load())
      ..removeWhere((e) => e.code == code);
    await _write(list);
    return list;
  }
}
