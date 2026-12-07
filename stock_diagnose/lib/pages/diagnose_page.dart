import 'dart:async';

import 'package:flutter/material.dart';
import '../theme.dart';
import '../logic/diagnose.dart';
import '../services/favorites_store.dart';

/// 诊断系统：输入名称/代码 → 三部分输出
class DiagnosePage extends StatefulWidget {
  const DiagnosePage({super.key});

  @override
  State<DiagnosePage> createState() => _DiagnosePageState();
}

class _DiagnosePageState extends State<DiagnosePage> {
  static const _titles = ['① 市场行为影响', '② 自身炒作逻辑', '③ 短线交易策略'];
  final _controller = TextEditingController();
  final Set<int> _open = <int>{}; // 默认全部折叠，只显示标题
  final List<GlobalKey> _secKeys = List.generate(3, (_) => GlobalKey());
  Map<String, dynamic>? _result;
  bool _loading = false;
  String? _error;
  bool _isFav = false;
  Timer? _debounce;
  List<Map<String, String>> _suggestions = [];

  /// 输入防抖：300ms 后模糊搜索，把多个候选结果列出来供点选
  void _onInput(String v) {
    _debounce?.cancel();
    _debounce = Timer(const Duration(milliseconds: 300), () async {
      final q = v.trim();
      if (q.isEmpty) {
        if (mounted) setState(() => _suggestions = []);
        return;
      }
      final list = await DiagnoseLogic.suggestCandidates(q);
      if (mounted) setState(() => _suggestions = list);
    });
  }

  void _pick(Map<String, String> c) {
    _controller.text = c['name'] ?? '';
    setState(() => _suggestions = []);
    _run(c['code'] ?? c['name'] ?? '');
  }

  /// 点顶部目录：展开对应分区并滚动到位
  void _jumpTo(int i) {
    setState(() => _open.add(i));
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final ctx = _secKeys[i].currentContext;
      if (ctx != null) {
        Scrollable.ensureVisible(ctx,
            duration: const Duration(milliseconds: 300), alignment: 0.05);
      }
    });
  }

  @override
  void dispose() {
    _controller.dispose();
    _debounce?.cancel();
    super.dispose();
  }

  Future<void> _run([String? preset]) async {
    final q = preset ?? _controller.text.trim();
    if (q.isEmpty) return;
    if (preset != null) _controller.text = preset;
    setState(() {
      _loading = true;
      _result = null;
      _error = null;
    });
    try {
      final r = await DiagnoseLogic.diagnose(q);
      if (!mounted) return;
      setState(() {
        _loading = false;
        if (r['ok'] == true) {
          _result = r;
          _open.clear();
        } else {
          _error = r['msg']?.toString() ?? '诊断失败';
        }
      });
      if (r['ok'] == true) {
        final fav = await FavoritesStore.contains(r['code'].toString());
        if (mounted) setState(() => _isFav = fav);
      }
    } catch (e) {
      // 防止任何异常让页面卡在 loading、不出结果
      if (!mounted) return;
      setState(() {
        _loading = false;
        _result = null;
        _error = '诊断出错：${e.toString()}';
      });
    }
  }

  Future<void> _toggleFav() async {
    final d = _result;
    if (d == null) return;
    final code = d['code'].toString();
    final name = d['name'].toString();
    try {
      final list = await FavoritesStore.toggle(FavoriteStock(code: code, name: name));
      if (!mounted) return;
      setState(() => _isFav = list.any((e) => e.code == code));
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(
        content: Text(_isFav ? '已收藏：到「推荐」页看每日买入建议' : '已取消收藏'),
        duration: const Duration(seconds: 2),
      ));
    } catch (e) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(
        content: Text('收藏失败：$e'),
        duration: const Duration(seconds: 3),
      ));
    }
  }

  Color _chgColor(double c) =>
      c >= 0 ? AppColors.up : AppColors.down;

  @override
  Widget build(BuildContext context) {
    return ListView(
      padding: const EdgeInsets.all(12),
      children: [
        Card(
          child: Padding(
            padding: const EdgeInsets.all(12),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    Expanded(
                      child: TextField(
                        controller: _controller,
                        decoration: const InputDecoration(
                          hintText: '输入股票名称或代码，如 招商银行 / 600036',
                          border: OutlineInputBorder(),
                          isDense: true,
                        ),
                        onChanged: _onInput,
                        onSubmitted: (_) => _run(),
                      ),
                    ),
                    const SizedBox(width: 8),
                    FilledButton(onPressed: () => _run(), child: const Text('诊断')),
                  ],
                ),
                const SizedBox(height: 8),
                Wrap(
                  spacing: 6,
                  runSpacing: 4,
                  children: [
                    for (final n in ['通富微电', '泛微网络', '招商银行', '浪潮信息', '宁德时代'])
                      ActionChip(label: Text(n), onPressed: () => _run(n)),
                  ],
                ),
                if (_suggestions.isNotEmpty) ...[
                  const SizedBox(height: 8),
                  Text('匹配到多个结果，请选择：',
                      style: TextStyle(fontSize: 12, color: AppColors.textSecondary)),
                  const SizedBox(height: 6),
                  Wrap(
                    spacing: 8,
                    runSpacing: 6,
                    children: [
                      for (final c in _suggestions)
                        ActionChip(
                          avatar: Text('A',
                              style: TextStyle(
                                  fontSize: 11,
                                  color: AppColors.primary)),
                          label: Text(
                            '${c['name']} ${c['code']}',
                            style: const TextStyle(fontSize: 12.5),
                          ),
                          onPressed: () => _pick(c),
                        ),
                    ],
                  ),
                ],
              ],
            ),
          ),
        ),
        if (_loading)
          const Padding(
            padding: EdgeInsets.all(20),
            child: Center(child: CircularProgressIndicator()),
          ),
        if (_error != null)
          Padding(
            padding: const EdgeInsets.all(12),
            child: Text(_error!, style: const TextStyle(color: Colors.grey)),
          ),
        if (_result != null) ..._buildResult(_result!),
        const SizedBox(height: 8),
        const Text(
          '免责声明：以上内容基于公开数据和量化分析，仅供参考，不构成投资建议。'
          '市场有风险，投资需谨慎。',
          style: TextStyle(fontSize: 11, color: Colors.grey),
        ),
      ],
    );
  }

  List<Widget> _buildResult(Map<String, dynamic> d) {
    final q = d['quote'] is Map ? Map<String, dynamic>.from(d['quote'] as Map) : null;
    final extra = d['extra'] is Map ? Map<String, dynamic>.from(d['extra'] as Map) : <String, dynamic>{};
    final modeText = d['kb_mode'] == 'dynamic'
        ? '个股级画像（联网动态抓取）'
        : (d['kb_mode'] == 'local' ? '个股级深度档案（本地知识库）' : '行业口径推演');

    final header = Card(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(16, 16, 16, 16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text('${d['name']}（${d['code']}）',
                      style: TextStyle(
                          fontSize: 18,
                          fontWeight: FontWeight.bold,
                          color: AppColors.textPrimary)),
                ),
                IconButton(
                  tooltip: _isFav ? '取消收藏' : '收藏（自选）',
                  visualDensity: VisualDensity.compact,
                  icon: Icon(_isFav ? Icons.star : Icons.star_border,
                      color: _isFav ? AppColors.warn : AppColors.textSecondary),
                  onPressed: _toggleFav,
                ),
                Text(
                  _isFav ? '已收藏' : '收藏',
                  style: TextStyle(
                      fontSize: 12,
                      color: _isFav ? AppColors.warn : AppColors.textSecondary),
                ),
              ],
            ),
            if (q != null) ...[
              const SizedBox(height: 8),
              Text(
                '现价 ${(q['price'] as num).toStringAsFixed(2)} 元　'
                '${(q['chg'] as num) >= 0 ? '+' : ''}${(q['chg'] as num).toStringAsFixed(2)}　'
                '${(q['chg_pct'] as num) >= 0 ? '+' : ''}${(q['chg_pct'] as num).toStringAsFixed(2)}%',
                style: TextStyle(
                    color: _chgColor((q['chg'] as num).toDouble()),
                    fontWeight: FontWeight.w600,
                    fontSize: 16),
              ),
            ],
            const SizedBox(height: 10),
            Text(
              '行业 ${extra['industry'] ?? '—'}　|　总市值 ${extra['total_mv'] ?? '—'}（${extra['mv_class'] ?? '—'}）\n'
              'PE ${extra['pe'] ?? '—'}（${extra['pe_level'] ?? '—'}）　|　PB ${extra['pb'] ?? '—'}',
              style: TextStyle(fontSize: 13, color: AppColors.textSecondary, height: 1.6),
            ),
            const SizedBox(height: 4),
            Text(
                '识别：${d['resolve'] ?? '—'}　|　档案：$modeText　|　行情：${q?['src'] ?? '—'}',
                style: TextStyle(fontSize: 12, color: AppColors.textSecondary)),
          ],
        ),
      ),
    );

    return [
      header,
      // 顶部目录速达
      Card(
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
          child: Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              for (int i = 0; i < _titles.length; i++)
                ActionChip(
                  avatar: Icon(Icons.keyboard_arrow_down,
                      size: 18, color: AppColors.primary),
                  label: Text(_titles[i],
                      style: TextStyle(fontSize: 12.5, color: AppColors.primary)),
                  backgroundColor: AppColors.divider,
                  side: BorderSide(color: AppColors.divider),
                  onPressed: () => _jumpTo(i),
                ),
            ],
          ),
        ),
      ),
      _partCard(0, _titles[0], d['part1']),
      _partCard(1, _titles[1], d['part2']),
      _partCard(2, _titles[2], d['part3']),
    ];
  }

  /// 可折叠分区：默认只显示标题，点标题展开/收起
  Widget _partCard(int idx, String title, dynamic lines) {
    final list = lines is List ? lines : <dynamic>[];
    final open = _open.contains(idx);
    return Card(
      key: _secKeys[idx],
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          InkWell(
            onTap: () => setState(() {
              if (open) {
                _open.remove(idx);
              } else {
                _open.add(idx);
              }
            }),
            borderRadius: BorderRadius.circular(16),
            child: Padding(
              padding: const EdgeInsets.fromLTRB(16, 14, 12, 14),
              child: Row(
                children: [
                  Expanded(child: Text(title, style: titleStyle)),
                  Icon(open ? Icons.expand_less : Icons.expand_more,
                      color: AppColors.textSecondary),
                ],
              ),
            ),
          ),
          if (open)
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 0, 16, 16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const Divider(height: 1),
                  const SizedBox(height: 12),
                  for (final l in list)
                    Padding(
                      padding: const EdgeInsets.only(bottom: 12),
                      child: SelectableText(l.toString(), style: bodyStyle),
                    ),
                ],
              ),
            ),
        ],
      ),
    );
  }
}
