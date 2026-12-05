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
| 收盘报告 | 交易日 19:00 | aut_23f2aacdb001enyu9VjlJ1sWjo |
| 政策舆情雷达 | 周一~四+周日 19:30 | aut_23f2aace6001LugJSm6ZgklCZR |
| 个股推荐 | 周一~四+周日 20:00 | aut_2411c147a001gH622C2KZSzZhv |
| 补偿任务 | 按 automation 配置 | aut_23f2aacee0015CxuAE6Yk63Skw |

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
