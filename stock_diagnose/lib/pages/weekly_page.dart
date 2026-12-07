import 'package:flutter/material.dart';
import 'report_webview.dart';

/// 周度策略页：每周日 19:45 生成，给出下周的进场策略（走势推演 / 进场时机 / 建仓个股）。
/// 与其它报告页一致：WebView 直接渲染电脑端生成的完整 HTML。
class WeeklyPage extends StatelessWidget {
  const WeeklyPage({super.key});

  @override
  Widget build(BuildContext context) {
    return const ReportWebView(
      type: 'weekly',
      emptyMsg: '下周策略还没生成。\n每周日 19:45 自动生成，生成后这里会显示。',
      heroTag: 'weekly_refresh',
    );
  }
}
