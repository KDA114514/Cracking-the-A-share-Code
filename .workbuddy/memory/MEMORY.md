# 项目长期记忆 · A股每日报告

> 本文件是项目"地图"，供任何 Agent（含未来 opencode）快速接手。详细规范以 `E:/AA_Daily_A_Shares/A股收盘报告-完整提示词.md` 为准（唯一规范入口）。

> **【2026-12-04 架构变更 · 重要】** WorkBuddy 积分用尽，云数据库「写入」通道（exec_sql MCP）已失效，改用**本地 HTTP 服务 + WebView**：
> - 电脑端 `个股推荐诊断/app.py`（端口 8765）新增 `/report/close|policy|recommend` 路由直接吐最新 HTML，并绑定 `0.0.0.0` 供局域网访问。
> - 手机 app（`E:/AA_Daily_A_Shares/stock_diagnose/`）三个报告页全部改为 **WebView 加载** `http://<电脑IP>:8765/report/<type>`，不再走云端 JSON。电脑 IP 默认 `10.202.33.172`，app 右上角齿轮可改。
> - 定时任务不再写云端，只需生成本地 HTML/JSON/zip；21:00 打包归档定时任务已按用户要求删除（`archive_daily.py` 已移入 `99_归档/`，不再触发）。诊断页仍实时联网。

> **【2026-12-04 诊股模块增强】** ①个股诊断已支持**港股**（5 位代码直输如 `00700`，或名称如「腾讯控股」；行情走腾讯 `qt.gtimg.cn/q=hkXXXXX` GBK 源 + 新浪 `rt_hk` 兜底；港股走行业口径兜底，不查 A 股 F10）。②名称检索改为**汉字模糊匹配**（`cn_only` 只保留汉字，去掉 -W/-S/-B 等字母后缀；对港股/科创/北交所带字母的名字友好）。③内置港股名称库约 60 只（腾讯/阿里/美团/小米/汇丰/友邦/港交所等），见 `app.py` 的 `HK_NAME_MAP` 与 `diagnose.dart` 的 `hkNameMap`。
> **【2026-12-04 云端随时访问 · 已完成】** 报告已托管到**腾讯云 COS**（Bucket `stockdiagnose-1343929157`，地域 `ap-guangzhou`，公有读）。电脑端定时任务生成报告后运行 `push_cloud.py` 上传到固定文件名 `close.html`/`policy.html`/`recommend.html`；手机 app **优先本地（内网快）→ 回退公网 COS**，电脑关机/跨网络也能看。密钥存 `E:/AA_Daily_A_Shares/cloud_config.json`（勿上传/勿写进报告）。
> **【2026-12-04 报告阅读体验 · 已完成】** ①三份报告顶部标题 + 吸顶迷你目录各加折叠按钮（收起后只留一行标题 / 只留「目录」按钮）。②政策雷达「政策日历」表格改 `table-layout:fixed`，列宽 日期18% / 事件39% / 关注理由43%（事件与理由接近等宽）。③政策雷达「传闻证伪」每条可折叠；首屏结论/核心情报/传闻证伪、推荐池每只标的、诊断三部分等**所有可折叠二级标题首次打开默认折叠**（只显示标题）。④诊断系统（电脑端 `static/index.html` + app `diagnose_page.dart`）加顶部目录速达 + 三部分可折叠（默认折叠，点目录自动展开并定位）。规范已写入 `A股收盘报告-完整提示词.md` 两份副本。

> **【2026-12-04 诊断市场语境改为动态 · 已完成】** 诊断的「市场环境」不再写死 `stock_kb.py` 的 12-02 档案日期，改为按最新指数行情实时生成：①开市（09:30-11:30 / 13:00-15:00）取盘中最新，午休标「午间休市」、盘前标「盘前」、收盘后/周末标「收盘」或「最近收盘」；②日期标签随数据日期（如 `2026-12-04（周五）`）；③两市成交额 = 上证 + 深证成交额；④风格判断按 沪深300 / 中证500 / 中证1000 涨跌幅排序自动生成；⑤新增「板块温度」：东财行业板块涨跌排行（`m:90+t:2`），东财断连时用新浪 `newSinaHy.php` 兜底，领涨/领跌各取 5；⑥「主线定位」按个股所属行业在板块排行中的位置判断，不再固定说“主线是算力/科技”。Python（`app.py`）与 Dart（`quote_service.dart` / `diagnose.dart`）逻辑一致。

> **【2026-12-04 工作区改名 · 重要】** 原 `E:\AA 每日A股` 已改名为 **`E:\AA_Daily_A_Shares`**，`E:\stock_diagnose` 已移入 **`E:\AA_Daily_A_Shares\stock_diagnose`**（全英文路径，APK 编译已实测通过）。所有脚本/提示词/记忆/批处理中的绝对路径已同步替换。4 个 automation 已按新路径重建（旧 id 已删）：收盘 `aut_23f2aacdb001enyu9VjlJ1sWjo`、政策 `aut_23f2aace6001LugJSm6ZgklCZR`、推荐 `aut_2411c147a001gH622C2KZSzZhv`、补偿 `aut_23f2aacee0015CxuAE6Yk63Skw`；原「每日打包归档」任务已删除。
迁移后已 `flutter clean` 全量重建（旧目录与缓存引用已清除，APK 已重建通过）。2026-12-04 晚破例测试：19:30 政策 `aut_23f316233001nTBi3cvoZKCMjB`、20:00 推荐 `aut_23f31623500127T5Frb7xqtJ23`（周五本不该跑，prompt 已放开周几限制）；19:00 收盘与 21:00 打包按原计划。

> **【2026-12-04 app 云端数据自更新 · 重要】** 手机 app 安装一次后**无需重装即可每天拿到最新数据**：①三份报告走 WebView 实时拉取（本地 8765 → COS）；②诊断知识库 `knowledge.json`（个股档案/行业/名称映射）改为**每次启动 + 回到前台自动从云端拉取**（本地 `/api/knowledge` → COS `knowledge.json`），内置 `assets/knowledge.json` 仅作首次兜底。电脑端 `push_cloud.py` 现会先跑 `export_kb.py` 重新导出知识库，再把 `close/policy/recommend.html + knowledge.json + recommend_pool.json` 一起上传 COS。

> **【2026-12-04 三项更新（推荐池规则 / 诊断搜索 / FIRE定投）】**
> 1) **个股推荐池新规则**（已写入规范 4.1 与定时提示词）：类型1/类型2的选标名单仍只周日更新，但 **每次运行都用实时行情刷新其 price/chg**（与类型3/4 价格同步）；每类最多 4 只标的；类型1/2 退出机制（两段式清除）：先现预期/走出修复、或均线破位/见顶 K 线/逻辑动摇 → 本次删除进 `removed`（调出提醒）、下次彻底清除；「调出提醒」区已加到电脑端 `static/index.html`（读 `pool.removed`）与推荐池 HTML 规范。
> 2) **诊断搜索修复**（电脑 + 手机同步）：港股名称搜索接了东方财富在线联想（解决只能搜代码不能搜名字）；修复「比亚迪股份」误配 A 股「比亚迪」的模糊方向（改为查询⊆名称）；新增模糊搜索 + 多候选点选（`/api/suggest?q=` 返回 candidates，电脑下拉 + 手机 ActionChip），如「中芯国际」同时列出 A 688981 / 港 00981。
> 3) **FIRE定投更正**：收盘报告博主表原「Fire定投 未检索到」为看错账号，已改为微信公众号「FIRE定投」12-04实际发文《又一波砸盘！反弹结束了？》的观点，并重新上传 COS。

> **【2026-12-04 软件改名「玩转A股」 + 打包停用 + 电脑端同步】**
> 1) 软件名称改为「玩转A股」（app 显示名与电脑端网页标题）；内部项目目录 `stock_diagnose` 与 Android `applicationId` 不改（避免覆盖安装冲突）。
> 2) 「每日报告打包归档」定时任务已删除（21:00 不再打 zip），`archive_daily.py` 已移入 `99_归档/`，不再触发。
> 3) 电脑端发布包新增 `sync_reports.py + 更新报告.bat`（位于 `E:/AA_Daily_A_Shares/发布/电脑端发布/`）：朋友双击即从 COS 公网拉取最新三份报告 + 推荐池，零密钥，无需重新打包。发布包名 `玩转A股-电脑端-YYYYMMDD.zip`。

> **【2026-12-04 搜索/HK/BJ/科创 + 手机表格 + 类型1/2 重选】**
> 1) 诊股搜索：东财联想放宽到科创板（`Classify=23`）、北交所（`NEEQ`）、港股（`Classify=HK` 且代码以 0 开头），过滤期货/窝轮牛熊证/基金/板块等噪音；电脑 `em_suggest_multi` 与手机 `QuoteService.suggestMulti` 同步，均支持汉字模糊 + 多候选点选。
> 2) 港股个股信息：新增 `em_stock_hk`（`app.py`）与 `QuoteService.emHK`（Dart），补总市值/流通市值/PE/PB/行业/换手/成交额；港股 `asof` 标「港股实时行情（最新）」。
> 3) 北交所：新浪 `bj` 行情返回 0 价时用东财 `em_quote`（`0.XXXXXX`）兜底；手机 `sina()` 修正北交所 `bj` 前缀；老 4/8 开头代码的东财名后缀「(已切换)」自动去除。
> 4) 手机表格：三份 HTML 在 `@media(max-width:720px)` 给表格容器加 `overflow-x:auto`（收盘/推荐 `.card`、政策 `section`）、表格 `min-width:500px`，手机上可左右拖动查看被遮挡列，桌面端不变。
> 6) 横屏省空间：①app 顶部标题栏（收盘/雷达/推荐/诊断共用）右侧加「收起/展开标题」按钮，收起后高度 56→36、字号 20→14，状态存 `SharedPreferences('appbar_collapsed')`；②收盘 HTML 的「每日简报/每日深度分析」标签栏在 `@media(max-width:1024px)` 下缩小（padding 7px、字号 13px），并带「收起 ▲」按钮可折成一条细条（仅移动端显示，桌面端不变）。
> 5) 类型1/2 重选（12-04 收盘）：类型1 圣泉集团(605589)/林洋能源(601222)/安科瑞(300286)，类型2 凯赛生物(688065)/恒实科技(300513)/金禾实业(002597)；国电南瑞(600406) 因「错杀已修复」调出并写入 `removed` 调出提醒。

## 一、项目全貌
「A股每日报告」= 电脑端定时任务（agent 生成报告）+ 本地网页诊断程序 + 安卓 app（Flutter），三者共享同一套设计规范。

- **唯一规范入口**：`E:/AA_Daily_A_Shares/A股收盘报告-完整提示词.md`（五部分：收盘报告/早盘前瞻/政策雷达/个股推荐诊断/打包归档）。改任何规范先改它。

## 二、定时任务（4 个 automation，本地 GMT+8；时间以 rrule 为准）
| 任务 | 触发 | id |
|---|---|---|
| 收盘报告 | 交易日 19:00（不变） | aut_23f2aacdb001enyu9VjlJ1sWjo |
| 政策舆情雷达 | 周一~四+周日 **19:15** | aut_2497560fa001IXqHVOSFSmosD0 |
| 个股推荐 | 周一~四+周日 **19:30** | aut_2497560fc0014c28AflTqpJbMi |
| **周度策略**（新增 2026-12-06） | **周日 19:45** | aut_2497560ff001REV4x693eQ30jT |
| 补偿任务 | 按 automation 配置（未动） | aut_23f2aacee0015CxuAE6Yk63Skw |

> 2026-12-06 调整：雷达 19:30→**19:15**、推荐 20:00→**19:30**、收盘不变；新增「周度策略」周日 19:45。
> automation 不支持改提示词，只能删除重建，所以雷达/推荐的 id 变了（运行记录归零，但 memory.md 历史仍沿用原 uuid 路径）。

- 收盘=交易日；政策/推荐=周一~四+周日（周日为次周开盘前更新，周五六不跑）。
- 「每日打包归档」21:00 定时任务已删除，不再自动打 zip。
- 注：提示词文档里的「早间开盘前瞻」当前**未在 automation 列表**（未创建或已删）；提示词文档总览表标注的时间（21:00/21:30）与 rrule（19:00/19:30/20:00）不一致，**以本表 rrule 为准**。
- 三个报告任务末尾已加"写云端"步骤（供安卓 app 拉取），见第六节。

## 三、数据源与接口（关键）
- 行情：**首选通达信数据桥 `tdx-bridge`（Go，TCP 7709 主板，见第九节；港股 7727 已于 2026-12-05 下线）**；桥不可用时回退新浪 `hq.sinajs.cn`（GBK，sh/sz/bj+代码，需 Referer）；东财 `push2`（UTF-8，f43价格/f162PE/f167PB/f168换手等 ÷100，f116市值元直接取）；腾讯 `qt.gtimg.cn`（兜底）。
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
- 报告页：WebView 通用组件 `lib/pages/report_webview.dart`；`ReportServer` 改为**本地 8765 与 COS 并发竞速**（本地 0.9s / 云端 8s 超时，首个成功即用），首屏与手动刷新 0.1~0.6s。**已取消 3 分钟定时自动刷新**（2026-12-05 用户要求），只留右下角刷新按钮 + 回前台静默补一次（不显示 loading，内容没变不重渲染）。
- 主题：`lib/theme.dart` 动态 `AppColors`（浅色/深色两套，涨红跌绿不变）+ `main.dart` 的 `ThemeMode`，设置里「深夜模式」开关，`shared_preferences` 持久化。深色下标题栏用 `#16203A`（原来是亮蓝 `#6EA8FF`，跟暗色页面割裂）。
- **报告页深色**：三页是 WebView 里的电脑端 HTML，`report_webview.dart` 在 `</head>` 前注入 `_darkCss`（覆盖全部 CSS 变量 + 表头/标签/徽章/免责声明等写死浅色处；图表 canvas 用 `invert(1) hue-rotate(180deg)`）。新增 HTML 样式不要写死浅色，否则深色下漏白。
- 诊断页：顶部目录速达 + 三部分可折叠，默认全部折叠；`_run` 有 try/catch 兜底，异常不会卡 loading。
- 已加：AndroidManifest 的 `INTERNET` 权限 + `usesCleartextTraffic=true`（否则行情接口全失败）。
- gradle 国内镜像：`~/.gradle/init.d/aliyun.gradle` + 项目 `android/settings.gradle.kts` + flutter SDK `packages/flutter_tools/gradle/settings.gradle.kts`（已去 FAIL_ON_PROJECT_REPOS）。

## 六、云托管（三模块每天实时更新）
- **腾讯云 COS**（公有读）：Bucket `stockdiagnose-1343929157`，地域 `ap-guangzhou`，固定文件名 `close.html` / `policy.html` / `recommend.html`（另有 `recommend_pool.json`）。
- 上传：电脑端 `E:/AA_Daily_A_Shares/push_cloud.py`（标准库手写 COS 签名），读 `E:/AA_Daily_A_Shares/cloud_config.json` 的 SecretId/SecretKey（勿外传、勿写进报告）。
- app 读：本地内网优先 → 公网 `https://stockdiagnose-1343929157.cos.ap-guangzhou.myqcloud.com/<type>.html` 兜底。
- 旧 WorkBuddy 云数据库方案（`wbapp_...` / `daily_reports` / `x-wb-webapp-access-key`）**已废弃**，积分用尽后停用；不要再按旧方案写库。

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

## 九、通达信数据桥 tdx-bridge（Go，2026-12-05 接入）
> 目标：把行情从「公网 HTTP（新浪/东财/腾讯，易反爬限流）」换成「通达信 TCP 二进制协议」。

- 源码/产物：`E:/AA_Daily_A_Shares/数据源/tdx-bridge/`，产物 `tdx-bridge.exe`（约 12.9 MB，纯静态，无需装 Go）。
- 数据源库：`E:/AA_Daily_A_Shares/数据源/tdx-network-source/`（用户提供，`go-tdx` + `tdxlib` + `injoyai-base`，go.mod 用 replace 指向本地目录，不联网拉依赖）。
- Go 工具链：`E:/dev/go/bin/go.exe`（1.27.4，便携版解压在 `E:/dev/go`，只用于编译，运行时不需要）。
- 协议分工：**A股/北交所 = 主行情 TCP 7709**。扩展行情 `TdxExHq` TCP 7727（港股 `market=31`）**已移出桥的路由与 app 调用链**（2026-12-05 港股下线），库还在，需要时可再挂。
- 监听：默认 `0.0.0.0:9010`（手机同一局域网可访问），`-addr 127.0.0.1:9010` 可只开本机。启动：`启动数据桥.bat`。
- 接口：`/health`、`/stock`（行情+市值+PE/PB+换手+行业，A股）、`/quote`、`/kline`、`/index/quote`、`/finance`、`/hk/stock`、`/hk/quote`、`/hk/kline`、`/codes`、`/search`、`/blocks`、`/industry`、`/diag/sources`。
- 缓存：进程内 TTL（行情 2~5s、K线 20s、财务/统计 10min、代码表 12h、板块 2h）+ 磁盘缓存 `数据源/tdx-bridge/data/*.json`；同 key 并发用 singleflight 合并；最多 4 个并发 TDX 调用。
- **单位坑（已修正）**：`tdxlib` 的 finance 解码把资产/负债/利润类字段按「万元 ×10000」，实测原始单位是**千元**，输出会整体大 10 倍（茅台净资产 2.712e12），桥里统一 `÷10` 后才是元。**股本类（总股本/流通股本）单位是万股，×10000 是对的，不能一起除。**
- 数据口径：K线时间 `2026-12-04T15:00:00+08:00`（日线 15:00）、价格元不复权、Volume 单位**手**、成交额元、空结果 `null`。
- 已确认不可用的项：本机连的服务器 `block_hy.dat`（行业板块成分文件）返回 0 字节 → 桥的行业映射为空，`app.py` 对「行业」这一项单独回退东财 `em_stock`/`f10_industry`，其余字段仍用通达信。`concept/style/region` 板块、`tdxhy.cfg`、`zhb.zip→tdxzs.cfg` 均正常。
- 降级策略（关键）：`个股推荐诊断/tdx_bridge.py` 任何异常都返回 `None`；`app.py` 与 Dart `quote_service.dart` 都是「桥优先 → 原来公网接口兜底」，桥没启动不会白屏。
- 港股口径（不编造）：通达信扩展行情只给 现价/昨收/开高低/成交量/日K，**不给名称、F10、市值、PE/PB、行业、换手**。桥里这些字段一律 `null`；名称取腾讯、估值取东财 `secid=116.xxxxx`，两边都拿不到就显示「—/未获取」，绝不用 A 股口径顶替。
- 手机端：`quote_service.dart` 里 `bridgeHost = ReportServer.host`（沿用 8765 的局域网 IP）、`bridgePort = 9010`，超时 2.5s 快速失败后走公网。

## 十、目录结构（2026-12-05 整理）
> 完整导航见 `E:/AA_Daily_A_Shares/README.md`。

- **根目录保持不动（定时任务提示词硬编码，automation 只能删不能改）**：`A股收盘报告-完整提示词.md`、`push_cloud.py`、`cloud_config.json`、`收盘报告/`、`政策舆情报告/`、`个股推荐/`、`个股推荐诊断/`、`.workbuddy/`。
- **`stock_diagnose/` 也必须留在根目录**：`个股推荐诊断/app.py` 用 `os.path.dirname(BASE)` + `stock_diagnose/assets/knowledge.json` 找知识库，两者必须同级。
- 归位后的新目录：`数据源/`（tdx-bridge + tdx-network-source + 原始 zip）、`发布/`（pack_desktop.py + 电脑端发布/）、`文档/`、`99_归档/`（旧副本/旧打包/旧电脑端程序/已停用 archive_daily.py）。
- `_segments/`、`腾讯云OSS-API/` 是用户自行整理的目录，**不动**。
- E 盘根目录已清空本项目文件（`MEMORY.md` / `A股收盘报告-完整提示词.md` / `opencode工作交接提示词.md` / `REAL WORK SITUATION MEMORY.md` / `AA 每日A股*.zip` 均已归位或归档）。

## 十一、诊股只做全 A 股（2026-12-05）
- 用户确认港股资料抓不全，**港股整体下线**，诊股范围 = 全部 A 股个股。
- 代码段白名单（`is_stock_code` / `isStockCode`，Py 与 Dart 各一份、保持一致）：沪 `600/601/603/605/688/689`、深 `000/001/002/003/300/301`、北交所 `430/83x/87x/88x/920`。
- 双保险：① 白名单外的 6 位代码（ETF/LOF/基金/债券，如 `510300`、`487001`）与 5 位港股写法（`00700`/`700`）在 `resolve_code` 直接判「未能识别」；② 解析到代码但取不到有效行情（停牌/退市/非个股）时 `build_diagnosis` 返回「未查到有效行情」，不输出空壳档案。
- 东财联想同步收紧：只收白名单代码，并继续用 `Classify` 噪音集合过滤。

## 十三、通达信桥的能力边界（2026-12-05 实测校准）
> 用户反馈「同一字段两个源数值不一样，有时是假数据」→ 逐项对比 8 只样本后定位并修复。

- **结论：通达信只供行情，基本面回东财。**
- 实测一致（可直接用）：价/昨收/开高低/涨跌幅/成交额/成交量(手)/总市值/流通市值/换手率/五档/K线/股本与财务原始科目。
- 实测不一致（**禁止替代**）：
  - `PE(TTM)`：000001 5.44 vs 4.53、688981 129.6 vs 113.5、920116 122.6 vs 236.3（差 48%）—— `tdxstat.cfg` 与东财 TTM 口径不同。
  - `PB`：601398 0.75 vs 0.83、000001 0.42 vs 0.50、600036 0.77 vs 0.90 —— 净资产含少数股东权益 vs 归属母公司权益。
  - `industry`：`block_hy.dat` 返回 0 字节，取不到。
  - `board`：通达信给「沪市主板」、东财给「贵州板块」，**语义不同**。
- **代码现状**
  - 桥 `buildFundamental`：删除 `pe`/`pb` 输出；`board` 改名 `market_board`；新增 `suspended`、`volume_unit`、`total_shares`/`float_shares`；TDX 统计挪进 `stat{}`（带 `stat_date`，仅存档）。
  - `app.py`：行情走桥；`e = em_stock(code) or {}`、`t = tencent_stock(code) or {}` 恒执行，PE/PB/行业/board 与接入前一致。
  - Dart `QuoteService.quote()`：东财 → 通达信(行情) → 新浪。
- **回归验证方法**：`python 个股推荐诊断/…` 用 `build_diagnosis` 与 `em_stock` 对拍 PE/PB/industry/board，8 只样本必须完全相等。


## 十四、报告历史化 + 周度策略（2026-12-06）
### 14.1 报告从「覆盖式」改成「可回看」
- **收盘报告**：可看 **上周五 + 本周之内（周一~今天）** 的全部交易日。
- **政策雷达**：可看 **最近 5 次更新**（滚动）。
- **个股推荐 / 周度策略**：只保留最新一份，无日期条。
- 规则实现：根目录 `report_index.py`
  - `close_window()`：本周一往前推 3 天 = 上周五；只列窗口内**实际存在**的文件。
  - `select()`：close 走窗口过滤、policy 取前 5、其余取 1。
  - `resolve(base, kind, date8)`：按类型+日期取文件，不传日期取最新。
- 上传（`push_cloud.py` 已重写）：
  - 最新：`close.html` / `policy.html` / `recommend.html` / `weekly.html`（兼容旧客户端）
  - 归档：`close-YYYYMMDD.html`、`policy-YYYYMMDD.html`（**只传索引窗口内的日期**，不搬更早历史）
  - 索引：`reports_index.json`＝`{close:[], policy:[], recommend:[], weekly:[]}`，每项 `{date,label,file}`
- 本地接口（`app.py`）：
  - `GET /api/report_list?type=close|policy|recommend|weekly` → `{ok,type,items:[{date,label,file}]}`
  - `GET /api/report_list`（不传 type）→ `{ok,reports:{...}}`
  - `GET /report/<type>?date=YYYYMMDD`；不传 date 取最新
  - `REPORT_DIRS` 新增 `weekly: ('周度策略','周度策略')`
- 安卓端：`ReportServer.fetchReportList()` + `fetchHtml(type, date:)`；`ReportWebView` 顶部加日期胶囊条（只有多份时才显示），深色/竞速/无定时刷新等既有行为不变。

### 14.2 新增「周度策略」模块（第五个标签页）
- 触发：**周日 19:45**（`45 19 * * 0`），2026-12-06 起生效；当天不预生成内容。
- 输入：周五收盘报告 / 周日推荐池 / 周日政策雷达（重点看**下周政策日历表**）/ 隔夜美股（含美股下周 23 小时交易制度）/ 周末国际局势。
- 权重：收盘 15% + 推荐 20% + 雷达 25% + 周末外围 40%（体现在采信度与排序，不输出打分表）。
- 输出：`周度策略/周度策略-YYYYMMDD.html`，固定 4 块 = 本周定调 / 周级别走势推演（乐观·中性·谨慎）/ 胜率前二的进场时机（**只写交易日，不写时间点**）/ 性价比排名 3~5 只建仓标的。
- 页面：`lib/pages/weekly_page.dart`（type=`weekly`），底部导航新增「周策略」，共 5 个标签。
- 规范：`A股收盘报告-完整提示词.md` 新增「第六部分 · 周度策略」与「五之二、报告的历史查看规则」。


## 十五、v0.1.2 改版评估 + 服务加固（2026-12-06）
### 15.1 评估对象
朋友的 v0.1.2：Tauri 2（Rust）桌面壳 + React 19/Vite 8/TS 7 + `web/src/core/` TS 数据层 + Python app.py + Go `tdxserver/`。
**视觉不是新东西**：`web/src/styles/global.css` 与本地 `static/index.html` 的 CSS 变量、类名逐条一致。

### 15.2 亮点（工程化）
1) 双通道数据源：Tauri 内走 TS core（Rust reqwest 转发，绕 CORS/GBK），浏览器回退 Python API。
2) 子进程生命周期：300ms 端口探测、已在监听不接管、退出 kill、config.json 外置、顺带拉起 9010。
3) 原生 HTTP 命令 + 原始字节解码（GBK）。
4) 窗口细节：`visible:false` 再 show、`--secondary-monitor` 副屏最大化。
5) 类型化契约 + hooks 三态（loading/failed/empty）；Vite dev proxy。
6) Go `go-tdx` 库化 + 少量测试。

### 15.3 短板
只有推荐/诊断两页（无收盘/雷达/周策略/历史）；TS core 与 Python 双写且已漂移；仅桌面（无安卓）；仍保留港股；无 CI/LICENSE。

### 15.4 采纳（已落地）
- `GET /health`（版本/pid/uptime/报告计数/桥在线）
- `OPTIONS` 预检 204；`Cache-Control: no-store`；`X-Content-Type-Options: nosniff`
- `do_GET` 统一异常兜底 → JSON 500
- `启动.bat`：端口探测单实例、`python`/`py -3` 双探测、`PORT`/`HOST` 环境变量
- `文档/API.md`、`文档/改版评估-20261206.md`
- 打包说明补 `/health`、`/report/weekly`、`?date=`，删 `/hk/stock`

### 15.5 不采纳
React+Tauri 重写（丢安卓/5 标签）、TS core（双写漂移）、替换 Go 行情服务（回归成本高）、港股。

### 15.6 版本
Flutter `1.1.0+2`；app.py `APP_VERSION = 1.1.0`。


## 十六、报告页脱离局域网（2026-12-06 · v1.1.1）
### 16.1 故障现象
手机用 5G（非局域网）打开「个股推荐」→ 一直显示「暂无个股推荐。请确认电脑端已运行启动.bat…」。

### 16.2 根因
`reports_index.json` 里 recommend 有一条 `{date:20261204}`；客户端据此把 `_sel` 设成 20261204，
于是去取 `recommend-20261204.html`。但 `push_cloud.py` 对 recommend/weekly **只传固定名**
`recommend.html` / `weekly.html`，没有按日期归档 → 404；本地 8765 又连不上 → 空态。

### 16.3 修复
- `lib/services/report_service.dart`：新增 `latestOnly = {'recommend','weekly'}`；
  `fetchHtml` 对 latestOnly **忽略 date**，永远取 `<type>.html`；
  `fetchReportList` 改为局域网 + COS 并发竞速（原来是先等本地 900ms 超时再问云端）。
- `lib/pages/report_webview.dart`：latestOnly 类型**跳过日期列表请求**，直接取 HTML（少一次往返）。
- `close_page / policy_page / recommend_page`：空态文案去掉「同一局域网」的要求，改为更新时间提示。
- 版本 `1.1.0+2` → `1.1.1+3`。

### 16.4 结论
四个报告页（收盘/雷达/推荐/周策略）都能**纯公网**查看；局域网内自动走电脑端，外网自动走 COS。
诊股（诊断页）仍需电脑端在线——它要用本地行情桥，无法云端化。


## 十七、诊断页纯公网可用 + 横屏隐藏标题（2026-12-06 · v1.1.2）
### 17.1 结论
诊断本来就只依赖公开接口（东财行情/F10、新浪指数/行业、东财行业板块），**不需要电脑端**；
问题在于「桥优先、失败再回退」的串行写法，外网时要先白等 2.5s 桥超时，像不能用。

### 17.2 改动
- `quote_service.dart`：新增 `_firstOk<T>()` 并发竞速助手。
  - `quote()`：东财优先；失败时 `tdA()` 与 `sina()` 同时发。
  - `sinaIndices()`：`tdIndices()` 与新浪批量接口同时发（原来串行，实测 2626ms → 87ms）。
  - `sectorRank()`：东财与新浪同时发（原来东财两次超时后才用新浪）。
  - 东财/新浪结果都带 `src`（东方财富 / 新浪），通达信原本就有。
- `diagnose.dart`：`buildDynamicKb` 的 5 个 F10 请求改 `Future.wait` 并发；取不到行情时的
  提示改成网络问题，不再说代码格式。
- `diagnose_page.dart`：结果头显示「行情：<来源>」；搜索示例去掉港股 `00700`。
- `main.dart`：横屏时 `appBar = null`（整条 0 高度），顶部 20px 小把手点击恢复；
  横屏 AppBar 多一个「隐藏标题栏」按钮；`didChangeMetrics` 转屏时重置展开状态。

### 17.3 自检脚本
`stock_diagnose/tool/offline_check.dart`：把 `bridgeHost` 设为不可达（10.255.255.1），
`dart run tool/offline_check.dart` 应全部在 200ms 内返回非空（不进 APK）。

### 17.4 边界
诊股仍要手机能上网（公开接口）；完全离线（飞行模式）无法诊断。行情来源以「行情：」那一行为准。


## 十八、发布打包规则（2026-12-06 · v1.1.3）
### 18.1 安卓按 ABI 拆分
- 构建命令：`flutter build apk --release --split-per-abi`
- 产物：`app-arm64-v8a-release.apk`（主推）、`app-armeabi-v7a-release.apk`（老机型）。
- **不要再出 52 MB 的万能包**：`--split-per-abi` 把三套 so 分开，各自约 19~21 MB。
- 本地文件名：`玩转A股.apk`（arm64）+ `玩转A股-armeabi-v7a.apk`。
- Release 资产用 ASCII 名：`WanZhuanA-Gu-1.1.3-arm64-v8a.apk` / `-armeabi-v7a.apk`。

### 18.2 电脑端包
- `发布/pack_desktop.py`：**已移除 `push_cloud.py`**（发布者工具，用户不需要）。
- 其余 17 个文件 / 5.5 MB；`tdx-bridge.exe` 占大头（约 13 MB，压缩后 5 MB），属可选但有用，保留。

### 18.3 发布流程
1. `flutter analyze lib` 无 error → 构建 → 校验 versionName/签名/SHA256；
2. 同步 `开源版/` 与 `ghpush/` 的文档；
3. push 分支 → 提 PR → 合并 `main`；
4. 以 `main` 为 target 建 tag `vX.Y.Z` + Release，上传 2 个 APK + 1 个桌面 zip。

### 18.4 仓库体积纪律
- 仓库不提交 APK / zip / exe / `__pycache__`（`.gitignore` 已覆盖）。
- `web/` 与 `tdxserver/` 是朋友的改版，**保持零改动**。


## 十九、架构分层（2026-12-07 · v1.1.4）
### 19.1 背景
朋友指出「重构过的现代框架、解耦、分模块又被抛弃了一部分」。`web/` 与 `tdxserver/` 确实一直保留、
未改动；真正的屎山风险在本地：`app.py` 1000+ 行、`lib/logic/diagnose.dart` 786 行单类。

### 19.2 Python 分层（个股推荐诊断/）
- `app.py`：入口，只引导 `sys.path` + `server.main()`。
- `server.py`：HOST/PORT、端口占用提示。
- `core/`：`config.py`（路径/版本/UA/免责声明）、`net.py`（http_get）、`codes.py`（市场判断/代码段/汉字提取）。
- `data/`：`eastmoney.py`、`sina.py`、`tencent.py`、`bridge.py`，各自容错、只产统一字段。
- `services/`：`suggest.py`（名称解析）、`market.py`（环境/板块）、`knowledge.py`（档案三级装配）、`diagnose.py`（编排）。
- `api/handler.py`：只解析 URL、调 service、发响应。
- `tests/test_units.py`：11 条不联网单测（代码规则 / 报告窗口 / 板块命中 / 路由冒烟）。

### 19.3 Dart 分层（stock_diagnose/lib/logic/）
- `format.dart`：yi/pct/ratio/mvClass/peLevel/indexLink/cnOnly/isStockCode。
- `naming.dart`：resolveCode / suggestCandidates。
- `kb_builder.dart`：classifyTag / strategyOf / fallbackKb / buildDynamicKb。
- `market.dart`：sectorHit / sectorNote / mainlineHint / marketEnv。
- `report_parts.dart`：part1 / part2 / part3 / qSnapshot。
- `diagnose.dart`：只保留 `DiagnoseLogic` 编排层，对外签名不变。
- `test/`：9 条单测（格式化 / 代码规则 / 板块 / 三段输出）。

### 19.4 验收
- 静态接口逐字节一致（pool 22599B / knowledge 69004B / index 20316B / report 45548B / list 210B）。
- `/api/diagnose` 字段键与 part1/2/3 行数（4/15/9）一致。
- 电脑端 zip 解压到全新目录、PORT=8799 启动实测通过。

### 19.5 规矩（写进 ARCHITECTURE.md）
- 数据源 URL 只许出现在 `data/`；handler 不许写业务；页面不许拼行情 URL。
- 代码段规则只有 `core/codes.py` 与 `format.dart` 两份（语言不同），其它地方一律调用。
- 新功能落点：纯格式 → format；新数据源 → data/xxx.py；新接口 → api/handler + services；新页面 → pages/。
- 每次改动至少跑：`python -m unittest discover -s tests`、`flutter analyze lib`、`flutter test`。

### 19.6 web/ 定位
`web/`（React + Tauri）保留、不删、不改；作为桌面端可选前端（浏览器模式走 `/api`，Tauri 模式走 TS core），
不参与主链路，发版不依赖 Node/Rust。


## 二十、持仓评估（2026-12-07 · v1.2.1）
### 20.1 形态
第 6 个标签「持仓」：用户输入名称模糊搜索（或代码）→ 填手数/成本（1 手 = 100 股）→
**手机端本地计算**配置结构 + 行情推演 + 逐股观察建议。不依赖电脑端，不接第三方登录。

### 20.2 文件（全部在 App 内）
- `lib/logic/portfolio.dart`：评估引擎（纯函数 + 组装）。
- `lib/pages/portfolio_page.dart`：第 6 个标签，名称搜索 + 手数/成本 + 结果。
- `lib/services/quote_service.dart`：新增 `kline`（新浪日 K）与 `tencent`（PE/PB）。
- 后端不再有持仓接口；`api/handler.py` 恢复为 GET/OPTIONS。

### 20.3 规则
- 2% 法则、8% 止损线、深套 20% 不补仓、MA20/MA60 顺势、机会成本清理小仓弱票。
- 单票 30%、前三 60%、单行业 40% 上限；偏离 MA20 超 12% 且有 20% 浮盈 → 分批止盈。
- 风险汇总用「单笔最大风险」对比 2%，不是把多只风险相加。

### 20.4 隔离与独立性
- 只影响持仓页；其他 5 页与定时任务零改动。
- 行情/K线/行业取新浪、腾讯、东财公开接口，断网时只有这一页提示。
- 后端不参与持仓计算，手机可完全脱离电脑端。

### 20.5 历史
同一天的「同花顺登录」方案已按用户要求整体还原（删除 ths_adapter / 登录路由），
改为手动录入，避免私有协议与账号风险。


## 二十一、自选建议 + 持仓优化 + 历史（2026-12-07 · v1.3.0）
### 21.1 自选
- `lib/services/favorites_store.dart`：本地收藏（SharedPreferences `favorites_v1`）。
- `lib/logic/favorites.dart`：每日买入建议（多头回踩 MA20 / 不追高 / 空头不买 / 等突破）。
- 诊断页结果右上角星标；推荐页顶部「我的自选」卡片（可折叠、可刷新、回前台自动刷新）。

### 21.2 持仓优化
- `lib/logic/optimizer.dart`：
  - 方案 A：标的不变，目标仓位按大盘 60/70/80%，单票 ≤25%、行业 ≤35%，按手数取整并受现金约束。
  - 方案 B：从候选池（银行/电力/黄金/煤炭/保险/医药/电子/券商）按大盘状态挑 1~2 只，
    要求非空头且行业未超配，权重 8%，通过稀释超配仓位或新增资金实现。
- 持仓页点「优化建议」先弹窗问新增资金，再展示两个可折叠方案。

### 21.3 历史
- 每次优化保存快照到 `portfolio_history_v1`，最多 10 条，点「填入」恢复持仓与现金。

### 21.4 隔离
- 仍全部在 App 内；后端无改动，断网只影响相关卡片。
- 新增测试：`test/optimizer_test.dart`（3 条）+ 既有 15 条，共 18 条。

### 21.5 修复：收藏后推荐页不刷新（v1.3.1）
- 现象：诊断页点星标后，推荐页仍显示「我的自选（0）」。
- 根因：`main.dart` 用 `IndexedStack` 保活所有标签页，推荐页只在 initState 加载一次。
- 修复：`FavoritesStore` 增加 `revision` ValueNotifier，`toggle` 时自增；
  推荐页监听并重新拉取；星标改为带文字的「★ 收藏 / 已收藏」。
### 21.6 修复：优化建议按钮禁用（v1.3.2）
- 根因：按钮 `onPressed` 依赖 `_data != null`，必须先用过「评估持仓」。
- 修复：改为「有持仓即可点」；点击后若未评估，先自动评估再问新增资金。
- 样式改为 tonal，避免与禁用态混淆。
### 21.7 修复：首次收藏不可变列表（v1.3.3）
- 根因：`FavoritesStore.load()` 空数据返回 `const []`，`toggle()` 对常量列表 `add` 抛
  `Unsupported operation: Cannot add to an unmodifiable list`。
- 修复：空值返回 `<FavoriteStock>[]`；`toggle` 用 `List.of` 复制后再改。
- 回归测试：`test/favorites_test.dart`（空列表收藏/取消）。
### 21.8 主动删除自选与历史（v1.3.4）
- 自选：`FavoritesStore.remove(code)`；推荐页每条带删除按钮（确认后删除，revision 触发刷新）。
- 历史：每条带删除按钮，另有「清空全部」；均二次确认。
- 测试：`test/favorites_test.dart` 覆盖 remove。

