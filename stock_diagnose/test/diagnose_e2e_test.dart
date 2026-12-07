import 'package:flutter_test/flutter_test.dart';
import 'package:stock_diagnose/logic/diagnose.dart';

// 说明：flutter test 会把所有 HTTP 请求拦成 400，所以这里不测「联网成功」，
// 只测「断网时是否给出可读错误、不抛异常」。联网链路由电脑端 /ap/diagnose 回归覆盖。
void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  test('取不到行情时返回可读错误，不抛异常', () async {
    final r = await DiagnoseLogic.diagnose('600036');
    expect(r['ok'], false);
    expect(r['msg'].toString(), contains('行情暂时取不到'));
  }, timeout: const Timeout(Duration(seconds: 30)));

  test('港股已下线：5 位代码不识别', () async {
    final r = await DiagnoseLogic.diagnose('00700');
    expect(r['ok'], false);
    expect(r['msg'].toString(), contains('未能识别'));
  });
}
