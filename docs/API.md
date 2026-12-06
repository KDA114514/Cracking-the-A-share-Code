# 玩转A股 · 本地服务 API（v1.1.0）

> 供电脑端网页、安卓 app、以及任何想接这份数据的前端使用。
> 默认地址 `http://127.0.0.1:8765`，可用环境变量 `HOST` / `PORT` 覆盖。
> 所有接口均为 `GET`，返回 `application/json; charset=utf-8`（报告页返回 HTML）。
> 已开启 CORS：`Access-Control-Allow-Origin: *`，并支持 `OPTIONS` 预检，浏览器可直接跨源调用。

## 0. 健康检查

```
GET /health
```

```json
{
  "ok": true,
  "service": "玩转A股 · 推荐/诊断服务",
  "version": "1.1.0",
  "pid": 12345,
  "port": 8765,
  "uptime_sec": 3600,
  "reports": { "close": 6, "policy": 4, "recommend": 1, "weekly": 0 },
  "tdx_bridge": true
}
```

`reports` 是当前**可查看**的报告数量（已按窗口规则过滤）；`tdx_bridge` 表示 9010 数据桥是否在线。

## 1. 个股诊断

```
GET /api/diagnose?q=贵州茅台
GET /api/diagnose?q=600519
```

响应（成功）：

```json
{ "ok": true, "name": "贵州茅台", "code": "600519", "market": "a", "price": 1500.0,
  "chg": "+1.20%", "parts": [ { "title": "一、…", "body": "…" } ], "source": "…" }
```

失败：`{"ok": false, "msg": "请输入股票名称或 6 位 A 股代码"}`。
仅支持全 A 股（沪深主板/科创板/创业板/北交所）；港股、ETF、基金、债券不支持。

## 2. 搜索建议

```
GET /api/suggest?q=茅台
→ { "ok": true, "candidates": [ { "name": "贵州茅台", "code": "600519", "market": "a" } ], "names": ["贵州茅台"] }
```

## 3. 推荐池

```
GET /api/recommend
→ { "ok": true, "pool": { "updatedAt": "2026-12-04 20:05", "asof": "…",
      "categories": { "1": {...}, "2": {...}, "3": {...}, "4": {...} },
      "removed": [ {...} ], "basis": {...} } }
```

`pool` 为 `null` 时表示尚未生成。

## 4. 市场指数

```
GET /api/market
→ { "上证指数": { "name": "上证指数", "price": 3380.1, "chg": "+0.32%", ... }, ... }
```

## 5. 档案知识库

```
GET /api/knowledge
```

## 6. 报告列表（可回看）

```
GET /api/report_list               → { "ok": true, "reports": { "close": [...], "policy": [...], ... } }
GET /api/report_list?type=close    → { "ok": true, "type": "close", "items": [ { "date": "20261204", "label": "12-04 周五", "file": "收盘简报-20261204.html" } ] }
```

窗口规则（2026-12-06 起）：

| 类型 | 可查看范围 |
|---|---|
| `close` 收盘 | 上周五 + 本周之内（周一~今天）的全部交易日 |
| `policy` 雷达 | 最近 5 次更新（滚动） |
| `recommend` 推荐 | 只有最新 1 份 |
| `weekly` 周度策略 | 只有最新 1 份 |

## 7. 报告正文

```
GET /report/close                 → 最新收盘报告（HTML）
GET /report/close?date=20261204   → 指定交易日
GET /report/policy?date=20261203
GET /report/recommend
GET /report/weekly
```

不存在时返回 `404` 纯文本（`报告尚未生成` / `没有 20261204 的报告`）。

## 8. 静态页面

| 路径 | 内容 |
|---|---|
| `/`、`/index.html` | 推荐 / 诊断网页界面（本地完整版；`web/` 版走 Tauri / Vite） |

## 9. 错误约定

- 业务失败：HTTP 200 + `{"ok": false, "msg": "..."}`（与原行为一致）
- 资源不存在：HTTP 404 + 纯文本
- 服务内部异常：HTTP 500 + `{"ok": false, "msg": "服务内部错误：..."}`
- 所有响应带 `Cache-Control: no-store`，避免手机 WebView 拿到旧报告

## 10. 通达信数据桥（可选，9010）

`http://127.0.0.1:9010` 独立进程，详见 `通达信数据桥/说明.txt`。
常用：`/health`、`/stock?code=600519`、`/quote?codes=600519,000001`、`/kline?code=600519&period=day&count=60`、`/index/quote`。
