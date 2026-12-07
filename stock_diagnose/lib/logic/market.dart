import '../knowledge/knowledge_store.dart';

/// 市场环境与板块温度：只做「把行情翻译成文字」，不取数。

/// 在板块排行中找个股所属行业（名称包含 / 2 字片段兜底）
MapEntry<String, double>? sectorHit(
    String industry, List<MapEntry<String, double>> rows) {
  final ind = industry.trim();
  if (ind.isEmpty || ind == '—' || ind == '未获取') return null;
  for (final r in rows) {
    final n = r.key;
    if (n == ind || n.contains(ind) || ind.contains(n)) return r;
  }
  for (final r in rows) {
    for (var i = 0; i + 2 <= ind.length; i++) {
      if (r.key.contains(ind.substring(i, i + 2))) return r;
    }
  }
  return null;
}

String sectorNote(List<MapEntry<String, double>> hot,
    List<MapEntry<String, double>> cold, String src) {
  if (hot.isEmpty && cold.isEmpty) return '板块排行未获取';
  final seg = <String>[];
  if (hot.isNotEmpty) {
    seg.add(
        '领涨 ${hot.take(3).map((e) => '${e.key} ${e.value.toStringAsFixed(2)}%').join('、')}');
  }
  if (cold.isNotEmpty) {
    seg.add(
        '领跌 ${cold.take(2).map((e) => '${e.key} ${e.value.toStringAsFixed(2)}%').join('、')}');
  }
  return seg.join('；') + (src.isEmpty ? '' : '（$src，最新时点）');
}

String mainlineHint(
    String industry,
    String name,
    List<MapEntry<String, double>> hot,
    List<MapEntry<String, double>> cold) {
  final h = sectorHit(industry, hot);
  if (h != null) {
    return '$name 所属「${h.key}」板块今日领涨（${h.value >= 0 ? '+' : ''}'
        '${h.value.toStringAsFixed(2)}%），正处在资金主线方向。';
  }
  final c = sectorHit(industry, cold);
  if (c != null) {
    return '$name 所属「${c.key}」板块今日领跌（${c.value.toStringAsFixed(2)}%），'
        '短线承压，需等资金回流。';
  }
  if (industry.isNotEmpty && industry != '—' && industry != '未获取') {
    return '$name 所属「$industry」不在今日领涨/领跌前列，'
        '跟随大盘与板块自身节奏，缺少板块级合力。';
  }
  return '$name 所属行业未获取，主线定位以板块资金流为准。';
}

/// 按最新指数行情生成「市场环境」：开市=最新盘中，休市=最近收盘。
/// 日期、涨跌幅、成交额、风格判断全部随行情走，不再用静态档案日期。
Map<String, String> marketEnv(
    Map<String, dynamic> indices, Map<String, dynamic>? q) {
  if (indices.isEmpty) {
    final mc = KnowledgeStore.marketContext;
    return {
      'date': (mc['date'] ?? '').toString(),
      'style': (mc['style'] ?? '').toString(),
      'note': '指数行情未获取，以下沿用最近收盘报告语境',
    };
  }
  final first = Map<String, dynamic>.from(
      (indices['上证指数'] ?? indices.values.first) as Map);
  final d = (first['date'] ?? q?['date'] ?? '').toString();
  final t = (first['time'] ?? q?['time'] ?? '').toString();

  final now = DateTime.now().toUtc().add(const Duration(hours: 8));
  String two(int n) => n.toString().padLeft(2, '0');
  final today = '${now.year}-${two(now.month)}-${two(now.day)}';
  var phase = '最近收盘';
  if (d == today) {
    final hm = t.length >= 5
        ? t.substring(0, 5)
        : '${two(now.hour)}:${two(now.minute)}';
    if (hm.compareTo('09:30') < 0) {
      phase = '盘前';
    } else if ((hm.compareTo('09:30') >= 0 && hm.compareTo('11:30') <= 0) ||
        (hm.compareTo('13:00') >= 0 && hm.compareTo('15:00') <= 0)) {
      phase = '盘中实时';
    } else if (hm.compareTo('11:30') > 0 && hm.compareTo('13:00') < 0) {
      phase = '午间休市';
    } else {
      phase = '收盘';
    }
  }

  var dateLabel = d;
  final dt = DateTime.tryParse(d);
  if (dt != null) {
    const wd = ['周一', '周二', '周三', '周四', '周五', '周六', '周日'];
    dateLabel = '$d（${wd[dt.weekday - 1]}）';
  }

  final parts = indices.entries.map((e) {
    final c = (e.value['chg_pct'] as num?)?.toDouble() ?? 0;
    return '${e.key} ${c >= 0 ? '+' : ''}${c.toStringAsFixed(2)}%';
  }).join('，');
  final sh = indices['上证指数'] is Map
      ? Map<String, dynamic>.from(indices['上证指数'] as Map)
      : null;
  final sz = indices['深证成指'] is Map
      ? Map<String, dynamic>.from(indices['深证成指'] as Map)
      : null;
  final amt = ((sh?['amount'] as num?)?.toDouble() ?? 0) +
      ((sz?['amount'] as num?)?.toDouble() ?? 0);
  final amtSuffix =
      (phase == '盘中实时' || phase == '午间休市') ? '（当日累计）' : '';
  final amtText = amt > 0
      ? '；两市成交约 ${(amt / 1e12).toStringAsFixed(2)} 万亿$amtSuffix'
      : '';
  final note = '$parts$amtText（$phase）';

  final hs300 = (indices['沪深300']?['chg_pct'] as num?)?.toDouble();
  final zz500 = (indices['中证500']?['chg_pct'] as num?)?.toDouble();
  final zz1000 = (indices['中证1000']?['chg_pct'] as num?)?.toDouble();
  String style;
  if (hs300 != null && zz500 != null && zz1000 != null) {
    if (zz1000 > zz500 && zz500 > hs300) {
      style = '小盘强于大盘（中证1000 > 中证500 > 沪深300），小盘/题材相对活跃';
    } else if (hs300 > zz500 && zz500 > zz1000) {
      style = '大盘权重相对抗跌（沪深300 > 中证500 > 中证1000），小盘成长承压';
    } else {
      style = '大小盘分化不明显（按上述指数涨跌幅排序）';
    }
  } else {
    style = '风格分化以指数涨跌幅为准';
  }
  return {'date': dateLabel, 'style': style, 'note': note};
}
