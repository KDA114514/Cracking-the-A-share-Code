import 'dart:async';
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../logic/diagnose.dart';
import '../logic/optimizer.dart' as opt;
import '../logic/portfolio.dart' as engine;
import '../theme.dart';

/// 持仓评估（纯手机端）：名字模糊搜索 → 手数/成本 → 本地评估。
/// 不依赖电脑端，也不需要任何第三方登录。
class PortfolioPage extends StatefulWidget {
  const PortfolioPage({super.key});

  @override
  State<PortfolioPage> createState() => _PortfolioPageState();
}

class _Holding {
  String code;
  String name;
  double lots;
  double? cost;

  _Holding({required this.code, required this.name, required this.lots, this.cost});

  Map<String, dynamic> toJson() => {
        'code': code,
        'name': name,
        'lots': lots,
        'cost': cost,
      };

  static _Holding fromJson(Map<String, dynamic> m) => _Holding(
        code: (m['code'] ?? '').toString(),
        name: (m['name'] ?? '').toString(),
        lots: (m['lots'] as num?)?.toDouble() ?? 0,
        cost: (m['cost'] as num?)?.toDouble(),
      );
}

class _PortfolioPageState extends State<PortfolioPage> {
  static const _prefsKey = 'portfolio_v1';

  final _searchCtrl = TextEditingController();
  final _cashCtrl = TextEditingController();
  final List<_Holding> _holdings = [];
  List<Map<String, String>> _suggestions = const [];
  Timer? _debounce;

  bool _loading = false;
  String? _error;
  Map<String, dynamic>? _data;
  Map<String, dynamic>? _optimizeData;
  List<Map<String, dynamic>> _history = [];

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _debounce?.cancel();
    _searchCtrl.dispose();
    _cashCtrl.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    final p = await SharedPreferences.getInstance();
    final histRaw = p.getString('portfolio_history_v1');
    if (histRaw != null && histRaw.isNotEmpty) {
      try {
        final list = jsonDecode(histRaw);
        if (list is List && mounted) {
          setState(() => _history = list.whereType<Map>().map((e) => e.cast<String, dynamic>()).toList());
        }
      } catch (_) {}
    }
    final raw = p.getString(_prefsKey);
    if (raw == null || raw.isEmpty) return;
    try {
      final obj = jsonDecode(raw);
      if (obj is! Map) return;
      final list = (obj['holdings'] as List?) ?? [];
      final hold = list
          .whereType<Map>()
          .map((e) => _Holding.fromJson(e.cast<String, dynamic>()))
          .toList();
      final cash = (obj['cash'] ?? '').toString();
      if (!mounted) return;
      setState(() {
        _holdings
          ..clear()
          ..addAll(hold);
        _cashCtrl.text = cash;
      });
    } catch (_) {}
  }

  Future<void> _save() async {
    final p = await SharedPreferences.getInstance();
    await p.setString(
      _prefsKey,
      jsonEncode({
        'cash': _cashCtrl.text.trim(),
        'holdings': _holdings.map((e) => e.toJson()).toList(),
      }),
    );
  }

  Future<void> _saveHistory() async {
    final p = await SharedPreferences.getInstance();
    await p.setString('portfolio_history_v1', jsonEncode(_history));
  }

  void _onSearch(String v) {
    _debounce?.cancel();
    if (v.trim().isEmpty) {
      setState(() => _suggestions = const []);
      return;
    }
    _debounce = Timer(const Duration(milliseconds: 300), () async {
      final list = await DiagnoseLogic.suggestCandidates(v.trim());
      if (mounted) setState(() => _suggestions = list);
    });
  }

  Future<void> _editDialog({_Holding? initial, String? code, String? name}) async {
    final lotsCtrl = TextEditingController(text: (initial?.lots ?? 1).toStringAsFixed(0));
    final costCtrl =
        TextEditingController(text: initial?.cost == null ? '' : initial!.cost!.toStringAsFixed(2));
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(initial == null ? '添加持仓' : '修改持仓'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('${name ?? initial?.name}（${code ?? initial?.code}）',
                style: TextStyle(fontSize: 13, color: AppColors.textSecondary)),
            const SizedBox(height: 12),
            TextField(
              controller: lotsCtrl,
              keyboardType: const TextInputType.numberWithOptions(decimal: true),
              decoration: const InputDecoration(
                labelText: '手数（1 手 = 100 股）',
                border: OutlineInputBorder(),
                isDense: true,
              ),
            ),
            const SizedBox(height: 10),
            TextField(
              controller: costCtrl,
              keyboardType: const TextInputType.numberWithOptions(decimal: true),
              decoration: const InputDecoration(
                labelText: '成本价（元/股，可留空）',
                border: OutlineInputBorder(),
                isDense: true,
              ),
            ),
          ],
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(ctx, false), child: const Text('取消')),
          TextButton(onPressed: () => Navigator.pop(ctx, true), child: const Text('保存')),
        ],
      ),
    );
    if (ok != true) return;
    final lots = double.tryParse(lotsCtrl.text.trim()) ?? 0;
    if (lots <= 0) return;
    final cost = double.tryParse(costCtrl.text.trim());
    final newCode = (code ?? '').trim();
    if (initial == null && newCode.isEmpty) return;
    setState(() {
      if (initial == null) {
        _holdings.add(_Holding(code: newCode, name: name ?? newCode, lots: lots, cost: cost));
      } else {
        initial.lots = lots;
        initial.cost = cost;
      }
      _data = null;
      _optimizeData = null;
      _error = null;
    });
    _searchCtrl.clear();
    setState(() => _suggestions = const []);
    await _save();
  }

  Future<void> _remove(int i) async {
    setState(() {
      _holdings.removeAt(i);
      _data = null;
      _optimizeData = null;
    });
    await _save();
  }

  Future<void> _run() async {
    if (_holdings.isEmpty) {
      setState(() => _error = '先加至少一只持仓');
      return;
    }
    setState(() {
      _loading = true;
      _error = null;
      _data = null;
      _optimizeData = null;
    });
    try {
      final cash = double.tryParse(_cashCtrl.text.trim()) ?? 0;
      final raw = _holdings
          .map((h) => {'code': h.code, 'name': h.name, 'lots': h.lots, 'cost': h.cost})
          .toList();
      final r = await engine.analyze(raw, cash);
      if (!mounted) return;
      setState(() {
        _loading = false;
        _data = r;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _loading = false;
        _error = '评估失败：行情接口暂时不可用，请稍后重试';
      });
    }
  }

  Future<double?> _askAvailable() async {
    final ctrl = TextEditingController(text: '0');
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('还有多少资金用于调仓/建仓？'),
        content: TextField(
          controller: ctrl,
          autofocus: true,
          keyboardType: const TextInputType.numberWithOptions(decimal: true),
          decoration: const InputDecoration(
            labelText: '新增资金（元）',
            hintText: '没有就填 0',
            border: OutlineInputBorder(),
            isDense: true,
          ),
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(ctx, false), child: const Text('取消')),
          TextButton(onPressed: () => Navigator.pop(ctx, true), child: const Text('生成建议')),
        ],
      ),
    );
    if (ok != true) return null;
    return double.tryParse(ctrl.text.trim()) ?? 0;
  }

  Future<void> _runOptimize() async {
    var d = _data;
    if (d == null) {
      // 还没评估过：先自动评估，再问新增资金
      await _run();
      d = _data;
      if (d == null || !mounted) return;
    }
    final available = await _askAvailable();
    if (available == null || !mounted) return;
    final s = (d['summary'] as Map).cast<String, dynamic>();
    final m = (d['market'] as Map).cast<String, dynamic>();
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final r = await opt.optimize(
        holdings: (d['holdings'] as List).cast<Map<String, dynamic>>(),
        cash: (s['cash'] as num?)?.toDouble() ?? 0,
        available: available,
        regime: (m['label'] ?? '震荡').toString(),
      );
      _history.insert(0, {
        'at': DateTime.now().toString().substring(0, 16),
        'cash': s['cash'],
        'available': available,
        'holdings': _holdings.map((e) => e.toJson()).toList(),
      });
      if (_history.length > 10) _history = _history.sublist(0, 10);
      await _saveHistory();
      if (!mounted) return;
      setState(() {
        _loading = false;
        _optimizeData = r;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _loading = false;
        _error = '优化失败：行情接口暂时不可用，请稍后重试';
      });
    }
  }

  Future<void> _restoreHistory(int i) async {
    final h = _history[i];
    final list = (h['holdings'] as List?) ?? [];
    setState(() {
      _holdings
        ..clear()
        ..addAll(list.whereType<Map>().map((e) => _Holding.fromJson(e.cast<String, dynamic>())));
      _cashCtrl.text = (h['cash'] ?? '0').toString();
      _data = null;
      _optimizeData = null;
      _error = null;
    });
    await _save();
  }

  Future<void> _deleteHistory(int i) async {
    if (i < 0 || i >= _history.length) return;
    setState(() => _history.removeAt(i));
    await _saveHistory();
  }

  Future<void> _clearHistory() async {
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('清空历史'),
        content: const Text('删除全部历史操作记录？此操作不可恢复。'),
        actions: [
          TextButton(
              onPressed: () => Navigator.pop(ctx, false), child: const Text('取消')),
          TextButton(
              onPressed: () => Navigator.pop(ctx, true), child: const Text('清空')),
        ],
      ),
    );
    if (ok != true) return;
    setState(() => _history.clear());
    await _saveHistory();
  }

  Color _actionColor(String a) {
    if (a.contains('止损') || a.contains('减仓') || a.contains('清理')) return AppColors.up;
    if (a.contains('观察')) return AppColors.warn;
    if (a.contains('止盈')) return AppColors.down;
    return AppColors.primary;
  }

  @override
  Widget build(BuildContext context) {
    return ListView(
      padding: const EdgeInsets.all(12),
      children: [
        Card(
          child: Padding(
            padding: const EdgeInsets.all(14),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(children: [
                  Icon(Icons.pie_chart_outline, size: 18, color: AppColors.primary),
                  const SizedBox(width: 6),
                  Text('持仓录入', style: titleStyle),
                ]),
                const SizedBox(height: 4),
                Text('输入股票名称或代码，点候选添加；手机端本地计算，不依赖电脑。',
                    style: TextStyle(fontSize: 12.5, color: AppColors.textSecondary)),
                const SizedBox(height: 10),
                TextField(
                  controller: _searchCtrl,
                  onChanged: _onSearch,
                  decoration: const InputDecoration(
                    hintText: '如 贵州茅台 / 600519',
                    prefixIcon: Icon(Icons.search, size: 20),
                    border: OutlineInputBorder(),
                    isDense: true,
                  ),
                ),
                if (_suggestions.isNotEmpty) ...[
                  const SizedBox(height: 8),
                  Wrap(
                    spacing: 6,
                    runSpacing: 6,
                    children: [
                      for (final c in _suggestions)
                        ActionChip(
                          label: Text('${c['name']} ${c['code']}',
                              style: const TextStyle(fontSize: 12.5)),
                          onPressed: () {
                            final idx = _holdings.indexWhere((h) => h.code == c['code']);
                            if (idx >= 0) {
                              _editDialog(initial: _holdings[idx]);
                            } else {
                              _editDialog(code: c['code'], name: c['name']);
                            }
                          },
                        ),
                    ],
                  ),
                ],
                const SizedBox(height: 12),
                if (_holdings.isEmpty)
                  Text('还没有持仓，先搜索并添加。',
                      style: TextStyle(fontSize: 12.5, color: AppColors.textSecondary))
                else
                  ...List.generate(_holdings.length, (i) {
                    final h = _holdings[i];
                    return Container(
                      margin: const EdgeInsets.only(bottom: 6),
                      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
                      decoration: BoxDecoration(
                        border: Border.all(color: AppColors.divider),
                        borderRadius: BorderRadius.circular(8),
                      ),
                      child: Row(children: [
                        Expanded(
                          child: Text(
                            '${h.name}（${h.code}）  ${h.lots.toStringAsFixed(0)}手'
                            '${h.cost == null ? '' : ' · 成本 ${h.cost!.toStringAsFixed(2)}'}',
                            style: TextStyle(fontSize: 12.5, color: AppColors.textPrimary),
                          ),
                        ),
                        IconButton(
                          visualDensity: VisualDensity.compact,
                          icon: const Icon(Icons.edit_outlined, size: 18),
                          onPressed: () => _editDialog(initial: h),
                        ),
                        IconButton(
                          visualDensity: VisualDensity.compact,
                          icon: const Icon(Icons.delete_outline, size: 18),
                          onPressed: () => _remove(i),
                        ),
                      ]),
                    );
                  }),
                const SizedBox(height: 8),
                Row(children: [
                  SizedBox(
                    width: 150,
                    child: TextField(
                      controller: _cashCtrl,
                      keyboardType: TextInputType.number,
                      onChanged: (_) => _save(),
                      decoration: const InputDecoration(
                        labelText: '现金（元，可选）',
                        border: OutlineInputBorder(),
                        isDense: true,
                      ),
                    ),
                  ),
                  const Spacer(),
                  FilledButton.tonalIcon(
                    onPressed: (_loading || _holdings.isEmpty) ? null : _runOptimize,
                    icon: const Icon(Icons.tune, size: 18),
                    label: const Text('优化建议'),
                  ),
                  const SizedBox(width: 8),
                  FilledButton.icon(
                    onPressed: _loading ? null : _run,
                    icon: const Icon(Icons.analytics_outlined, size: 18),
                    label: Text(_loading ? '评估中…' : '评估持仓'),
                  ),
                ]),
              ],
            ),
          ),
        ),
        if (_loading)
          const Padding(
            padding: EdgeInsets.all(24),
            child: Center(child: CircularProgressIndicator()),
          ),
        if (_error != null)
          Card(
            child: Padding(
              padding: const EdgeInsets.all(14),
              child: Text(_error!,
                  style: TextStyle(color: AppColors.textSecondary, height: 1.7)),
            ),
          ),
        if (_data != null) ..._buildResult(_data!),
        if (_optimizeData != null) ..._optimizeCards(_optimizeData!),
        _historyCard(),
        const SizedBox(height: 8),
        Text(
          engine.portfolioDisclaimer,
          style: TextStyle(fontSize: 11, color: AppColors.textSecondary, height: 1.7),
        ),
      ],
    );
  }

  List<Widget> _optimizeCards(Map<String, dynamic> o) {
    return [
      _planCard(
        '方案 A · 只调手数（不换标的）',
        '把单票/行业占比压到上限内，按大盘状态调整总仓位；标的名单不变。',
        (o['rebalance'] as Map?)?.cast<String, dynamic>() ?? {},
      ),
      _planCard(
        '方案 B · 加入均衡标的',
        '在 A 的基础上补 1~2 只低相关标的，用新增资金或稀释超配仓位来降低同涨同跌。',
        (o['diversify'] as Map?)?.cast<String, dynamic>() ?? {},
      ),
    ];
  }

  Widget _planCard(String title, String subtitle, Map<String, dynamic> plan) {
    final rows = (plan['rows'] as List?) ?? [];
    final notes = (plan['notes'] as List?) ?? [];
    final added = (plan['added'] as List?) ?? [];
    return Card(
      child: ExpansionTile(
        tilePadding: const EdgeInsets.symmetric(horizontal: 14),
        childrenPadding: const EdgeInsets.fromLTRB(14, 0, 14, 12),
        title: Text(title,
            style: TextStyle(
                fontSize: 14.5, fontWeight: FontWeight.w600, color: AppColors.textPrimary)),
        subtitle: Text(subtitle,
            style: TextStyle(fontSize: 11.5, color: AppColors.textSecondary, height: 1.5)),
        children: [
          for (final n in notes)
            Align(
              alignment: Alignment.centerLeft,
              child: Padding(
                padding: const EdgeInsets.only(bottom: 4),
                child: Text('· $n',
                    style: TextStyle(
                        fontSize: 12, color: AppColors.textSecondary, height: 1.5)),
              ),
            ),
          if (added.isNotEmpty)
            Align(
              alignment: Alignment.centerLeft,
              child: Padding(
                padding: const EdgeInsets.only(bottom: 6),
                child: Text('新增：${added.join('、')}',
                    style: TextStyle(fontSize: 12, color: AppColors.primary)),
              ),
            ),
          for (final r0 in rows) _planRow((r0 as Map).cast<String, dynamic>()),
        ],
      ),
    );
  }

  Widget _planRow(Map<String, dynamic> r) {
    final delta = (r['delta_lots'] as num?)?.toDouble() ?? 0;
    final color = delta > 0
        ? AppColors.up
        : (delta < 0 ? AppColors.down : AppColors.textSecondary);
    final action = r['action']?.toString() ?? '—';
    return Container(
      margin: const EdgeInsets.only(bottom: 8),
      padding: const EdgeInsets.only(bottom: 8),
      decoration: BoxDecoration(
        border: Border(bottom: BorderSide(color: AppColors.divider)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(children: [
            Expanded(
              child: Text('${r['name']}（${r['code']}）',
                  style: TextStyle(
                      fontSize: 13,
                      fontWeight: FontWeight.w600,
                      color: AppColors.textPrimary)),
            ),
            Text(
              '${(r['weight_from'] as num?)?.toStringAsFixed(1)}% → '
              '${(r['weight_to'] as num?)?.toStringAsFixed(1)}%',
              style: TextStyle(fontSize: 11.5, color: AppColors.textSecondary),
            ),
            const SizedBox(width: 8),
            Text(action, style: TextStyle(fontSize: 12, color: color)),
          ]),
          Text(
            '${(r['current_lots'] as num?)?.toStringAsFixed(0)} 手 → '
            '${(r['target_lots'] as num?)?.toStringAsFixed(0)} 手',
            style: TextStyle(fontSize: 12, color: AppColors.textSecondary),
          ),
          for (final reason in (r['reasons'] as List?) ?? [])
            Padding(
              padding: const EdgeInsets.only(top: 2),
              child: Text('· $reason',
                  style: TextStyle(
                      fontSize: 11.5, color: AppColors.textSecondary, height: 1.5)),
            ),
        ],
      ),
    );
  }

  Widget _historyCard() {
    return Card(
      child: ExpansionTile(
        tilePadding: const EdgeInsets.symmetric(horizontal: 14),
        childrenPadding: const EdgeInsets.fromLTRB(14, 0, 14, 10),
        title: Text('历史操作（${_history.length}）',
            style: TextStyle(
                fontSize: 14.5, fontWeight: FontWeight.w600, color: AppColors.textPrimary)),
        subtitle: Text('保留最近 10 次，点「填入」可快速恢复当时的持仓',
            style: TextStyle(fontSize: 11.5, color: AppColors.textSecondary)),
        children: [
          if (_history.isEmpty)
            Align(
              alignment: Alignment.centerLeft,
              child: Text('还没有记录；每次生成优化建议后会自动保存。',
                  style: TextStyle(fontSize: 12, color: AppColors.textSecondary)),
            )
          else
            Align(
              alignment: Alignment.centerRight,
              child: TextButton.icon(
                onPressed: _clearHistory,
                icon: const Icon(Icons.delete_sweep_outlined, size: 16),
                label: const Text('清空全部', style: TextStyle(fontSize: 12)),
              ),
            ),
          for (var i = 0; i < _history.length; i++)
            Row(children: [
              Expanded(
                child: Text(
                  '${_history[i]['at']} · ${(_history[i]['holdings'] as List? ?? []).length} 只'
                  ' · 现金 ${_history[i]['cash'] ?? 0}',
                  style: TextStyle(fontSize: 12, color: AppColors.textPrimary),
                ),
              ),
              TextButton(
                onPressed: () => _restoreHistory(i),
                child: const Text('填入'),
              ),
              IconButton(
                tooltip: '删除这条记录',
                visualDensity: VisualDensity.compact,
                icon: const Icon(Icons.delete_outline, size: 18),
                onPressed: () => _deleteHistory(i),
              ),
            ]),
        ],
      ),
    );
  }

  List<Widget> _buildResult(Map<String, dynamic> d) {
    final s = (d['summary'] as Map?)?.cast<String, dynamic>() ?? {};
    final m = (d['market'] as Map?)?.cast<String, dynamic>() ?? {};
    final holds = (d['holdings'] as List?) ?? [];
    return [
      _summaryCard(s, d),
      _marketCard(m),
      ...holds.map((h) => _holdingCard((h as Map).cast<String, dynamic>())),
      Card(
        child: Padding(
          padding: const EdgeInsets.all(14),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text('纪律出处', style: titleStyle),
              const SizedBox(height: 8),
              for (final p in (d['principles'] as List?) ?? [])
                Padding(
                  padding: const EdgeInsets.only(bottom: 6),
                  child: Text('· $p',
                      style: TextStyle(
                          fontSize: 12.5, color: AppColors.textSecondary, height: 1.7)),
                ),
            ],
          ),
        ),
      ),
    ];
  }

  Widget _summaryCard(Map<String, dynamic> s, Map<String, dynamic> d) {
    final warnings = (s['warnings'] as List?) ?? [];
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(children: [
              Icon(Icons.account_balance_wallet_outlined, size: 18, color: AppColors.primary),
              const SizedBox(width: 6),
              Text('持仓结构', style: titleStyle),
              const Spacer(),
              Text(d['asof']?.toString() ?? '',
                  style: TextStyle(fontSize: 11, color: AppColors.textSecondary)),
            ]),
            const SizedBox(height: 10),
            Wrap(spacing: 16, runSpacing: 8, children: [
              _metric('总资产', _money(s['total_assets'])),
              _metric('持仓市值', _money(s['market_value'])),
              _metric('仓位', '${s['position_ratio'] ?? '—'}%'),
              _metric('第一大', '${s['top1_weight'] ?? '—'}%'),
              _metric('前三合计', '${s['top3_weight'] ?? '—'}%'),
              _metric('单笔最大风险', '${s['risk_max_pct'] ?? '—'}% / 2%'),
            ]),
            if (warnings.isNotEmpty) ...[
              const SizedBox(height: 10),
              Container(
                width: double.infinity,
                padding: const EdgeInsets.all(10),
                decoration: BoxDecoration(
                  color: AppColors.warn.withValues(alpha: 0.10),
                  borderRadius: BorderRadius.circular(8),
                  border: Border.all(color: AppColors.warn.withValues(alpha: 0.35)),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    for (final w in warnings)
                      Padding(
                        padding: const EdgeInsets.only(bottom: 4),
                        child: Text('· $w',
                            style: TextStyle(
                                fontSize: 12.5, color: AppColors.warn, height: 1.6)),
                      ),
                  ],
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }

  Widget _marketCard(Map<String, dynamic> m) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(children: [
              Icon(Icons.trending_up, size: 18, color: AppColors.primary),
              const SizedBox(width: 6),
              Text('行情推演', style: titleStyle),
              const SizedBox(width: 8),
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
                decoration: BoxDecoration(
                  color: AppColors.primary.withValues(alpha: 0.12),
                  borderRadius: BorderRadius.circular(10),
                ),
                child: Text(m['label']?.toString() ?? '—',
                    style: TextStyle(fontSize: 12, color: AppColors.primary)),
              ),
            ]),
            const SizedBox(height: 8),
            Text(m['note']?.toString() ?? '',
                style: TextStyle(fontSize: 13, color: AppColors.textPrimary, height: 1.7)),
            const SizedBox(height: 8),
            Text(
              '上证 ${m['price'] ?? '—'}　|　MA20 ${m['ma20'] ?? '—'}　|　MA60 ${m['ma60'] ?? '—'}\n'
              '20 日高/低 ${m['high20'] ?? '—'} / ${m['low20'] ?? '—'}（${m['asof'] ?? '—'}）',
              style: TextStyle(fontSize: 12, color: AppColors.textSecondary, height: 1.7),
            ),
            const SizedBox(height: 6),
            for (final sc in (m['scenarios'] as List?) ?? [])
              Padding(
                padding: const EdgeInsets.only(bottom: 4),
                child: Text(
                  '· 若${(sc as Map)['case']} → ${sc['action']}',
                  style: TextStyle(fontSize: 12.5, color: AppColors.textSecondary, height: 1.6),
                ),
              ),
          ],
        ),
      ),
    );
  }

  Widget _holdingCard(Map<String, dynamic> h) {
    final pnl = h['pnl_pct'];
    final pnlColor = pnl == null
        ? AppColors.textSecondary
        : ((pnl as num) >= 0 ? AppColors.up : AppColors.down);
    final action = h['action']?.toString() ?? '—';
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(children: [
              Expanded(
                child: Text('${h['name']}（${h['code']}）',
                    style: TextStyle(
                        fontSize: 15,
                        fontWeight: FontWeight.w600,
                        color: AppColors.textPrimary)),
              ),
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
                decoration: BoxDecoration(
                  color: _actionColor(action).withValues(alpha: 0.12),
                  borderRadius: BorderRadius.circular(10),
                ),
                child: Text(action,
                    style: TextStyle(fontSize: 12, color: _actionColor(action))),
              ),
            ]),
            const SizedBox(height: 8),
            Text(
              '${h['lots']} 手　成本 ${h['cost'] ?? '—'}　现价 ${h['price'] ?? '—'}　'
              '市值 ${_money(h['market_value'])}（${h['weight']}%）',
              style: TextStyle(fontSize: 12.5, color: AppColors.textSecondary, height: 1.7),
            ),
            Text(
              '盈亏 ${pnl == null ? '—' : '${(pnl as num) >= 0 ? '+' : ''}$pnl%'}'
              '（${h['pnl_amount'] == null ? '—' : _money(h['pnl_amount'])}）　'
              '趋势 ${h['trend']}　MA20 ${h['ma20'] ?? '—'} / MA60 ${h['ma60'] ?? '—'}',
              style: TextStyle(fontSize: 12.5, color: pnlColor, height: 1.7),
            ),
            Text(
              '止损参考 ${h['stop'] ?? '—'}　单笔风险 ${h['risk_pct_of_total'] ?? '—'}%'
              '　行业 ${((h['industry'] ?? '').toString().isEmpty) ? '未获取' : h['industry']}',
              style: TextStyle(fontSize: 12.5, color: AppColors.textSecondary, height: 1.7),
            ),
            const SizedBox(height: 8),
            for (final r in (h['reasons'] as List?) ?? [])
              Padding(
                padding: const EdgeInsets.only(bottom: 4),
                child: Text('· $r',
                    style: TextStyle(fontSize: 12.5, color: AppColors.textPrimary, height: 1.6)),
              ),
            for (final w in (h['watch'] as List?) ?? [])
              Padding(
                padding: const EdgeInsets.only(bottom: 4),
                child: Text('观察：$w',
                    style: TextStyle(fontSize: 12, color: AppColors.textSecondary, height: 1.6)),
              ),
          ],
        ),
      ),
    );
  }

  Widget _metric(String k, String v) => Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(k, style: TextStyle(fontSize: 11, color: AppColors.textSecondary)),
          Text(v,
              style: TextStyle(
                  fontSize: 14, fontWeight: FontWeight.w600, color: AppColors.textPrimary)),
        ],
      );

  String _money(dynamic v) {
    final n = v is num ? v.toDouble() : double.tryParse('$v');
    if (n == null) return '—';
    if (n.abs() >= 10000) return '${(n / 10000).toStringAsFixed(1)}万';
    return n.toStringAsFixed(0);
  }
}
