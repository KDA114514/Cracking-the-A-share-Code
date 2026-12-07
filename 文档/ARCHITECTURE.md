# 架构说明（防屎山版）

> 目标：以后加功能时，知道该改哪个文件、不该改哪里。
> 参考了 `web/`（React + Tauri 版）的分层思路，但**不改变现有技术栈**：
> 安卓仍是 Flutter，电脑端仍是 Python + 本地网页。

## 1. 一张图

```
┌─────────────────────────────┐
│  Flutter app（安卓）          │  lib/pages/* 只画界面
│  lib/logic/diagnose.dart     │  编排：取数 → 装配 → 三段文案
│  ├─ format.dart              │  纯格式化 / 代码规则
│  ├─ naming.dart              │  输入 → 代码、搜索候选
│  ├─ kb_builder.dart          │  档案装配（本地 → 动态 → 行业）
│  ├─ market.dart              │  指数环境 / 板块温度
│  └─ report_parts.dart        │  三段式文字
└──────────────┬──────────────┘
               │ HTTP
┌──────────────▼──────────────┐
│  Python 服务（8765）          │
│  api/handler.py              │  只解析请求 + 调 service + 发响应
│  services/diagnose.py        │  诊断编排
│  services/market.py          │  市场环境 / 板块
│  services/knowledge.py       │  档案三级装配
│  services/suggest.py         │  名称解析
│  services/portfolio.py       │  持仓评估（独立，见 §8）
│  data/kline.py               │  日 K（桥优先 / 新浪兜底）
│  data/eastmoney|sina|tencent │  数据源，各自容错
│  data/bridge.py              │  通达信桥（只供行情）
│  core/config|net|codes       │  配置 / HTTP / 代码规则
│  server.py                   │  进程启动
│  app.py                      │  入口（只有几行）
└──────────────┬──────────────┘
               │
┌──────────────▼──────────────┐
│  web/（React + Tauri）        │  桌面端可选前端，保留、不参与主链路
└─────────────────────────────┘
```

## 2. 每层能做什么、不能做什么

| 层 | 能做 | 不能做 |
|---|---|---|
| `core/` | 配置、路径、UA、代码段规则、HTTP 取数 | 业务判断、读写报告 |
| `data/` | 调某个数据源、解析成统一字段、失败返回空 | 拼诊断文案、读文件、依赖其他 data 模块 |
| `services/` | 编排数据、生成结果、档案装配 | 直接写 HTTP 响应、解析 URL |
| `api/` | 解析 URL/参数、调 service、发响应 | 写取数逻辑、写诊断文案 |
| `lib/pages/` | 画界面、调 `DiagnoseLogic` | 自己拼行情 URL、自己判断代码段 |
| `lib/logic/` | 纯函数与编排 | 直接依赖 Widget |

**一条铁律**：数据源的字段口径只允许在 `data/` 里适配；页面与服务只认统一字段（`price / chg / chg_pct / pe / pb / industry …`）。

## 3. 新功能加在哪（决策树）

1. 只是多显示一段文字？→ 改 `report_parts.dart` / 页面组件。
2. 多算一个指标？→ 放 `format.dart`（纯函数），加一条单测。
3. 多接一个数据源？→ 新建 `data/xxx.py`，返回与现有字段一致的结构；**不要**在 service 里写 URL。
4. 多一个接口？→ 在 `api/handler.py` 加一条路由 + `_xxx()`，业务放 `services/`。
5. 多一个页面？→ `lib/pages/xxx.dart`，复用 `ReportWebView` 或服务层，不复制取数代码。
6. 改诊断结论？→ 只动 `report_parts.dart` 或 `kb_builder.dart`，不要碰 `data/`。

## 4. 已经踩过的坑（别再犯）

- **不要复制代码规则**：A 股代码段只在 `core/codes.py` 与 `format.dart` 各一份（语言不同无法共享），其它地方一律调用。
- **不要相信桥的估值**：通达信只给行情；PE/PB/行业/板块永远走东财（已实测口径差异）。
- **不要把「只保留最新」的报告按日期取**：`recommend` / `weekly` 云端只有固定名，客户端必须忽略日期。
- **不要在 handler 里写业务**：`app.py` 曾经 1000 行，就是路由、取数、诊断全塞在一起。
- **不要留失效测试**：港股下线后，旧测试仍在测港股，等于没测。

## 5. 验证方式（每次改动至少跑一遍）

```powershell
# Python：单元 + 路由冒烟（不联网）
cd E:\AA_Daily_A_Shares\个股推荐诊断
python -m unittest discover -s tests -v

# Dart：格式化 / 代码规则 / 板块 / 三段输出
cd E:\AA_Daily_A_Shares\stock_diagnose
flutter analyze lib
flutter test

# 端到端（本地服务起来后）
http://127.0.0.1:8765/health
http://127.0.0.1:8765/api/diagnose?code=600519
http://127.0.0.1:8765/api/report_list?type=close
```

重构验收标准：**静态接口逐字节一致**（`/`、`/api/pool`、`/api/knowledge`、`/report/close`、`/api/report_list`），动态接口字段结构一致。

## 6. `web/` 的定位

`web/` 是朋友做的 React + Tauri 版，**保留、不删、不改**。它现在是桌面端的「可选前端」：

- 浏览器模式下它走 `/api/*`，可以直接对现有的 Python 服务；
- Tauri 模式下走它自己的 TS core，可以脱离 Python；
- 它不是主链路，安卓端与电脑端发版都不依赖它。

这样做的好处：既不丢人家的工程化成果，也不让它的功能缺口（只有推荐/诊断两页）拖累主线。

## 7. 目录对照

```
个股推荐诊断/
├─ app.py            入口（只引导 sys.path + main）
├─ server.py         启动（HOST/PORT、端口占用提示）
├─ core/             config / net / codes
├─ data/             eastmoney / sina / tencent / bridge
├─ services/         diagnose / market / knowledge / suggest
├─ api/              handler（路由 + 响应）
└─ tests/            unittest（不联网）

stock_diagnose/lib/
├─ logic/
│  ├─ diagnose.dart       编排（对外只暴露 DiagnoseLogic.diagnose / suggestCandidates）
│  ├─ format.dart         纯格式化 / 代码规则
│  ├─ naming.dart         输入解析 / 候选
│  ├─ kb_builder.dart     档案装配
│  ├─ market.dart         指数环境 / 板块
│  ├─ report_parts.dart   三段文案
│  └─ constants.dart      固定文案
├─ services/         行情、F10、报告
├─ knowledge/        知识库加载
└─ pages/            界面
```

## 8. 持仓评估（App 内独立模块）

这是唯一「纯客户端」的业务模块：取数、计算、展示都在 App 内，**不经过电脑端**。

```
stock_diagnose/lib/
├─ logic/portfolio.dart          评估引擎（均线/趋势/集中度/风险预算）
├─ logic/optimizer.dart          两种优化方案（只调手数 / 加均衡标的）
├─ logic/favorites.dart          自选股每日买入建议
├─ services/favorites_store.dart 自选本地存储
├─ pages/portfolio_page.dart     第 6 个标签「持仓」
├─ services/quote_service.dart   新增 kline（新浪日 K）与 tencent（PE/PB）
└─ logic/naming.dart             复用名称模糊搜索
```

边界：
- 不读推荐池、不写报告、不碰诊断；断网只影响这一页。
- 输入是用户自己选的股票 + 手数/成本，**不接任何第三方登录/券商账户**。
- 数据源：新浪（价/K 线）、腾讯（PE/PB）、东财 F10（行业），四个请求并发。
- 自选股存在 `SharedPreferences('favorites_v1')`；持仓与历史存在 `portfolio_v1` / `portfolio_history_v1`。
- 规则改动只动 `logic/portfolio.dart` / `optimizer.dart` / `favorites.dart`，并补对应 `test/`。
