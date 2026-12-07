import '../knowledge/knowledge_store.dart';
import 'constants.dart';
import 'format.dart';
import 'market.dart';

/// 诊断三段式输出：只负责排版文字，不取数、不改状态。

List<String> part1(
    Map<String, dynamic> kb,
    Map<String, dynamic>? q,
    Map<String, dynamic> meta,
    String marketNote,
    Map<String, String> env,
    List<MapEntry<String, double>> hot,
    List<MapEntry<String, double>> cold,
    String sectorSrc) {
  final name = kb['name'].toString();
  final industry = meta['industry']?.toString() ?? '';
  return [
    '【市场环境】${env['date'] ?? ''} $marketNote；${env['style'] ?? ''}。',
    '【板块温度】${sectorNote(hot, cold, sectorSrc)}。',
    '【主线定位】${mainlineHint(industry, name, hot, cold)}',
    '【个股当日】${qSnapshot(q, meta)}。行业 ${industry.isNotEmpty ? industry : '—'}，'
        '总市值 ${yi(meta['total_mv'])}（${mvClass(meta['total_mv'] as double?)}）、'
        'PE ${meta['pe'] ?? '—'}（${peLevel(meta['pe'] as double?)}水位）。',
  ];
}

List<String> part2(Map<String, dynamic> kb, Map<String, dynamic>? q, Map<String, dynamic> meta) {
  final L = <String>[
    '【一句话本质】${kb['one_liner']}',
    '【标签】${kb['tag']}',
    '【产业链】${kb['chain']}',
    '【利润空间】${kb['profit']}',
    '【想象力】${kb['imagination']}',
    '【客户/股东】${kb['anchor']}',
  ];
  final drivers = (kb['driver'] as List?) ?? [];
  L.add('【驱动】' + drivers.asMap().entries.map((e) => '（${e.key + 1}）${e.value}。').join());
  L.add('【明牌度】${kb['bright']}');
  L.add('【弹性】${kb['elasticity']}');
  L.add('【指数关联】${kb['index_link']}');
  L.add('【资金参与】${kb['capital']}');
  L.add('【板块位置】${kb['peer']}');
  L.add('【估值位置】${kb['position']}${q != null ? ' 实时：${qSnapshot(q, meta)}。' : ''}');
  final risks = (kb['risk'] as List?) ?? [];
  L.add('【风险】' + risks.asMap().entries.map((e) => '（${e.key + 1}）${e.value}。').join());
  final sources = (kb['sources'] as List?) ?? [];
  L.add('【来源】${sources.join('；')}（数据截止 ${KnowledgeStore.asof}）');
  return L;
}

List<String> part3(Map<String, dynamic> kb, Map<String, dynamic>? q, Map<String, dynamic> meta) {
  final chg = q?['chg_pct'] as double?;
  String pos, posNote;
  if (chg == null) {
    pos = '无法判定（实时行情未获取）';
    posNote = '请以行情终端确认位置后再套用下方情景。';
  } else if (chg >= 6) {
    pos = '强势启动 / 接近高位加速';
    posNote = '远离 5 日线且放量，追高赔率变差，重点是次日承接。';
  } else if (chg >= 2) {
    pos = '偏强启动（趋势中继或右侧确认）';
    posNote = '需确认放量突破与板块资金同步净流入。';
  } else if (chg > -2) {
    pos = '震荡整固 / 方向未明';
    posNote = '正常换手，不宜无信号加仓。';
  } else {
    pos = '走弱 / 下跌反抽待验证';
    posNote = '5 日线下方无量的反弹通常是反抽而非反转。';
  }

  final hi = (q != null && q['high'] != null) ? (q['high'] as num).toStringAsFixed(2) : '今日高点';
  final lo = (q != null && q['low'] != null) ? (q['low'] as num).toStringAsFixed(2) : '今日低点';
  final risks = (kb['risk'] as List?) ?? [];

  return [
    '【当前位置】$pos。$posNote',
    '【策略基调】${kb['strategy']}',
    '【估值约束】PE ${meta['pe'] ?? '—'}（${peLevel(meta['pe'] as double?)}）、'
        '总市值 ${yi(meta['total_mv'])}（${mvClass(meta['total_mv'] as double?)}）、'
        '行业 ${meta['industry'] ?? '—'}。',
    '【强势延续】放量站稳 $hi 上方且板块资金续净流入 → 持仓续持，空仓只用 10-20% 试错仓参与，'
        '止损放 $lo 或 5 日线；换手 >15% 且放量滞涨先减一半。',
    '【震荡整固】缩量横盘、不破 $lo → 维持底仓，以 5/10 日线为生命线；'
        '连续 3-5 日不涨（时间止损）则降仓换主线。',
    '【走弱破位】放量跌破 $lo，或催化证伪/板块转弱/锚定龙头负反馈 → '
        '短线离场，等回踩 MA20/MA60 再评估；不补仓摊薄。',
    '【分仓】试错 10-20% → 确认 +20-30% → 加仓 +20-30%；重仓 >70% 仅「极强势 + 大盘支持」同时成立才考虑。',
    '【失效】' + risks.take(3).toList().asMap().entries.map((e) => '（${e.key + 1}）${e.value}；').join() +
        '或板块资金持续净流出、锚定龙头负反馈。任一触发按走弱破位处理。',
    disclaimer,
  ];
}

String qSnapshot(Map<String, dynamic>? q, Map<String, dynamic> meta) {
  if (q == null) return '实时行情未获取（非交易时段或接口限流），价格判断请以行情终端为准。';
  final price = (q['price'] as num).toStringAsFixed(2);
  final chg = q['chg'] as num;
  final chgPct = (q['chg_pct'] as num).toStringAsFixed(2);
  final prev = (q['prev_close'] as num).toStringAsFixed(2);
  final open = (q['open'] as num).toStringAsFixed(2);
  final high = q['high'] != null ? (q['high'] as num).toStringAsFixed(2) : '—';
  final low = q['low'] != null ? (q['low'] as num).toStringAsFixed(2) : '—';
  final amount = yi(q['amount']);
  final turn = meta['turnover'] as double?;
  final turnStr = turn != null ? '，换手率 ${turn.toStringAsFixed(2)}%' : '';
  return '现价 $price 元（${chg >= 0 ? '+' : ''}${chg.toStringAsFixed(2)} / '
      '${chgPct.startsWith('-') ? chgPct : '+$chgPct'}%），昨收 $prev、今开 $open，'
      '最高/最低 $high/$low，成交额 $amount$turnStr';
}
