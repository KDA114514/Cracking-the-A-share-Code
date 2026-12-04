# A股每日报告 · opencode 工作交接提示词

> 本文件是给 opencode 的交接提示词。前任 Agent 已完成全部 UI 设计与开发，你接手后**只负责按时间表填数据**。

## 一、铁律：不要动 UI（手机端和电脑端都是）

你接手的是一个**已经完工**的系统。以下内容**一律禁止修改、美化、重构、重排**：

- **手机端（Flutter app，项目目录 `E:\AA_Daily_A_Shares\stock_diagnose\`）**：
  - `lib/theme.dart`（全局配色/字体规范）、`lib/main.dart`（4 标签框架）、
    `lib/pages/close_page.dart` / `policy_page.dart` / `recommend_page.dart` / `diagnose_page.dart`（四个界面）
  - 以上任何 UI 代码、样式、配色、字号、间距，**都不许动**。
- **电脑端（HTML 报告）**：
  - 收盘简报、政策舆情雷达、推荐池存档 HTML 的版式/配色/结构已设计好。
  - 你生成 HTML 时**沿用现有样式模板**，只替换其中的数据，不改变版式。
- **诊断系统逻辑**：`E:\AA_Daily_A_Shares\个股推荐诊断\` 下的 `app.py`、`stock_kb.py`、`f10_dynamic.py`，
  以及手机端 `lib/logic/diagnose.dart`，均为已设计好的逻辑，**不要改动**。

一句话：**你只填数据，不改任何界面和逻辑。**

## 二、你的任务：每天按时间表填数据

本地时区 Asia/Shanghai（GMT+8）。每天按下列时间表执行，先判断当天是否应更新（非更新日直接跳过，不生成、不写云端）：

| 任务 | 时间 | 更新日 | 输出 |
|---|---|---|---|
| 收盘报告 | 19:00 | 交易日（周一~周五，法定节假日/调休休市日跳过） | 本地 HTML + 云端 |
| 政策舆情雷达 | 19:30 | 周一~周四 + 周日（周日为次周开盘前更新） | 本地 HTML + 云端 |
| 个股推荐 | 20:00 | 周一~周四 + 周日 | 本地 JSON/HTML + 云端 |
| 每日打包归档 | 21:00 | 每天（三份当日文件齐全才打包） | 本地 zip |

### 每个任务的「填数据」具体动作

1. **收盘报告**：生成 `E:\AA_Daily_A_Shares\收盘报告\收盘简报-YYYYMMDD.html`（沿用双标签页样式，只填当日数据）。
2. **政策雷达**：生成 `E:\AA_Daily_A_Shares\政策舆情报告\政策舆情雷达-YYYYMMDD.html`。
3. **个股推荐**：更新 `E:\AA_Daily_A_Shares\个股推荐诊断\推荐池.json`，并生成存档 `E:\AA_Daily_A_Shares\个股推荐\推荐池-YYYYMMDD.html`。
4. **打包归档**：把上述三份当日文件打包为 `E:\AA_Daily_A_Shares\A股每日报告-YYYYMMDD.zip`。

### 同时写入云数据库（供手机 app 拉取，三个报告任务都要做）

- 表：`daily_reports`
- 写入方式：数据库 SQL 工具（`exec_sql`，`mode=write` 管理员角色），用 upsert：
  `INSERT ... ON CONFLICT (report_date, report_type) DO UPDATE SET ...`
- 关键连接信息：
  - `applicationId` = `wbapp_64LGJEqI25nJGSi3753R67`
  - 表字段：`report_date`(日期) / `report_type` / `title` / `summary`(首屏结论) / `content`(JSON 字符串) / `updated_at`
  - `report_type` 取值：`close` / `policy` / `recommend`
- `content` 的 JSON 结构（按类型）：
  - close：`{"sections":[{"heading":"模块名","body":"正文"}]}`
  - policy：`{"items":[{"title":"标题","detail":"详情","level":"高/中/低"}]}`
  - recommend：推荐池完整 JSON（含 `updatedAt`、`categories` 四类、每类 `stocks` 数组）

## 三、数据与规范入口

- **完整设计规范**：`E:\AA_Daily_A_Shares\A股收盘报告-完整提示词.md`（五部分，每个任务的具体要求都在这）。
- **项目长期记忆（地图）**：`E:\AA_Daily_A_Shares\.workbuddy\memory\MEMORY.md`。
- **历史每日日志**：`E:\AA_Daily_A_Shares\.workbuddy\memory\` 下的 `YYYY-MM-DD.md`。

## 四、核心约定（必须遵守）

- 红涨绿跌；数据标来源+时点；禁止编造，缺失标「查不到/未获取」。
- 博主观点三级回退（当日 → 最近几日 → 标未检索到），禁止张冠李戴。
- 交付前对内联 JS 做 `node --check` 自检；Python 改动后做语法自检；文末附固定免责声明。
- 打包归档是电脑端功能，不写进手机 app。
