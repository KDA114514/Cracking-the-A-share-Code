# -*- coding: utf-8 -*-
"""HTTP 路由层：只负责解析请求、调用 service、返回响应。

业务逻辑一律放在 services/ 与 data/，这里不要写取数与诊断细节。
"""
import json
import os
import time
import urllib.parse
from http.server import BaseHTTPRequestHandler

from core.config import APP_VERSION, BASE, POOL, ROOT, STARTED_AT, STATIC
from core import logging_setup
from core.logging_setup import log_access, log_exception

import report_index  # noqa: E402  依赖上面把 ROOT 加入 sys.path

import tdx_bridge
from data.sina import sina_index
from services.diagnose import build_diagnosis
from services.knowledge import knowledge_payload
from services.suggest import suggest_candidates

REPORT_DIRS = {'close': ('收盘报告', '收盘简报'),
               'policy': ('政策舆情报告', '政策舆情雷达'),
               'recommend': ('个股推荐', '推荐池'),
               'weekly': ('周度策略', '周度策略')}


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass

    # ---------- 响应 ----------

    def _send(self, body, ctype='application/json; charset=utf-8', code=200):
        data = body.encode('utf-8') if isinstance(body, str) else body
        self.send_response(code)
        self.send_header('Content-Type', ctype)
        self.send_header('Content-Length', str(len(data)))
        self.send_header('Access-Control-Allow-Origin', '*')
        self.send_header('Cache-Control', 'no-store')
        self.send_header('X-Content-Type-Options', 'nosniff')
        self.end_headers()
        self.wfile.write(data)

    def _json(self, obj, code=200):
        self._send(json.dumps(obj, ensure_ascii=False), code=code)

    def _serve_file(self, fp, ctype):
        if not os.path.exists(fp):
            self._send('not found', 'text/plain', 404)
            return 404
        with open(fp, 'rb') as f:
            self._send(f.read(), ctype)
        return 200

    # ---------- 请求 ----------

    def do_GET(self):
        started = time.time()
        status = 200
        try:
            status = self._route()
        except Exception as e:
            status = 500
            log_exception(self.path, e)
            try:
                self._json({'ok': False, 'msg': f'服务内部错误：{e}'}, code=500)
            except Exception:
                pass
        finally:
            log_access('GET', self.path, status or 200,
                       (time.time() - started) * 1000)

    def do_OPTIONS(self):
        self.send_response(204)
        self.send_header('Access-Control-Allow-Origin', '*')
        self.send_header('Access-Control-Allow-Methods', 'GET, OPTIONS')
        self.send_header('Access-Control-Allow-Headers', 'Content-Type')
        self.send_header('Access-Control-Max-Age', '86400')
        self.send_header('Content-Length', '0')
        self.end_headers()

    def _route(self):
        u = urllib.parse.urlparse(self.path)
        path = u.path
        qs = urllib.parse.parse_qs(u.query)

        if path == '/health':
            self._health()
        elif path in ('/', '/index.html'):
            return self._serve_file(
                os.path.join(STATIC, 'index.html'), 'text/html; charset=utf-8')
        elif path.startswith('/static/'):
            fp = os.path.join(BASE, path.lstrip('/').replace('/', os.sep))
            return self._serve_file(
                fp, 'text/css' if fp.endswith('.css') else 'application/javascript')
        elif path == '/api/recommend':
            self._send(self._recommend())
        elif path == '/api/suggest':
            self._suggest(qs)
        elif path == '/api/diagnose':
            self._diagnose(qs)
        elif path == '/api/market':
            self._market()
        elif path == '/api/knowledge':
            self._knowledge()
        elif path == '/api/pool':
            return self._serve_file(POOL, 'application/json; charset=utf-8')
        elif path == '/api/report_list':
            self._report_list(qs)
        elif path.startswith('/report/'):
            return self._serve_report(
                path[len('/report/'):], (qs.get('date', [''])[0] or '').strip())
        else:
            self._send('not found', 'text/plain', 404)
            return 404

    # ---------- 各接口 ----------

    def _health(self):
        try:
            counts = {k: len(report_index.select(ROOT, k)) for k in report_index.REPORTS}
        except Exception:
            counts = {}
        self._json({
            'ok': True,
            'service': '玩转A股 · 推荐/诊断服务',
            'version': APP_VERSION,
            'pid': os.getpid(),
            'port': self.server.server_address[1],
            'uptime_sec': int(time.time() - STARTED_AT),
            'reports': counts,
            'tdx_bridge': tdx_bridge.health(timeout=0.4) is not None,
        })

    def _suggest(self, qs):
        kw = (qs.get('q', [''])[0]).strip()
        cands = suggest_candidates(kw) if kw else []
        self._json({'ok': True, 'candidates': cands,
                    'names': [c['name'] for c in cands]})

    def _diagnose(self, qs):
        raw = (qs.get('q', [''])[0] or qs.get('code', [''])[0]).strip()
        if not raw:
            self._json({'ok': False, 'msg': '请输入股票名称或 6 位 A 股代码'})
            return
        self._json(build_diagnosis(raw))

    def _market(self):
        m = {}
        for sym in ['sh000001', 'sz399001', 'sz399006']:
            idx = sina_index(sym)
            if idx:
                m[idx['name']] = idx
        self._json(m)

    def _knowledge(self):
        kf = os.path.join(ROOT, 'stock_diagnose', 'assets', 'knowledge.json')
        if os.path.exists(kf):
            self._serve_file(kf, 'application/json; charset=utf-8')
        else:
            self._send(knowledge_payload())

    def _report_list(self, qs):
        # 可查看的报告列表（收盘/雷达支持历史，其余只有最新）
        kind = (qs.get('type', [''])[0] or '').strip()
        try:
            if kind:
                data = report_index.select(ROOT, kind) if kind in report_index.REPORTS else []
                self._json({'ok': True, 'type': kind, 'items': data})
            else:
                self._json({'ok': True, 'reports': report_index.build(ROOT)})
        except Exception as e:
            self._json({'ok': False, 'msg': f'索引读取失败：{e}'})

    def _serve_report(self, kind, date8=''):
        """供手机 app 用 WebView 拉取电脑端生成的完整 HTML 报告。

        不传 date 取最新一份；传 date=YYYYMMDD 取该交易日那一份（收盘/雷达支持历史）。
        """
        if kind not in REPORT_DIRS:
            self._send('未知报告类型', 'text/plain', 404)
            return 404
        fp = report_index.resolve(ROOT, kind, date8 or None)
        if not fp or not os.path.exists(fp):
            self._send('报告尚未生成' if not date8 else f'没有 {date8} 的报告',
                       'text/plain', 404)
            return 404
        return self._serve_file(fp, 'text/html; charset=utf-8')

    def _recommend(self):
        if not os.path.exists(POOL):
            return json.dumps({'ok': True, 'pool': None, 'msg': '推荐池尚未生成'}, ensure_ascii=False)
        try:
            with open(POOL, encoding='utf-8') as f:
                data = json.load(f)
            return json.dumps({'ok': True, 'pool': data}, ensure_ascii=False)
        except Exception as e:
            return json.dumps({'ok': False, 'msg': f'推荐池读取失败：{e}'}, ensure_ascii=False)
