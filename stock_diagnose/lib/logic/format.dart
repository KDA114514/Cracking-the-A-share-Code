// 纯格式化 + 代码规则：无网络、无状态，最容易被单测覆盖的一层。

String yi(dynamic v) {
  if (v == null) return '—';
  final n = v is num ? v.toDouble() : double.tryParse(v.toString());
  return n == null ? '—' : '${(n / 1e8).toStringAsFixed(1)}亿';
}

String pct(dynamic v) {
  if (v == null) return '—';
  final n = v is num ? v.toDouble() : double.tryParse(v.toString());
  return n == null ? '—' : '${n.toStringAsFixed(2)}%';
}

String ratio(dynamic v) {
  if (v == null) return '—';
  final n = v is num ? v.toDouble() : double.tryParse(v.toString());
  return n == null ? '—' : '${(n * 100).toStringAsFixed(2)}%';
}

String shortText(String s, [int n = 12]) =>
    s.length <= n ? s : '${s.substring(0, n)}…';

String mvClass(double? mv) {
  if (mv == null) return '未知市值';
  if (mv >= 1000e8) return '大盘股';
  if (mv >= 200e8) return '中盘股';
  if (mv >= 50e8) return '中小盘';
  return '小盘股';
}

String peLevel(double? pe) {
  if (pe == null) return '未知';
  if (pe <= 0) return '亏损';
  if (pe <= 15) return '低';
  if (pe <= 30) return '中';
  if (pe <= 50) return '偏高';
  return '高';
}

String indexLink(double? mv) {
  if (mv == null) return '市值口径未获取，指数归属无法判断';
  if (mv >= 1000e8) return '沪深300 / 上证50 等大盘权重指数成分（市值口径）';
  if (mv >= 200e8) return '中证500 / 沪深300 交界，机构与量化均可能参与';
  if (mv >= 50e8) return '中证1000 / 中证500 等中小盘指数成分';
  return '小盘，指数容量有限，走势与中证1000 / 题材板块高度相关';
}

/// 只保留汉字（去掉字母/数字/标点，以及 -W/-S/-B 等后缀）
String cnOnly(String s) => s.replaceAll(RegExp(r'[^\u4e00-\u9fff]'), '');

/// 是不是 A 股个股（按真实代码段判断）。ETF/LOF/基金/债券（487001 / 510300 等）一律 false。
const _pfx3 = {'600', '601', '603', '605', '688', '689',
    '000', '001', '002', '003', '300', '301', '920'};
const _pfx2 = {'43', '83', '87', '88'};

bool isStockCode(String c) {
  if (!RegExp(r'^\d{6}$').hasMatch(c)) return false;
  return _pfx3.contains(c.substring(0, 3)) || _pfx2.contains(c.substring(0, 2));
}
