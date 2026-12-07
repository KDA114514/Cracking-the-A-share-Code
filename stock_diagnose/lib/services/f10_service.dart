import 'dart:convert';
import 'dart:io';
import 'package:http/http.dart' as http;

/// 东方财富 F10 抓取服务（全部 UTF-8 JSON，部分 gzip 压缩）
class F10Service {
  static const _ua = 'Mozilla/5.0 (Linux; Android 12) AppleWebKit/537.36';
  static const _refer = 'https://emweb.securities.eastmoney.com/';

  /// code → 600036.SH / 000977.SZ / 8xxxxx.BJ
  static String secucodeOf(String code) {
    if (code.startsWith('6')) return '$code.SH';
    if (code.startsWith('4') || code.startsWith('8') || code.startsWith('9')) return '$code.BJ';
    return '$code.SZ';
  }

  /// code → SH600036 / SZ000977 / BJ8xxxxx
  static String _emwebCode(String code) {
    final pre = code.startsWith('6')
        ? 'SH'
        : (code.startsWith('4') || code.startsWith('8') || code.startsWith('9') ? 'BJ' : 'SZ');
    return '$pre$code';
  }

  static Map<String, dynamic> _decode(http.Response resp) {
    List<int> bytes = resp.bodyBytes;
    if (bytes.length > 2 && bytes[0] == 0x1f && bytes[1] == 0x8b) {
      bytes = gzip.decode(bytes);
    }
    return json.decode(utf8.decode(bytes));
  }

  static Future<Map<String, dynamic>> _emweb(String path, String code) async {
    try {
      final url = 'https://emweb.securities.eastmoney.com/PC_HSF10/$path/PageAjax?code=${_emwebCode(code)}';
      final resp = await http.get(Uri.parse(url), headers: {
        'User-Agent': _ua,
        'Referer': _refer,
      }).timeout(const Duration(seconds: 8));
      if (resp.statusCode != 200) return {};
      return _decode(resp);
    } catch (_) {
      return {};
    }
  }

  static Future<List> _datacenter(String report, String code, int ps, String sort) async {
    final filt = '(SECUCODE="${secucodeOf(code)}")';
    final url = 'https://datacenter.eastmoney.com/securities/api/data/v1/get'
        '?reportName=$report&columns=ALL&filter=${Uri.encodeComponent(filt)}'
        '&pageNumber=1&pageSize=$ps&source=HSF10&client=PC'
        '&sortTypes=-1&sortColumns=$sort';
    try {
      final resp = await http.get(Uri.parse(url), headers: {
        'User-Agent': _ua,
        'Referer': _refer,
      }).timeout(const Duration(seconds: 8));
      if (resp.statusCode != 200) return [];
      final d = json.decode(utf8.decode(resp.bodyBytes));
      final r = d['result'];
      if (r is Map) return (r['data'] as List?) ?? [];
      return [];
    } catch (_) {
      return [];
    }
  }

  /// 公司资料 / 简介 / 经营范围 / 行业
  static Future<Map<String, dynamic>> survey(String code) async {
    final d = await _emweb('CompanySurvey', code);
    final list = (d['jbzl'] as List?) ?? [];
    final jbzl = list.isNotEmpty ? (list.first as Map<String, dynamic>) : <String, dynamic>{};
    return {
      'org_name': jbzl['ORG_NAME'],
      'profile': (jbzl['ORG_PROFILE'] ?? '').toString().trim(),
      'scope': (jbzl['BUSINESS_SCOPE'] ?? '').toString().trim(),
      'industry': jbzl['EM2016'] ?? '',
      'chairman': jbzl['CHAIRMAN'] ?? '',
      'legal': jbzl['LEGAL_PERSON'] ?? '',
      'emp_num': jbzl['EMP_NUM'] ?? '',
      'list_date': jbzl['LISTING_DATE'] ?? '',
    };
  }

  /// 主营构成（按产品/业务）+ 经营评述
  static Future<Map<String, dynamic>> business(String code) async {
    final d = await _emweb('BusinessAnalysis', code);
    final zygcfx = (d['zygcfx'] as List?) ?? [];
    final jypsList = (d['jyps'] as List?) ?? [];
    final review = jypsList.isNotEmpty
        ? ((jypsList.first as Map<String, dynamic>)['BUSINESS_REVIEW'] ?? '').toString().trim()
        : '';

    final items = <Map<String, dynamic>>[];
    if (zygcfx.isNotEmpty) {
      String? latest;
      for (final z in zygcfx) {
        final t = (z as Map<String, dynamic>)['REPORT_DATE']?.toString();
        if (t != null && (latest == null || t.compareTo(latest) > 0)) latest = t;
      }
      final cur = zygcfx.where((z) => (z as Map<String, dynamic>)['REPORT_DATE']?.toString() == latest).toList();
      // 只取「按产品/业务」分类 MAINOP_TYPE=='2'，排除行业大类 '1' 与地区 '3'
      var biz = cur.where((z) => (z as Map<String, dynamic>)['MAINOP_TYPE']?.toString() == '2').toList();
      if (biz.isEmpty) {
        biz = cur.where((z) => (z as Map<String, dynamic>)['MAINOP_TYPE']?.toString() == '1').toList();
      }
      if (biz.isEmpty) biz = cur;
      final seen = <String, Map<String, dynamic>>{};
      for (final z in biz) {
        final m = z as Map<String, dynamic>;
        final n = m['ITEM_NAME']?.toString();
        if (n != null && n.isNotEmpty && !seen.containsKey(n)) seen[n] = m;
      }
      final sorted = seen.values.toList()
        ..sort((a, b) => (_num(b['MBI_RATIO']) ?? 0).compareTo(_num(a['MBI_RATIO']) ?? 0));
      for (final z in sorted.take(5)) {
        items.add({
          'name': z['ITEM_NAME'],
          'ratio': z['MBI_RATIO'],
          'gpm': z['GROSS_RPOFIT_RATIO'],
        });
      }
    }
    return {'items': items, 'review': review};
  }

  /// 核心题材 + 所属板块
  static Future<Map<String, dynamic>> concept(String code) async {
    final d = await _emweb('CoreConception', code);
    final boards = <String>[];
    for (final x in (d['ssbk'] as List?) ?? []) {
      final b = (x as Map<String, dynamic>)['BOARD_NAME'];
      if (b != null) boards.add(b.toString());
    }
    final topics = <String>[];
    for (final x in (d['hxtc'] as List?) ?? []) {
      final k = (x as Map<String, dynamic>)['KEYWORD'];
      if (k != null && k.toString() != '经营范围') topics.add(k.toString());
    }
    return {'boards': boards, 'topics': topics};
  }

  /// 财务主指标
  static Future<Map<String, dynamic>> finance(String code) async {
    final data = await _datacenter('RPT_F10_FINANCE_MAINFINADATA', code, 2, 'REPORT_DATE');
    if (data.isEmpty) return {};
    final r = data.first as Map<String, dynamic>;
    return {
      'report_date': r['REPORT_DATE_NAME'],
      'revenue': r['TOTALOPERATEREVE'],
      'net_profit': r['PARENTNETPROFIT'],
      'rev_yoy': r['TOTALOPERATEREVETZ'],
      'np_yoy': r['PARENTNETPROFITTZ'],
      'gpm': r['XSMLL'],
      'npm': r['XSJLL'],
      'roe': r['ROEJQ'],
      'debt_ratio': r['ZCFZL'],
      'eps': r['EPSJB'],
      'bps': r['BPS'],
    };
  }

  /// 十大股东 + 机构持仓 + 股东集中度
  static Future<Map<String, dynamic>> shareholder(String code) async {
    final d = await _emweb('ShareholderResearch', code);
    final sdgd = (d['sdgd'] as List?) ?? [];
    final holders = <Map<String, dynamic>>[];
    for (final x in sdgd) {
      final m = x as Map<String, dynamic>;
      final nm = (m['HOLDER_NAME'] ?? '').toString();
      if (nm.contains('香港中央结算') || nm.toUpperCase().contains('HKSCC')) continue;
      holders.add({'name': nm, 'ratio': m['HOLD_NUM_RATIO'], 'rank': m['HOLDER_RANK']});
      if (holders.length >= 5) break;
    }
    Map<String, dynamic>? org;
    for (final x in (d['jgcc'] as List?) ?? []) {
      if ((x as Map<String, dynamic>)['ORG_TYPE']?.toString() == '00') {
        org = x;
        break;
      }
    }
    final gdrsList = (d['gdrs'] as List?) ?? [];
    final gdrs = gdrsList.isNotEmpty ? (gdrsList.first as Map<String, dynamic>) : <String, dynamic>{};
    return {
      'holders': holders,
      'org_num': org?['TOTAL_ORG_NUM'],
      'org_ratio': org?['TOTAL_SHARES_RATIO'],
      'holder_num': gdrs['HOLDER_TOTAL_NUM'],
      'focus': gdrs['HOLD_FOCUS'],
    };
  }

  static double? _num(dynamic v) {
    if (v == null) return null;
    return v is num ? v.toDouble() : double.tryParse(v.toString());
  }
}
