import 'package:flutter/material.dart';
import 'report_webview.dart';

/// 政策舆情雷达页：WebView 加载完整 HTML
///
/// 内容优先走公网 COS，局域网内自动走电脑端，手机不在同一网段也能看。
class PolicyPage extends StatelessWidget {
  const PolicyPage({super.key});

  @override
  Widget build(BuildContext context) {
    return const ReportWebView(
      type: 'policy',
      emptyMsg: '暂无政策舆情。\n每天 19:15 自动更新，点右下角刷新重试。',
      heroTag: 'policy_refresh',
    );
  }
}
