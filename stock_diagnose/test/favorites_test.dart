import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:stock_diagnose/services/favorites_store.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  test('空列表也能收藏（回归：Cannot add to an unmodifiable list）', () async {
    SharedPreferences.setMockInitialValues({});
    expect(await FavoritesStore.load(), isEmpty);

    final l1 = await FavoritesStore.toggle(
        const FavoriteStock(code: '600519', name: '贵州茅台'));
    expect(l1.length, 1);
    expect(await FavoritesStore.contains('600519'), isTrue);

    final l2 = await FavoritesStore.toggle(
        const FavoriteStock(code: '600519', name: '贵州茅台'));
    expect(l2, isEmpty);
    expect(await FavoritesStore.contains('600519'), isFalse);
  });

  test('主动删除自选', () async {
    SharedPreferences.setMockInitialValues({});
    await FavoritesStore.toggle(const FavoriteStock(code: '300750', name: '宁德时代'));
    await FavoritesStore.toggle(const FavoriteStock(code: '600036', name: '招商银行'));
    final list = await FavoritesStore.remove('300750');
    expect(list.length, 1);
    expect(list.first.code, '600036');
    expect(await FavoritesStore.contains('300750'), isFalse);
  });
}
