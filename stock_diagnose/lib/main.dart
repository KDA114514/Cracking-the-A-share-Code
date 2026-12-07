import 'package:flutter/material.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'theme.dart';
import 'pages/close_page.dart';
import 'pages/policy_page.dart';
import 'pages/recommend_page.dart';
import 'pages/diagnose_page.dart';
import 'pages/weekly_page.dart';
import 'pages/portfolio_page.dart';
import 'services/report_service.dart';
import 'knowledge/knowledge_store.dart';

void main() async {
  WidgetsFlutterBinding.ensureInitialized();
  final prefs = await SharedPreferences.getInstance();
  appIsDark.value = prefs.getBool('dark_mode') ?? false;
  // 先用内置知识库兜底，再后台从云端拉最新（每日更新，无需重装 apk）
  await KnowledgeStore.load();
  runApp(const StockApp());
  KnowledgeStore.refreshFromCloud();
}

/// 全局深色模式开关
final ValueNotifier<bool> appIsDark = ValueNotifier<bool>(false);

/// 切换深色模式并持久化
Future<void> setDarkMode(bool v) async {
  appIsDark.value = v;
  final prefs = await SharedPreferences.getInstance();
  await prefs.setBool('dark_mode', v);
}

class StockApp extends StatelessWidget {
  const StockApp({super.key});

  ThemeData _buildTheme(Brightness brightness) {
    final dark = brightness == Brightness.dark;
    return ThemeData(
      brightness: brightness,
      colorScheme: ColorScheme.fromSeed(
        seedColor: dark ? const Color(0xFF6EA8FF) : const Color(0xFF1E5AA8),
        brightness: brightness,
      ),
      useMaterial3: true,
      scaffoldBackgroundColor: dark ? const Color(0xFF12151C) : const Color(0xFFE8ECF4),
      appBarTheme: AppBarTheme(
        // 深色模式下标题栏也要跟着暗下来（原来是亮蓝底，跟暗色页面很割裂）
        backgroundColor: dark ? const Color(0xFF16203A) : const Color(0xFF1E5AA8),
        foregroundColor: Colors.white,
        elevation: 0,
        surfaceTintColor: Colors.transparent,
      ),
      cardTheme: CardThemeData(
        color: dark ? const Color(0xFF1E222B) : Colors.white,
        elevation: 0,
        margin: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
        shape: const RoundedRectangleBorder(borderRadius: BorderRadius.all(Radius.circular(16))),
      ),
      dividerTheme: DividerThemeData(
        color: dark ? const Color(0xFF2A303B) : const Color(0xFFEDF0F5),
        thickness: 1,
      ),
      bottomNavigationBarTheme: BottomNavigationBarThemeData(
        backgroundColor: dark ? const Color(0xFF1E222B) : Colors.white,
        selectedItemColor: dark ? const Color(0xFF6EA8FF) : const Color(0xFF1E5AA8),
        unselectedItemColor: dark ? const Color(0xFF9AA3B2) : const Color(0xFF8A93A3),
        type: BottomNavigationBarType.fixed,
      ),
      dialogTheme: DialogThemeData(backgroundColor: dark ? const Color(0xFF1E222B) : Colors.white),
      snackBarTheme: SnackBarThemeData(backgroundColor: dark ? const Color(0xFF2A303B) : const Color(0xFF2A2F3A)),
    );
  }

  @override
  Widget build(BuildContext context) {
    return ValueListenableBuilder<bool>(
      valueListenable: appIsDark,
      builder: (context, isDark, _) {
        // 供 AppColors 自定义配色读取的当前模式
        AppColors.isDark = isDark;
        return MaterialApp(
          title: '玩转A股',
          debugShowCheckedModeBanner: false,
          theme: _buildTheme(Brightness.light),
          darkTheme: _buildTheme(Brightness.dark),
          themeMode: isDark ? ThemeMode.dark : ThemeMode.light,
          home: const HomePage(),
        );
      },
    );
  }
}

class HomePage extends StatefulWidget {
  const HomePage({super.key});

  @override
  State<HomePage> createState() => _HomePageState();
}

class _HomePageState extends State<HomePage> with WidgetsBindingObserver {
  int _index = 0;
  static const _titles = ['收盘报告', '政策雷达', '个股推荐', '周度策略', '个股诊断', '持仓评估'];

  /// 顶部标题栏是否收起（横屏时让正文多显示一行），状态持久化
  bool _appBarCollapsed = false;

  /// 横屏时是否临时展开标题栏：默认自动隐藏（整条 0 高度），点顶部小把手才显示
  bool _landscapeExpanded = false;
  bool _lastLandscape = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    final v = WidgetsBinding.instance.platformDispatcher.views.first;
    final s = v.physicalSize / v.devicePixelRatio;
    _lastLandscape = s.width > s.height;
    SharedPreferences.getInstance().then((p) {
      if (!mounted) return;
      final v = p.getBool('appbar_collapsed');
      if (v != null && v != _appBarCollapsed) setState(() => _appBarCollapsed = v);
    });
  }

  @override
  void didChangeMetrics() {
    // 旋转屏幕：进入横屏时重新自动隐藏标题栏（用户刚在横屏里展开过也算数）
    final v = WidgetsBinding.instance.platformDispatcher.views.first;
    final s = v.physicalSize / v.devicePixelRatio;
    final land = s.width > s.height;
    if (land != _lastLandscape) {
      _lastLandscape = land;
      if (mounted) setState(() => _landscapeExpanded = false);
    }
  }

  Future<void> _toggleAppBar() async {
    setState(() => _appBarCollapsed = !_appBarCollapsed);
    final prefs = await SharedPreferences.getInstance();
    await prefs.setBool('appbar_collapsed', _appBarCollapsed);
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    // 回到前台：刷新知识库（报告页各自有 3 分钟自动重拉）
    if (state == AppLifecycleState.resumed) {
      KnowledgeStore.refreshFromCloud();
    }
  }

  Future<void> _showSettings() async {
    final hostCtrl = TextEditingController(text: ReportServer.host);
    final portCtrl = TextEditingController(text: ReportServer.port.toString());
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('设置'),
        content: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              // 外观：白天 / 深夜
              ValueListenableBuilder<bool>(
                valueListenable: appIsDark,
                builder: (ctx2, isDark, _) => SwitchListTile(
                  contentPadding: EdgeInsets.zero,
                  title: const Text('深夜模式'),
                  subtitle: const Text('切换白天 / 深夜皮肤'),
                  secondary: Icon(isDark ? Icons.dark_mode : Icons.light_mode),
                  value: isDark,
                  onChanged: (v) => setDarkMode(v),
                ),
              ),
              const Divider(),
              const Text('服务器设置', style: TextStyle(fontWeight: FontWeight.w600)),
              const SizedBox(height: 8),
              TextField(
                controller: hostCtrl,
                decoration: const InputDecoration(labelText: '电脑端 IP 地址'),
                keyboardType: TextInputType.number,
              ),
              const SizedBox(height: 8),
              TextField(
                controller: portCtrl,
                decoration: const InputDecoration(labelText: '端口'),
                keyboardType: TextInputType.number,
              ),
              const SizedBox(height: 10),
              const Text('电脑端需运行「启动.bat」，且手机与电脑在同一局域网（报告也可走公网云端）',
                  style: TextStyle(fontSize: 12, color: Colors.grey)),
            ],
          ),
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(ctx, false), child: const Text('取消')),
          TextButton(onPressed: () => Navigator.pop(ctx, true), child: const Text('保存')),
        ],
      ),
    );
    if (ok == true) {
      final h = hostCtrl.text.trim();
      final p = int.tryParse(portCtrl.text.trim());
      if (h.isNotEmpty && p != null && p > 0) {
        setState(() {
          ReportServer.host = h;
          ReportServer.port = p;
        });
        if (mounted) {
          ScaffoldMessenger.of(context).showSnackBar(
            const SnackBar(content: Text('已保存，请点各页右下角刷新按钮重新加载')),
          );
        }
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final isLandscape =
        MediaQuery.of(context).orientation == Orientation.landscape;
    // 横屏：默认把标题栏整条隐藏（0 高度），把屏幕让给数据
    final hideBar = isLandscape && !_landscapeExpanded;
    final dark = Theme.of(context).brightness == Brightness.dark;

    return Scaffold(
      appBar: hideBar
          ? null
          : AppBar(
              toolbarHeight: _appBarCollapsed ? 36 : kToolbarHeight,
              titleSpacing: _appBarCollapsed ? 12 : null,
              title: Text(
                _titles[_index],
                style: TextStyle(
                  fontWeight: FontWeight.w600,
                  fontSize: _appBarCollapsed ? 14 : 20,
                ),
              ),
              actions: [
                if (isLandscape)
                  IconButton(
                    onPressed: () =>
                        setState(() => _landscapeExpanded = false),
                    tooltip: '隐藏标题栏',
                    visualDensity: VisualDensity.compact,
                    iconSize: 20,
                    style: IconButton.styleFrom(
                      minimumSize: const Size(36, 36),
                      padding: EdgeInsets.zero,
                    ),
                    icon: const Icon(Icons.visibility_off_outlined),
                  ),
                IconButton(
                  onPressed: _toggleAppBar,
                  tooltip: _appBarCollapsed ? '展开标题' : '收起标题',
                  visualDensity: VisualDensity.compact,
                  iconSize: _appBarCollapsed ? 18 : 20,
                  style: IconButton.styleFrom(
                    minimumSize: const Size(36, 36),
                    padding: EdgeInsets.zero,
                  ),
                  icon: Icon(_appBarCollapsed ? Icons.unfold_more : Icons.unfold_less),
                ),
                IconButton(
                  icon: Icon(Icons.settings_outlined, size: _appBarCollapsed ? 18 : 20),
                  tooltip: '设置 / 外观',
                  visualDensity: VisualDensity.compact,
                  style: IconButton.styleFrom(
                    minimumSize: const Size(36, 36),
                    padding: EdgeInsets.zero,
                  ),
                  onPressed: _showSettings,
                ),
              ],
            ),
      body: Stack(
        children: [
          Positioned.fill(
            child: IndexedStack(
              index: _index,
              children: const [
                ClosePage(),
                PolicyPage(),
                RecommendPage(),
                WeeklyPage(),
                DiagnosePage(),
                PortfolioPage(),
              ],
            ),
          ),
          // 标题栏隐藏时，顶部留一个很窄的「拉手」：点一下恢复标题栏
          if (hideBar)
            Positioned(
              top: 0,
              left: 0,
              right: 0,
              child: SafeArea(
                bottom: false,
                child: Center(
                  child: GestureDetector(
                    behavior: HitTestBehavior.opaque,
                    onTap: () => setState(() => _landscapeExpanded = true),
                    child: Container(
                      height: 20,
                      width: 92,
                      alignment: Alignment.center,
                      decoration: BoxDecoration(
                        color: (dark ? Colors.white : Colors.black)
                            .withValues(alpha: 0.16),
                        borderRadius: const BorderRadius.vertical(
                            bottom: Radius.circular(10)),
                      ),
                      child: Icon(
                        Icons.keyboard_arrow_down,
                        size: 15,
                        color: dark
                            ? const Color(0xFFC3CAD6)
                            : const Color(0xFF5B6472),
                      ),
                    ),
                  ),
                ),
              ),
            ),
        ],
      ),
      bottomNavigationBar: BottomNavigationBar(
        currentIndex: _index,
        onTap: (i) => setState(() => _index = i),
        items: const [
          BottomNavigationBarItem(icon: Icon(Icons.assessment), label: '收盘'),
          BottomNavigationBarItem(icon: Icon(Icons.policy), label: '雷达'),
          BottomNavigationBarItem(icon: Icon(Icons.star_border), label: '推荐'),
          BottomNavigationBarItem(icon: Icon(Icons.insights_outlined), label: '周策略'),
          BottomNavigationBarItem(icon: Icon(Icons.search), label: '诊断'),
          BottomNavigationBarItem(icon: Icon(Icons.pie_chart_outline), label: '持仓'),
        ],
      ),
    );
  }
}
