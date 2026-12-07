import 'package:flutter/material.dart';

import '../logic/favorites.dart';
import '../services/favorites_store.dart';
import '../theme.dart';
import 'report_webview.dart';

/// 个股推荐页：顶部「我的自选」每日买入建议 + 下方推荐池 HTML。
class RecommendPage extends StatefulWidget {
  const RecommendPage({super.key});

  @override
  State<RecommendPage> createState() => _RecommendPageState();
}

class _RecommendPageState extends State<RecommendPage> with WidgetsBindingObserver {
  List<FavoriteStock> _favs = const [];
  List<Map<String, dynamic>> _advice = const [];
  bool _loading = false;
  bool _open = true;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    FavoritesStore.revision.addListener(_onFavChanged);
    _load();
  }

  void _onFavChanged() => _load();

  @override
  void dispose() {
    FavoritesStore.revision.removeListener(_onFavChanged);
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed) _load();
  }

  Future<void> _load() async {
    final favs = await FavoritesStore.load();
    if (!mounted) return;
    setState(() {
      _favs = favs;
      _loading = favs.isNotEmpty;
      if (favs.isEmpty) _advice = const [];
    });
    if (favs.isEmpty) return;
    final advice = await favoriteAdvice(favs);
    if (!mounted) return;
    setState(() {
      _advice = advice;
      _loading = false;
    });
  }

  Future<void> _confirmRemove(Map<String, dynamic> a) async {
    final code = a['code'].toString();
    final name = a['name'].toString();
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('删除自选'),
        content: Text('从自选里删除「$name（$code）」？'),
        actions: [
          TextButton(
              onPressed: () => Navigator.pop(ctx, false), child: const Text('取消')),
          TextButton(
              onPressed: () => Navigator.pop(ctx, true), child: const Text('删除')),
        ],
      ),
    );
    if (ok != true) return;
    await FavoritesStore.remove(code);
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(
      content: Text('已删除 $name'),
      duration: const Duration(seconds: 2),
    ));
  }

  Color _color(String a) {
    if (a.contains('不买') || a.contains('不追')) return AppColors.warn;
    if (a.contains('买入')) return AppColors.up;
    return AppColors.textSecondary;
  }

  Widget _favoritesCard() {
    return Card(
      margin: const EdgeInsets.fromLTRB(12, 8, 12, 4),
      child: Column(
        children: [
          InkWell(
            onTap: () => setState(() => _open = !_open),
            child: Padding(
              padding: const EdgeInsets.fromLTRB(14, 10, 6, 10),
              child: Row(children: [
                Text('我的自选（${_favs.length}）', style: titleStyle),
                const SizedBox(width: 8),
                if (_loading)
                  const SizedBox(
                      width: 12, height: 12, child: CircularProgressIndicator(strokeWidth: 2)),
                const Spacer(),
                IconButton(
                  tooltip: '刷新',
                  visualDensity: VisualDensity.compact,
                  icon: const Icon(Icons.refresh, size: 18),
                  onPressed: _load,
                ),
                Icon(_open ? Icons.expand_less : Icons.expand_more, size: 18),
              ]),
            ),
          ),
          if (_open)
            Padding(
              padding: const EdgeInsets.fromLTRB(14, 0, 14, 10),
              child: _favs.isEmpty
                  ? Align(
                      alignment: Alignment.centerLeft,
                      child: Text(
                        '在「诊断」页点星标收藏个股，这里每天跟随推荐给出买入建议。',
                        style: TextStyle(fontSize: 12.5, color: AppColors.textSecondary),
                      ),
                    )
                  : Column(
                      children: [
                        for (final a in _advice) _adviceRow(a),
                        if (_advice.isEmpty)
                          Align(
                            alignment: Alignment.centerLeft,
                            child: Text('行情暂未取到，点右上角刷新',
                                style: TextStyle(
                                    fontSize: 12.5, color: AppColors.textSecondary)),
                          ),
                      ],
                    ),
            ),
        ],
      ),
    );
  }

  Widget _adviceRow(Map<String, dynamic> a) {
    final chg = (a['chg_pct'] as num?)?.toDouble();
    final price = (a['price'] as num?)?.toDouble();
    final action = a['action']?.toString() ?? '—';
    final entry = (a['entry_low'] != null && a['entry_high'] != null)
        ? '${(a['entry_low'] as num).toStringAsFixed(2)} ~ ${(a['entry_high'] as num).toStringAsFixed(2)}'
        : '—';
    final stop = (a['stop'] as num?)?.toDouble();
    final reasons = (a['reasons'] as List?) ?? [];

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
              child: Text('${a['name']}（${a['code']}）',
                  style: TextStyle(
                      fontSize: 13.5,
                      fontWeight: FontWeight.w600,
                      color: AppColors.textPrimary)),
            ),
            Text(
              price == null
                  ? '—'
                  : '${price.toStringAsFixed(2)}元'
                      '${chg == null ? '' : ' ${chg >= 0 ? '+' : ''}${chg.toStringAsFixed(2)}%'}',
              style: TextStyle(
                  fontSize: 12.5,
                  color: chg == null
                      ? AppColors.textSecondary
                      : (chg >= 0 ? AppColors.up : AppColors.down)),
            ),
            const SizedBox(width: 8),
            Container(
              padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 2),
              decoration: BoxDecoration(
                color: _color(action).withValues(alpha: 0.12),
                borderRadius: BorderRadius.circular(9),
              ),
              child: Text(action,
                  style: TextStyle(fontSize: 11.5, color: _color(action))),
            ),
            IconButton(
              tooltip: '从自选删除',
              visualDensity: VisualDensity.compact,
              padding: EdgeInsets.zero,
              constraints: const BoxConstraints(minWidth: 30, minHeight: 30),
              icon: Icon(Icons.delete_outline,
                  size: 17, color: AppColors.textSecondary),
              onPressed: () => _confirmRemove(a),
            ),
          ]),
          const SizedBox(height: 4),
          Text(
            '趋势 ${a['trend']}　入场参考 $entry　止损 ${stop == null ? '—' : stop.toStringAsFixed(2)}'
            '　${a['asof'] ?? ''}',
            style: TextStyle(fontSize: 11.5, color: AppColors.textSecondary),
          ),
          for (final r in reasons.take(2))
            Padding(
              padding: const EdgeInsets.only(top: 3),
              child: Text('· $r',
                  style: TextStyle(
                      fontSize: 12, color: AppColors.textPrimary, height: 1.55)),
            ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        _favoritesCard(),
        const Expanded(
          child: ReportWebView(
            type: 'recommend',
            emptyMsg: '暂无个股推荐。\n每周日 19:30 自动更新，点右下角刷新重试。',
            heroTag: 'recommend_refresh',
          ),
        ),
      ],
    );
  }
}
