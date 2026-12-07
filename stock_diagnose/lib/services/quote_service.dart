import 'dart:async';
import 'dart:convert';
import 'package:http/http.dart' as http;
import 'package:fast_gbk/fast_gbk.dart';
import 'report_service.dart';

/// 行情抓取服务：通达信本地桥（局域网时更快）+ 东财/腾讯/新浪（公网兜底）。
///
/// 2026-12-06：桥与公网改为**并发竞速**，手机不在同一局域网时不再先干等 2.5 秒桥超时。
class QuoteService {
  static const _ua = 'Mozilla/5.0 (Linux; Android 12) AppleWebKit/537.36';
  static const _refer = 'https://quote.eastmoney.com/';

  // ---- 通达信本地桥（电脑上跑的 Go 服务 tdx-bridge）----
  // 走 TCP 7709/7727 二进制协议，不经公网 HTTP，不会被反爬限流。
  // 不在同一局域网 / 桥没启动时一律快速失败（2.5s），自动回退下面的公网接口。
  static String bridgeHost = ReportServer.host;
  static int bridgePort = 9010;

  static String get _bridgeBase => 'http://$bridgeHost:$bridgePort';

  /// 调桥接口，返回 data；任何异常返回 null（静默降级）。
  static Future<dynamic> _bridge(String path,
      [Map<String, String>? query]) async {
    try {
      final uri = Uri.parse('$_bridgeBase$path').replace(
          queryParameters: (query == null || query.isEmpty) ? null : query);
      final resp = await http
          .get(uri, headers: {'Accept': 'application/json'})
          .timeout(const Duration(milliseconds: 2500));
      if (resp.statusCode != 200) return null;
      final body = json.decode(utf8.decode(resp.bodyBytes));
      if (body is Map && body['ok'] == true && body.containsKey('data')) {
        return body['data'];
      }
      return null;
    } catch (_) {
      return null;
    }
  }

  /// A 股综合快照（行情 + 市值/PE/PB/换手/行业），字段与 [eastmoney] 对齐。
  static Future<Map<String, dynamic>?> tdA(String code) async {
    final d = await _bridge('/stock', {'code': code});
    if (d is! Map) return null;
    final price = _num(d['price']);
    final prev = _num(d['prev_close']);
    if (price == null || prev == null || price <= 0 || prev <= 0) return null;
    return {
      'name': d['name'] ?? code,
      'code': d['code'] ?? code,
      'price': price,
      'prev_close': prev,
      'open': _num(d['open']) ?? price,
      'high': _num(d['high']) ?? price,
      'low': _num(d['low']) ?? price,
      'volume': _num(d['volume']),
      'amount': _num(d['amount']),
      'chg': _num(d['chg']) ?? (price - prev),
      'chg_pct': _num(d['chg_pct']) ?? (prev == 0 ? 0.0 : (price - prev) / prev * 100),
      'total_mv': _num(d['total_mv']),
      'float_mv': _num(d['float_mv']),
      'industry': d['industry'] ?? '',
      'board': d['board'] ?? '',
      'pe': _num(d['pe']),
      'pb': _num(d['pb']),
      'turnover': _num(d['turnover']),
      'amp': (prev > 0 && _num(d['high']) != null && _num(d['low']) != null)
          ? ((_num(d['high'])! - _num(d['low'])!) / prev * 100)
          : null,
      'src': '通达信' ,
    };
  }

  /// 指数行情（通达信桥），结构同 [sinaIndices]。
  static Future<Map<String, Map<String, dynamic>>> tdIndices() async {
    final out = <String, Map<String, dynamic>>{};
    final d = await _bridge('/index/quote',
        {'codes': '000001,399001,399006,000905,000852,000300'});
    if (d is! List) return out;
    for (final it in d) {
      if (it is! Map) continue;
      final name = (it['name'] ?? '').toString();
      if (name.isEmpty) continue;
      out[name] = {
        'name': name,
        'price': _num(it['price']) ?? 0.0,
        'chg': _num(it['chg']) ?? 0.0,
        'chg_pct': _num(it['chg_pct']) ?? 0.0,
        'amount': _num(it['amount']) ?? 0.0,
        'date': it['date'] ?? '',
        'time': '',
      };
    }
    return out;
  }

  static double? _d100(dynamic v) {
    if (v == null) return null;
    final n = v is num ? v.toDouble() : double.tryParse(v.toString());
    return n == null ? null : n / 100.0;
  }

  /// A 股个股代码段白名单（与 diagnose.dart 的 isStockCode 保持一致）
  static const _pfx3 = {'600', '601', '603', '605', '688', '689',
      '000', '001', '002', '003', '300', '301', '920'};
  static const _pfx2 = {'43', '83', '87', '88'};

  static bool _isStockCode(String c) {
    if (!RegExp(r'^\d{6}$').hasMatch(c)) return false;
    return _pfx3.contains(c.substring(0, 3)) || _pfx2.contains(c.substring(0, 2));
  }

  static double? _num(dynamic v) {
    if (v == null) return null;
    return v is num ? v.toDouble() : double.tryParse(v.toString());
  }

  /// 并发取数：首个「非 null」结果胜出，全部失败才返回 null。
  /// 用于「局域网桥 vs 公网接口」竞速——外网时不会被桥的超时拖慢。
  static Future<T?> _firstOk<T>(List<Future<T?>> futures) {
    if (futures.isEmpty) return Future<T?>.value(null);
    final c = Completer<T?>();
    var pending = futures.length;
    for (final f in futures) {
      f.then((v) {
        if (v != null && !c.isCompleted) c.complete(v);
      }).whenComplete(() {
        pending--;
        if (pending == 0 && !c.isCompleted) c.complete(null);
      });
    }
    return c.future;
  }

  /// 东财个股行情（UTF-8 JSON），失败返回 null
  static Future<Map<String, dynamic>?> eastmoney(String code) async {
    final secid = code.startsWith('6') ? '1.$code' : '0.$code';
    final url = 'http://push2.eastmoney.com/api/qt/stock/get?secid=$secid'
        '&fields=f43,f44,f45,f46,f47,f48,f57,f58,f60,f116,f117,f127,f128,'
        'f162,f167,f168,f169,f170,f171';
    try {
      final resp = await http.get(Uri.parse(url), headers: {
        'User-Agent': _ua,
        'Referer': _refer,
      }).timeout(const Duration(seconds: 8));
      if (resp.statusCode != 200) return null;
      final d = json.decode(utf8.decode(resp.bodyBytes));
      final data = d['data'];
      if (data == null) return null;
      final price = _d100(data['f43']);
      final prev = _d100(data['f60']);
      if (price == null || prev == null || price <= 0 || prev <= 0) return null;
      final chg = price - prev;
      return {
        'name': data['f58'] ?? code,
        'code': data['f57'] ?? code,
        'price': price,
        'prev_close': prev,
        'open': _d100(data['f46']) ?? price,
        'high': _d100(data['f44']) ?? price,
        'low': _d100(data['f45']) ?? price,
        'volume': _num(data['f47']),
        'amount': _num(data['f48']),
        'chg': chg,
        'chg_pct': prev == 0 ? 0 : chg / prev * 100,
        'total_mv': _num(data['f116']),
        'float_mv': _num(data['f117']),
        'industry': data['f127'] ?? '',
        'board': data['f128'] ?? '',
        'pe': _d100(data['f162']),
        'pb': _d100(data['f167']),
        'turnover': _d100(data['f168']),
        'amp': _d100(data['f171']),
        'src': '东方财富',
      };
    } catch (_) {
      return null;
    }
  }

  /// 新浪个股行情（GBK 兜底），失败返回 null
  static Future<Map<String, dynamic>?> sina(String code) async {
    // 沪市 6 开头；北交所 4/8/9 开头（bj）；其余深市
    final mkt = code.startsWith('6')
        ? 'sh'
        : (code.startsWith('4') || code.startsWith('8') || code.startsWith('9')
            ? 'bj'
            : 'sz');
    final url = 'http://hq.sinajs.cn/list=$mkt$code';
    try {
      final resp = await http.get(Uri.parse(url), headers: {
        'User-Agent': _ua,
        'Referer': 'https://finance.sina.com.cn',
      }).timeout(const Duration(seconds: 8));
      if (resp.statusCode != 200) return null;
      final text = gbk.decode(resp.bodyBytes);
      final m = RegExp(r'="([^"]*)"').firstMatch(text);
      if (m == null) return null;
      final f = m.group(1)!.split(',');
      if (f.length < 32 || f[0].isEmpty) return null;
      final price = double.tryParse(f[3]);
      final prev = double.tryParse(f[2]);
      if (price == null || prev == null || price <= 0 || prev <= 0) return null;
      return {
        'name': f[0],
        'code': code,
        'price': price,
        'prev_close': prev,
        'open': double.tryParse(f[1]) ?? price,
        'high': double.tryParse(f[4]) ?? price,
        'low': double.tryParse(f[5]) ?? price,
        'volume': double.tryParse(f[8]),
        'amount': double.tryParse(f[9]),
        'chg': price - prev,
        'chg_pct': prev == 0 ? 0 : (price - prev) / prev * 100,
        'src': '新浪',
      };
    } catch (_) {
      return null;
    }
  }

  /// 个股行情：东财优先（估值/行业/板块只有它有）；东财失败时，
  /// 通达信桥与新浪**并发竞速**兜底（桥不可达时不会先等 2.5 秒超时）。
  ///
  /// 2026-12-05 修正：通达信的 PE/PB/行业/板块口径与东财不一致（实测 PE 最多差 48%、
  /// 银行股 PB 差 18%），所以**不能**拿它当主源，只做「东财挂了也有价」的兜底。
  static Future<Map<String, dynamic>?> quote(String code) async {
    final em = await eastmoney(code);
    if (em != null) return em;
    return _firstOk<Map<String, dynamic>>([tdA(code), sina(code)]);
  }

  /// 新浪批量指数行情（GBK/全量格式）与个股 K 线最常用的市场前缀。
  static String _symOf(String code) {
    if (code.startsWith('6')) return 'sh$code';
    if (code.startsWith('4') || code.startsWith('8') || code.startsWith('9')) {
      return 'bj$code';
    }
    return 'sz$code';
  }

  /// 日 K（新浪 JSON，个股/指数通用），返回 [{date,open,high,low,close,volume}]。
  /// 手机端独立使用，不依赖电脑端桥；失败返回空列表。
  static Future<List<Map<String, dynamic>>> kline(
    String code, {
    int count = 120,
    bool index = false,
  }) async {
    final sym = index
        ? (code.startsWith('sh') || code.startsWith('sz') ? code : 'sh$code')
        : _symOf(code);
    final url =
        'https://quotes.sina.cn/cn/api/json_v2.php/CN_MarketDataService.getKLineData'
        '?symbol=$sym&scale=240&ma=no&datalen=$count';
    try {
      final resp = await http.get(Uri.parse(url), headers: {
        'User-Agent': _ua,
        'Referer': 'https://finance.sina.com.cn',
      }).timeout(const Duration(seconds: 10));
      if (resp.statusCode != 200) return const [];
      final arr = json.decode(utf8.decode(resp.bodyBytes));
      if (arr is! List) return const [];
      final out = <Map<String, dynamic>>[];
      for (final e in arr) {
        if (e is! Map) continue;
        out.add({
          'date': (e['day'] ?? '').toString(),
          'open': double.tryParse('${e['open']}') ?? 0.0,
          'high': double.tryParse('${e['high']}') ?? 0.0,
          'low': double.tryParse('${e['low']}') ?? 0.0,
          'close': double.tryParse('${e['close']}') ?? 0.0,
          'volume': double.tryParse('${e['volume']}') ?? 0.0,
        });
      }
      return out;
    } catch (_) {
      return const [];
    }
  }

  /// 腾讯行情（GBK）：PE/PB/换手/振幅/市值。东财不可达时用于补估值字段。
  static Future<Map<String, dynamic>?> tencent(String code) async {
    try {
      final resp = await http.get(
        Uri.parse('http://qt.gtimg.cn/q=${_symOf(code)}'),
        headers: {'User-Agent': _ua, 'Referer': 'https://gu.qq.com/'},
      ).timeout(const Duration(seconds: 8));
      if (resp.statusCode != 200) return null;
      final txt = gbk.decode(resp.bodyBytes);
      final i = txt.indexOf('="');
      if (i < 0) return null;
      final f = txt.substring(i + 2).split('~');
      if (f.length < 50) return null;
      double? n(int k) => double.tryParse(f[k]);
      return {
        'pe': n(39),
        'pb': n(46),
        'turnover': n(38),
        'amp': n(43),
        'float_mv': (n(44) ?? 0) * 1e8,
        'total_mv': (n(45) ?? 0) * 1e8,
      };
    } catch (_) {
      return null;
    }
  }

  /// 批量指数行情（新浪全量格式，带日期/时间/成交额，一次请求取全）。
  /// 休市时是最近一个交易日收盘快照，开市时是最新盘中快照。
  ///
  /// 通达信桥与新浪**并发竞速**：局域网内桥一般 10~50ms 先到；
  /// 手机用 5G 时新浪约 100ms 返回，不必等桥的 2.5 秒超时。
  static Future<Map<String, Map<String, dynamic>>> sinaIndices(
      List<String> syms) async {
    final r = await _firstOk<Map<String, Map<String, dynamic>>>(<Future<
        Map<String, Map<String, dynamic>>?>>[
      tdIndices().then((m) => m.isEmpty ? null : m),
      _sinaIndicesList(syms),
    ]);
    return r ?? <String, Map<String, dynamic>>{};
  }

  static Future<Map<String, Map<String, dynamic>>?> _sinaIndicesList(
      List<String> syms) async {
    final out = <String, Map<String, dynamic>>{};
    try {
      final resp = await http.get(
        Uri.parse('http://hq.sinajs.cn/list=${syms.join(",")}'),
        headers: {
          'User-Agent': _ua,
          'Referer': 'https://finance.sina.com.cn',
        },
      ).timeout(const Duration(seconds: 8));
      if (resp.statusCode == 200) {
        final text = gbk.decode(resp.bodyBytes);
        for (final line in text.split('\n')) {
          final m = RegExp(r'hq_str_([a-z0-9]+)="([^"]*)"').firstMatch(line);
          if (m == null) continue;
          final f = m.group(2)!.split(',');
          if (f.length < 32 || f[0].isEmpty || f[3].isEmpty) continue;
          final prev = double.tryParse(f[2]) ?? 0;
          final price = double.tryParse(f[3]) ?? 0;
          final chg = prev > 0 ? price - prev : 0.0;
          out[f[0]] = {
            'name': f[0],
            'price': price,
            'chg': chg,
            'chg_pct': prev > 0 ? chg / prev * 100 : 0.0,
            'amount': double.tryParse(f[9]) ?? 0,
            'date': f[30],
            'time': f[31],
          };
        }
      }
    } catch (_) {}
    if (out.isEmpty) {
      for (final sym in syms) {
        final idx = await sinaIndex(sym);
        if (idx != null) out[idx['name'].toString()] = idx;
      }
    }
    return out.isEmpty ? null : out;
  }

  /// 新浪指数（GBK，简版兜底），返回 {name, price, chg_pct}
  static Future<Map<String, dynamic>?> sinaIndex(String sym) async {
    final url = 'http://hq.sinajs.cn/list=s_$sym';
    try {
      final resp = await http.get(Uri.parse(url), headers: {
        'User-Agent': _ua,
        'Referer': 'https://finance.sina.com.cn',
      }).timeout(const Duration(seconds: 8));
      if (resp.statusCode != 200) return null;
      final text = gbk.decode(resp.bodyBytes);
      final m = RegExp(r'="([^"]*)"').firstMatch(text);
      if (m == null) return null;
      final f = m.group(1)!.split(',');
      if (f.length < 4 || f[0].isEmpty) return null;
      return {
        'name': f[0],
        'price': double.tryParse(f[1]),
        'chg_pct': double.tryParse(f[3]),
      };
    } catch (_) {
      return null;
    }
  }

  /// 新浪行业板块涨跌（东财不稳定时的兜底源）
  static Future<(List<MapEntry<String, double>>, List<MapEntry<String, double>>)>
      _sinaSectorRank() async {
    try {
      final resp = await http.get(
        Uri.parse(
            'http://vip.stock.finance.sina.com.cn/q/view/newSinaHy.php'),
        headers: {'User-Agent': _ua, 'Referer': 'https://finance.sina.com.cn'},
      ).timeout(const Duration(seconds: 10));
      if (resp.statusCode != 200) return (<MapEntry<String, double>>[], <MapEntry<String, double>>[]);
      final text = gbk.decode(resp.bodyBytes);
      final start = text.indexOf('{');
      final end = text.lastIndexOf('}');
      if (start < 0 || end <= start) return (<MapEntry<String, double>>[], <MapEntry<String, double>>[]);
      final map = jsonDecode(text.substring(start, end + 1)) as Map;
      final rows = <MapEntry<String, double>>[];
      for (final v in map.values) {
        final f = v.toString().split(',');
        if (f.length < 6) continue;
        final c = double.tryParse(f[5]);
        if (c != null && f[1].trim().isNotEmpty) {
          rows.add(MapEntry(f[1].trim(), c));
        }
      }
      rows.sort((a, b) => b.value.compareTo(a.value));
      if (rows.isNotEmpty) {
        return (rows.take(5).toList(), rows.reversed.take(5).toList());
      }
    } catch (_) {}
    return (<MapEntry<String, double>>[], <MapEntry<String, double>>[]);
  }

  /// 东财行业板块排行单页。po=1 降序（领涨），po=0 升序（领跌）。
  static Future<List<MapEntry<String, double>>> _emSectorPage(int po) async {
    final resp = await http.get(
      Uri.parse('http://push2.eastmoney.com/api/qt/clist/get?pn=1&pz=10'
          '&po=$po&np=1&fltt=2&invt=2&fid=f3&fs=m:90+t:2&fields=f3,f12,f14'),
      headers: {'User-Agent': _ua, 'Referer': _refer},
    ).timeout(const Duration(seconds: 10));
    if (resp.statusCode != 200) return <MapEntry<String, double>>[];
    final diff = ((jsonDecode(resp.body)['data'] ??
        <String, dynamic>{})['diff'] ?? []) as List;
    final rows = <MapEntry<String, double>>[];
    for (final d in diff) {
      final v = d['f3'];
      final n = d['f14'];
      if (v is num && n is String && n.trim().isNotEmpty) {
        rows.add(MapEntry(n.trim(), v.toDouble()));
      }
    }
    rows.sort((a, b) => po == 1
        ? b.value.compareTo(a.value)
        : a.value.compareTo(b.value));
    return rows;
  }

  /// 东财行业板块涨跌幅排行（最新交易日/盘中实时），东财失败时用新浪兜底。
  /// 返回 (领涨, 领跌, 数据源)。领涨/领跌分别取降序/升序页，避免跌幅榜取到
  /// 涨幅榜尾部（仍是上涨板块）。
  ///
  /// 2026-12-06：东财与新浪**并发竞速**——东财被限流/不可达时不必先等两次超时。
  static Future<
      (
        List<MapEntry<String, double>>,
        List<MapEntry<String, double>>,
        String
      )> sectorRank() async {
    final r = await _firstOk<
        (
          List<MapEntry<String, double>>,
          List<MapEntry<String, double>>,
          String
        )>([_emSectorRank(), _sinaSector()]);
    return r ??
        (
          <MapEntry<String, double>>[],
          <MapEntry<String, double>>[],
          ''
        );
  }

  static Future<
      (
        List<MapEntry<String, double>>,
        List<MapEntry<String, double>>,
        String
      )?> _emSectorRank() async {
    for (var i = 0; i < 2; i++) {
      try {
        final hot = await _emSectorPage(1);
        final cold = await _emSectorPage(0);
        if (hot.isNotEmpty) {
          return (
            hot.take(5).toList(),
            cold.take(5).toList(),
            '东方财富行业板块'
          );
        }
      } catch (_) {}
      await Future.delayed(const Duration(milliseconds: 300));
    }
    return null;
  }

  static Future<
      (
        List<MapEntry<String, double>>,
        List<MapEntry<String, double>>,
        String
      )?> _sinaSector() async {
    final s = await _sinaSectorRank();
    if (s.$1.isNotEmpty || s.$2.isNotEmpty) {
      return (s.$1, s.$2, '新浪行业板块');
    }
    return null;
  }

  /// 东财名称联想 → 候选列表 [{name,code,market,classify}]（只收 A 股 6 位）
  static Future<List<Map<String, dynamic>>> suggestMulti(String keyword) async {
    final url = 'https://searchapi.eastmoney.com/api/suggest/get?input='
        '${Uri.encodeComponent(keyword)}'
        '&type=14&token=D43BF722C8E33BDC906FB84D85E326E8&count=20';
    try {
      final resp = await http.get(Uri.parse(url), headers: {
        'User-Agent': _ua,
        'Referer': 'https://www.eastmoney.com/',
      }).timeout(const Duration(seconds: 8));
      if (resp.statusCode != 200) return const [];
      final d = json.decode(utf8.decode(resp.bodyBytes));
      final rows = (d['QuotationCodeTable']?['Data'] as List?) ?? [];
      final out = <Map<String, dynamic>>[];
      final seen = <String>{};
      const noise = {'HKSTOCKF', 'OTCBB', 'OTCFUND', 'BK', 'BC', 'CFF', 'SF',
          'EF', 'FF', 'ZS', 'ZQ', 'HJ', 'WH', 'FUND', 'ETF', 'TRUST', '34',
          'INDEX'};
      for (final it in rows) {
        final cls = (it['Classify'] ?? '').toString();
        final code = (it['Code'] ?? '').toString().trim();
        final name = (it['Name'] ?? '').toString().trim();
        if (name.isEmpty || noise.contains(cls)) continue;
        if (_isStockCode(code)) {
          // 只收 A 股个股（沪深主板/科创板/创业板/北交所）；ETF/LOF/基金/债券排除
          if (seen.add('a$code')) {
            out.add({'name': name, 'code': code, 'market': 'a', 'classify': cls});
          }
        }
      }
      return out;
    } catch (_) {
      return const [];
    }
  }

  /// 东财名称联想 → 6 位 A 股代码（兼容旧调用）
  static Future<String?> suggest(String keyword) async {
    for (final it in await suggestMulti(keyword)) {
      if (it['market'] == 'a') return it['code'].toString();
    }
    return null;
  }
}
