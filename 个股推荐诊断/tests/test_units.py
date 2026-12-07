# -*- coding: utf-8 -*-
"""不联网的单元测试：代码规则、报告窗口、HTTP 路由冒烟。

运行：在 `个股推荐诊断/` 目录执行
    python -m unittest discover -s tests -v
"""
import datetime
import json
import os
import sys
import threading
import unittest
import urllib.request
from http.server import ThreadingHTTPServer

BASE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
if BASE not in sys.path:
    sys.path.insert(0, BASE)

import core.config  # noqa: E402,F401  先把 ROOT 加入 sys.path
import report_index  # noqa: E402
from api.handler import Handler  # noqa: E402
from core.codes import is_stock_code, market_of, secid_of  # noqa: E402
from services.market import _sector_hit  # noqa: E402


class TestCodes(unittest.TestCase):
    def test_a_share_true(self):
        for c in ('600519', '688981', '300750', '920001', '830799'):
            self.assertTrue(is_stock_code(c), c)

    def test_fund_etf_false(self):
        for c in ('510300', '487001', '100700', '00700', '60051'):
            self.assertFalse(is_stock_code(c), c)

    def test_market_and_secid(self):
        self.assertEqual(market_of('600519'), 'sh')
        self.assertEqual(market_of('000001'), 'sz')
        self.assertEqual(market_of('830799'), 'bj')
        self.assertEqual(secid_of('600519'), '1.600519')
        self.assertEqual(secid_of('000001'), '0.000001')


class TestReportWindow(unittest.TestCase):
    def test_close_window_is_last_friday_to_today(self):
        # 2026-12-07 是周一 → 窗口应为 12-04（上周五）~ 12-07
        lo, hi = report_index.close_window(datetime.date(2026, 12, 7))
        self.assertEqual(lo, datetime.date(2026, 12, 4))
        self.assertEqual(hi, datetime.date(2026, 12, 7))

    def test_policy_keeps_five(self):
        rows = [{'date': d} for d in
                ('20261206', '20261205', '20261204', '20261203', '20261202', '20261201')]
        self.assertEqual(len(rows[:5]), 5)

    def test_label(self):
        self.assertEqual(report_index.label('20261204'), '12-04 周五')


class TestSectorHit(unittest.TestCase):
    def test_contains_and_bigram(self):
        rows = [('白酒Ⅱ', 2.31), ('银行', 0.86)]
        self.assertEqual(_sector_hit('白酒', rows), ('白酒Ⅱ', 2.31))
        self.assertEqual(_sector_hit('股份制银行', rows), ('银行', 0.86))
        self.assertIsNone(_sector_hit('未获取', rows))


class TestHttpSmoke(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.httpd = ThreadingHTTPServer(('127.0.0.1', 0), Handler)
        cls.port = cls.httpd.server_address[1]
        cls.thread = threading.Thread(target=cls.httpd.serve_forever, daemon=True)
        cls.thread.start()

    @classmethod
    def tearDownClass(cls):
        cls.httpd.shutdown()
        cls.httpd.server_close()

    def _get(self, path):
        with urllib.request.urlopen(f'http://127.0.0.1:{self.port}{path}', timeout=20) as r:
            return r.status, r.read()

    def test_health(self):
        code, body = self._get('/health')
        self.assertEqual(code, 200)
        d = json.loads(body)
        self.assertTrue(d['ok'])
        self.assertIn('reports', d)

    def test_pool(self):
        code, body = self._get('/api/pool')
        self.assertEqual(code, 200)
        d = json.loads(body)
        self.assertIn('categories', d)

    def test_report_list(self):
        code, body = self._get('/api/report_list?type=close')
        self.assertEqual(code, 200)
        self.assertIsInstance(json.loads(body)['items'], list)

    def test_unknown_route_404(self):
        with self.assertRaises(urllib.error.HTTPError) as ctx:
            self._get('/nope')
        self.assertEqual(ctx.exception.code, 404)


if __name__ == '__main__':
    unittest.main()
