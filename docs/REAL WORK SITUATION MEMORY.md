# 项目长期记忆 · A股每日报告

> 本文件是项目"地图"，供任何 Agent（含未来 opencode）快速接手。详细规范以 `E:/AA_Daily_A_Shares/A股收盘报告-完整提示词.md` 为准（唯一规范入口）。

## 一、项目全貌
「A股每日报告」= 电脑端定时任务（agent 生成报告）+ 本地网页诊断程序 + 安卓 app（Flutter），三者共享同一套设计规范。

- **唯一规范入口**：`E:/AA_Daily_A_Shares/A股收盘报告-完整提示词.md`（五部分：收盘报告/早盘前瞻/政策雷达/个股推荐诊断/打包归档）。改任何规范先改它。

## 二、定时任务（4 个 automation，本地 GMT+8；时间以 rrule 为准）
| 任务 | 触发 | id |
|---|---|---|
| 收盘报告 | 交易日 19:00 | f710aaad-eeb5-4330-9b19-284bc3449f7f |
| 政策舆情雷达 | 周一~四+周日 19:30 | 9a31a9fc-7e33-4d2a-9f90-4a8a058f428e |
| 个股推荐 | 周一~四+周日 20:00 | cc88fd6b-e1c0-4fa6-b2f7-69e443a00f69 |
| 每日打包归档 | 每天 21:00 | 349dd36a-5e78-4f55-8581-fabed2526416 |

- 收盘=交易日；政策/推荐=周一~四+周日（周日为次周开盘前更新，周五六不跑）；打包=三任务当日文件齐全才打包。
- 注：提示词文档里的「早间开盘前瞻」当前**未在 automation 列表**（未创建或已删）；提示词文档总览表标注的时间（21:00/21:30）与 rrule（19:00/19:30/20:00）不一致，**以本表 rrule 为准**。
- 三个报告任务末尾已加"写云端"步骤（供安卓 app 拉取），见第六节。

## 三、数据源与接口（关键）
- 行情：新浪 `hq.sinajs.cn`（GBK，sh/sz/bj+代码，需 Referer）；东财 `push2`（UTF-8，f43价格/f162PE/f167PB/f168换手等 ÷100，f116市值元直接取）；腾讯 `qt.gtimg.cn`（兜底）。
- 个股 F10 画像：东财 `emweb.securities.eastmoney.com/PC_HSF10/` 五接口（CompanySurvey/BusinessAnalysis/CoreConception/ShareholderResearch，部分 gzip）+ datacenter `RPT_F10_FINANCE_MAINFINADATA`（营收净利单位元÷1e8）。
- 兜底：domain_search 行情源（westock-data / neodata）；东财 clist 跌幅榜限流用新浪 `newSinaHy.php`。
- 六大指数收盘用新浪 `s_` 前缀（成交额"万元"×10000 换亿）。

## 四、诊断系统（本地网页版 + 安卓 app 共用逻辑）
- 本地网页版：`E:/AA_Daily_A_Shares/个股推荐诊断/app.py`（端口 8765）+ `stock_kb.py`（18 档案+52 行业+116 名称映射）+ `f10_dynamic.py`（联网动态画像）。
- 三级装配：本地档案(local) → 联网动态画像(dynamic) → 行业兜底(fallback)。
- **输出去废话（用户明确要求）**：删「市场共识vs未定价」「执行前检查」「口径说明」等对每只股票一字不差的套话；只留带该股具体数字/判断的内容；标签→主线→策略三者必须自洽（高增长给右侧、防御给左侧）。

## 五、安卓 app（Flutter）
- 项目：`E:/AA_Daily_A_Shares/stock_diagnose/`（全英文路径；2026-12-04 工作区改名为 `AA_Daily_A_Shares`，app 已移回工作区内，Android 编译不受中文路径影响）。
- 4 标签：收盘报告 / 政策雷达 / 个股推荐 / 诊断。
- 工具链：JDK17(Azul) `E:/dev/jdk17`、Flutter 3.50.1 `E:/dev/flutter`、Android SDK `E:/dev/android-sdk`（platform 34/36 + build-tools 34/36）。
- 一键编译：`E:/AA_Daily_A_Shares/stock_diagnose/一键编译apk.bat`（已配国内镜像+工具链路径，纯英文+CRLF）。产物 `build/app/outputs/flutter-apk/app-release.apk`。
- 已加：AndroidManifest 的 `INTERNET` 权限 + `usesCleartextTraffic=true`（否则行情接口全失败）。
- gradle 国内镜像：`~/.gradle/init.d/aliyun.gradle` + 项目 `android/settings.gradle.kts` + flutter SDK `packages/flutter_tools/gradle/settings.gradle.kts`（已去 FAIL_ON_PROJECT_REPOS）。

## 六、云服务（三模块每天实时更新）
- applicationId `wbapp_64LGJEqI25nJGSi3753R67`；endpoint `https://stock-diagnose-15740.app.workbuddy.host`；publishableKey `wbpk_64LGJEqI25nJGSi3753R67_c7iuTVKzwsN3OzS55JO3OnijiXQfuLLS`。
- 表 `daily_reports(id, report_date TEXT, report_type TEXT, title, summary, content, updated_at)`；report_type ∈ close/policy/recommend；唯一索引(report_date,report_type)；RLS 公开读（GRANT SELECT TO anon,authenticated + POLICY USING(true)）。
- 定时任务写云端：`mcp__genie-baas__workbuddy_cloudservice_db_exec_sql` mode=write + upsert（SQL 用 sqlBase64）。
- app 匿名读：`GET {endpoint}/.cloud/database/rest/daily_reports?select=*&report_type=eq.<type>&order=updated_at.desc&limit=1` + header `x-wb-webapp-access-key: <publishableKey>`（**不是 apikey/Bearer**，后者 401）。
- content 结构：close=`{"sections":[{"heading","body"}]}`、policy=`{"items":[{"title","detail","level"}]}`、recommend=推荐池完整 JSON。

## 七、关键踩坑（勿重蹈）
1. 中文路径致 Dart AOT 编译失败 → 项目必须英文路径。
2. gradle/依赖国外源被墙 → 腾讯云（gradle 发行版）+ 阿里云（maven）镜像；gradle wrapper 的 Java 下载器拿 HTML 错误页，需 curl 手动下载解压到 `~/.gradle/wrapper/dists/<hash>/`。
3. release apk 默认无 INTERNET 权限 → 手动加。
4. Android 9+ 禁明文 HTTP → `usesCleartextTraffic=true`。
5. 云服务 SDK 是 JS，Flutter 用手写 HTTP（x-wb-webapp-access-key）。
6. adoptium JDK 下载重定向 GitHub 被墙 → 用 Azul Zulu（cdn.azul.com）。
7. `bat` 文件必须纯英文 + CRLF（UTF-8 中文会导致 cmd 拆乱命令）。

## 八、核心约定（用户明确要求）
- 数据不许留空白（多换源、多轮检索，兜底 domain_search）；博主观点三级回退（当日→最近几日→标未检索到），禁止编造/张冠李戴。
- 红涨绿跌、数据标来源+时点、内联 JS 交付前 `node --check`、Python 改后 `ast.parse`、文末固定免责声明。
- 打包归档是电脑端功能，不写进 app。
