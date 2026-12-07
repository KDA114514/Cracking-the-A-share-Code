import 'package:flutter/material.dart';
import 'report_webview.dart';

/// 收盘报告页：WebView 加载完整 HTML（图表/列表/深度分析都在）
///
/// 内容优先走公网 COS，局域网内自动走电脑端，手机不在同一网段也能看。
class ClosePage extends StatelessWidget {
  const ClosePage({super.key});

  @override
  Widget build(BuildContext context) {
    return const ReportWebView(
      type: 'close',
      emptyMsg: '暂无收盘报告。\n每个交易日 19:00 自动更新，点右下角刷新重试。',
      heroTag: 'close_refresh',
    );
  }
}
