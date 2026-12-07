import 'dart:async';

import 'package:flutter/material.dart';
import 'package:webview_flutter/webview_flutter.dart';
import '../services/report_service.dart';

/// 通用报告页：WebView 加载电脑端完整 HTML 报告（收盘 / 政策 / 推荐 / 周策略共用）。
///
/// 2026-12-06 起支持「按日期查看」：
///  * 收盘报告：上周五 + 本周之内全部交易日
///  * 政策雷达：最近 5 次更新
///  * 个股推荐 / 周策略：只有最新一份（不显示日期条）
/// 日期条来自 `/api/report_list`（局域网）或 COS 的 `reports_index.json`。
///
/// 其它既有行为保持不变：不做定时自动刷新；手动刷新按钮 + 回前台静默补一次；
/// 深色模式给 HTML 注入暗色样式；本地与 COS 并发竞速。
class ReportWebView extends StatefulWidget {
  final String type; // close / policy / recommend / weekly
  final String emptyMsg; // 无数据时的提示
  final String heroTag; // 刷新按钮唯一 tag

  const ReportWebView({
    super.key,
    required this.type,
    required this.emptyMsg,
    required this.heroTag,
  });

  @override
  State<ReportWebView> createState() => _ReportWebViewState();
}

class _ReportWebViewState extends State<ReportWebView> with WidgetsBindingObserver {
  String? _html;
  bool _loading = true;
  String? _error;
  bool _dark = false;

  List<Map<String, String>> _dates = const [];
  String? _sel;            // 当前选中的日期（YYYYMMDD），null=最新
  bool _loadingDate = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    _load();
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    // 回到前台：静默补一次最新内容（不弹 loading，内容没变就不动）
    if (state == AppLifecycleState.resumed) _load(silent: true);
  }

  Future<void> _load({bool silent = false}) async {
    if (!silent) {
      setState(() {
        _loading = true;
        _error = null;
      });
    }
    // 1) 先取可查看的日期列表（收盘/雷达可能有多份）
    //    推荐/周策略只保留最新一份，跳过列表请求：少一次往返，也不会被历史日期带偏。
    if (ReportServer.latestOnly.contains(widget.type)) {
      _dates = const [];
      _sel = null;
    } else {
      final list = await ReportServer.fetchReportList(widget.type);
      if (!mounted) return;
      if (list.isNotEmpty) {
        _dates = list;
        final has = list.any((e) => e['date'] == _sel);
        if (!has) _sel = list.first['date'];
      } else {
        _dates = const [];
        _sel = null;
      }
    }

    // 2) 再取对应日期的 HTML
    final html = await ReportServer.fetchHtml(widget.type, date: _sel);
    if (!mounted) return;
    final valid = html != null && html.trimLeft().startsWith('<');
    if (silent) {
      if (valid && html != _html) {
        setState(() {
          _html = html;
          _error = null;
        });
      }
      return;
    }
    setState(() {
      _loading = false;
      if (valid) {
        _html = html;
        _error = null;
      } else {
        _html = null;
        _error = html == null ? widget.emptyMsg : '数据格式异常，请稍后刷新';
      }
    });
  }

  Future<void> _pick(String date) async {
    if (date == _sel || _loadingDate) return;
    setState(() {
      _sel = date;
      _loadingDate = true;
    });
    final html = await ReportServer.fetchHtml(widget.type, date: date);
    if (!mounted) return;
    setState(() {
      _loadingDate = false;
      if (html != null && html.trimLeft().startsWith('<')) {
        _html = html;
        _error = null;
      } else {
        _error = '该日期的报告未取到，请稍后重试';
      }
    });
  }

  /// 深色模式：把报告页整体转暗。
  ///
  /// 三份报告的模板各自用了一套 CSS 变量（--bg/--card/--ink/--line/--navy…），
  /// 这里一次性覆盖全部变量，再对模板里写死的浅色（#fff / #fafbfc / #111…）做点对点覆盖。
  /// 只动配色，不动任何布局与字号。
  static const String _darkCss = r'''
<style id="__app_dark">
:root{
  --bg:#12151C; --card:#1E222B; --ink:#E6E9F0; --ink2:#C3CAD6; --ink3:#9AA3B2;
  --sub:#9AA3B2; --line:#2A303B; --flat:#8A93A3;
  --up:#FF6B6B; --down:#35C48A;
  --accent:#6EA8FF; --accent-soft:#1B2433; --accent-bg:#1B2433;
  --tag-bg:#232936;
  --warn:#E0A65A; --warn-bg:#2A2213; --warnbg:#2A2213;
  --upbg:#2E1A1C; --downbg:#12251D; --grey:#9AA3B2; --greybg:#232936;
  --navy:#8FBDFF; --navy2:#6EA8FF;
}
html,body{background:#12151C !important;}
body{color:#E6E9F0 !important;}
a{color:#6EA8FF !important;}
h1,h2,h3,h4,h5,.brand{color:#E6E9F0 !important;}
.card,.item,.lead,.intel,.mini-toc,.tabs,.tab,#toc{
  background:#1E222B !important; border-color:#2A303B !important;
}
.idx,.path,.srcnote,.disclaimer,.foot,.disc{background:#1A1F28 !important; border-color:#2A303B !important;}
th,.bar button,.fold-btn,.toc-btn,.tabs-fold,.tag,.mini-toc a{
  background:#232936 !important; border-color:#2A303B !important; color:#C3CAD6 !important;
}
td,th,tr,.foot,.sec-h,.card,.item,.lead,.intel,.mini-toc,.tabs,.tab,#toc{
  border-color:#2A303B !important;
}
.muted,.src,.meta,.foot,.sub,.hint,.srcnote,.disclaimer,th,.disc p{color:#9AA3B2 !important;}
.card h2,.card h3,.item h3,.item h3 .px,.lead h3,.intel h3{color:#E6E9F0 !important;}
/* 深底 + 白字的强调块，统一换成深蓝底，避免浅蓝底配白字看不清 */
.tab.active,.bar button.on{background:#2F6BD6 !important; border-color:#2F6BD6 !important; color:#fff !important;}
.card h2 .no,.sec-h .no,.intel .num{background:#2F6BD6 !important; color:#fff !important;}
.masthead{background:linear-gradient(135deg,#16203A 0%,#1F3C7A 100%) !important;}
.badge.high{background:#3A1E20 !important; color:#FF7B7B !important;}
.badge.mid{background:#332A17 !important; color:#E0A65A !important;}
.badge.low{background:#122A20 !important; color:#35C48A !important;}
.badge.neu{background:#1B2433 !important; color:#6EA8FF !important;}
.t-ch{background:#1B2433 !important; color:#8FBDFF !important;}
.t-hi{background:#2E1A1C !important; color:#FF7B7B !important;}
.t-mid{background:#332A17 !important; color:#E0A65A !important;}
.t-lo{background:#232936 !important; color:#9AA3B2 !important;}
.t-ok{background:#122A20 !important; color:#35C48A !important;}
.note,.warn{background:#2A2213 !important; color:#E0B877 !important; border-color:#4A3A1E !important;}
/* 图表是 canvas，CSS 上不了色，整体反相 + 回旋色相即可得到等效暗色 */
.chart,.chart-sm{filter:invert(1) hue-rotate(180deg);}
</style>
''';

  static String _paint(String html, bool dark) {
    if (!dark) return html;
    final i = html.toLowerCase().indexOf('</head>');
    if (i < 0) return '<!doctype html><html><head>$_darkCss</head><body>$html</body></html>';
    return html.substring(0, i) + _darkCss + html.substring(i);
  }

  /// 日期选择条：只有存在多份报告时才显示
  Widget _dateBar() {
    final dark = _dark;
    return Container(
      height: 44,
      color: dark ? const Color(0xFF16202B) : const Color(0xFFF2F4F8),
      child: ListView.separated(
        scrollDirection: Axis.horizontal,
        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
        itemCount: _dates.length,
        separatorBuilder: (_, __) => const SizedBox(width: 6),
        itemBuilder: (ctx, i) {
          final d = _dates[i];
          final on = d['date'] == _sel;
          return GestureDetector(
            onTap: () => _pick(d['date']!),
            child: Container(
              alignment: Alignment.center,
              padding: const EdgeInsets.symmetric(horizontal: 12),
              decoration: BoxDecoration(
                color: on
                    ? (dark ? const Color(0xFF2F6BD6) : const Color(0xFF1E5AA8))
                    : (dark ? const Color(0xFF1E222B) : Colors.white),
                borderRadius: BorderRadius.circular(16),
                border: Border.all(
                  color: on
                      ? Colors.transparent
                      : (dark ? const Color(0xFF2A303B) : const Color(0xFFDDE2EA)),
                ),
              ),
              child: Text(
                d['label'] ?? d['date']!,
                style: TextStyle(
                  fontSize: 12.5,
                  fontWeight: on ? FontWeight.w600 : FontWeight.w400,
                  color: on
                      ? Colors.white
                      : (dark ? const Color(0xFF9AA3B2) : const Color(0xFF5B6472)),
                ),
              ),
            ),
          );
        },
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    _dark = Theme.of(context).brightness == Brightness.dark;

    final showBar = _dates.length > 1;

    if (_loading) {
      return const Center(child: CircularProgressIndicator());
    }
    if (_html == null) {
      return ListView(
        padding: const EdgeInsets.all(24),
        children: [
          Center(
            child: Text(
              _error ?? '暂无数据',
              textAlign: TextAlign.center,
              style: TextStyle(
                  color: Theme.of(context).colorScheme.onSurfaceVariant,
                  fontSize: 15,
                  height: 1.7),
            ),
          ),
          const SizedBox(height: 12),
          Center(
            child: OutlinedButton.icon(
              onPressed: _load,
              icon: const Icon(Icons.refresh),
              label: const Text('重试'),
            ),
          ),
        ],
      );
    }
    final controller = WebViewController()
      ..setJavaScriptMode(JavaScriptMode.unrestricted)
      ..setBackgroundColor(
          _dark ? const Color(0xFF12151C) : const Color(0xFFFFFFFF))
      ..loadHtmlString(_paint(_html!, _dark));
    return Column(
      children: [
        if (showBar) _dateBar(),
        Expanded(
          child: Stack(
            children: [
              WebViewWidget(controller: controller),
              if (_loadingDate)
                const Positioned(
                  top: 8,
                  right: 8,
                  child: SizedBox(
                    width: 18,
                    height: 18,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  ),
                ),
              Positioned(
                right: 16,
                bottom: 16,
                child: FloatingActionButton.small(
                  heroTag: widget.heroTag,
                  backgroundColor:
                      _dark ? const Color(0xFF2F6BD6) : const Color(0xFF1E5AA8),
                  foregroundColor: Colors.white,
                  onPressed: _load,
                  child: const Icon(Icons.refresh),
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }
}
