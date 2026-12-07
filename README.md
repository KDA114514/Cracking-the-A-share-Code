# 玩转A股 · 项目目录说明

> 本文件只做「地图」，不写业务规则。**唯一规范入口**：`A股收盘报告-完整提示词.md`。
> **长期记忆 / 数据源与踩坑**：`.workbuddy/memory/MEMORY.md`（定时任务读的就是这个路径，别改）。

## 一、一眼看懂的目录

```
AA_Daily_A_Shares/
├── 玩转A股.apk                          ← 安卓安装包（最新）
├── 玩转A股-电脑端-程序本体.zip            ← 给朋友的电脑端包（最新）
├── README.md                            ← 本文件
│
├── A股收盘报告-完整提示词.md              ★ 唯一规范入口（定时任务硬编码，勿改名）
├── push_cloud.py                        ★ 上传三份报告到腾讯云 COS（定时任务硬编码）
├── cloud_config.json                    ★ COS 密钥（勿外传、勿打包）
│
├── 收盘报告/              ★ 收盘简报-YYYYMMDD.html（定时任务输出目录，勿改名）
├── 政策舆情报告/           ★ 政策舆情雷达-YYYYMMDD.html（同上）
├── 个股推荐/              ★ 推荐池-YYYYMMDD.html（同上）
├── 个股推荐诊断/           ★ app.py（本地 8765）+ 推荐池.json（同上）
├── stock_diagnose/        ★ Flutter 安卓工程（app.py 靠「上级目录」找它，勿挪走）
├── .workbuddy/            ★ agent 记忆与 automation 执行记录（勿动）
│
├── 数据源/
│   ├── tdx-bridge/                    通达信数据桥（Go，编译产物 tdx-bridge.exe）
│   │   ├── 启动数据桥.bat              双击即开，监听 0.0.0.0:9010
│   │   ├── main.go handlers.go hk.go cache.go
│   │   └── data/                      磁盘缓存（代码表/统计/板块，可删，会自动重建）
│   ├── tdx-network-source/            用户提供的通达信 Go 库（go-tdx + tdxlib + injoyai-base）
│   └── tdx-network-source-lite-2026-12-04.zip   原始压缩包（留档）
│
├── 发布/
│   ├── pack_desktop.py                 打包「电脑端程序本体.zip」用
│   └── 电脑端发布/                      sync_reports.py + 更新报告.bat（打进 zip 的源）
│
├── 文档/
│   └── opencode工作交接提示词.md
│
├── _segments/              ← 用户自行整理，勿动
├── 腾讯云OSS-API/           ← 用户自行整理（含密钥），勿动
└── 99_归档/                 ← 旧副本 / 旧打包 / 已停用脚本，可整包删
    ├── 旧副本/              根目录搬到这里的 MEMORY / 规范 / 过时记忆
    ├── 旧打包/              AA 每日A股.zip 等历史快照
    ├── 个股推荐诊断（电脑端）/  旧版电脑端程序（已被 个股推荐诊断/ 取代）
    └── archive_daily.py      已停用的 21:00 打包脚本
```

## 二、常用操作

| 想做什么 | 怎么做 |
|---|---|
| 开诊断网页 | 双击 `个股推荐诊断/启动.bat` → http://127.0.0.1:8765 |
| 数据桥（让行情走通达信） | 双击 `数据源/tdx-bridge/启动数据桥.bat`，窗口别关 |
| 打安卓包 | `stock_diagnose/一键编译apk.bat`（产物在 `build/app/outputs/flutter-apk/`，记得拷成根目录的 `玩转A股.apk`） |
| 打电脑端包 | `python 发布/pack_desktop.py` |
| 上传最新报告 | `python push_cloud.py` |
| 朋友端更新报告 | 双击电脑端包里的 `更新报告.bat` |

## 三、为什么有些目录「看着乱」却不能改名

四个定时任务（收盘 19:00 / 政策 19:30 / 推荐 20:00 / 补偿）的提示词里把下面这些路径**写死了**，
而这些 automation 只支持「删除后重建」（会丢运行记录），因此不动：

- `A股收盘报告-完整提示词.md`
- `.workbuddy/memory/MEMORY.md`
- `收盘报告/`、`政策舆情报告/`、`个股推荐/`
- `个股推荐诊断/推荐池.json`
- `push_cloud.py`

另外 `个股推荐诊断/app.py` 用 `os.path.dirname(BASE)` 找 `stock_diagnose/` 和各报告目录，
所以 `个股推荐诊断/` 与 `stock_diagnose/` 必须是同级目录。

## 四、数据桥要点（详见 MEMORY.md 第九节）

- A股/北交所：TCP 7709。
- 桥没开 / 不在同一局域网 → `app.py` 与安卓端**自动回退**新浪/东财/腾讯，不报错、不白屏。
- **港股已于 2026-12-05 整体下线**（用户确认港股资料抓不全）：诊股只做全 A 股个股，`/hk/*` 接口已从桥上移除，港股代码（`00700`）与港股名称（「腾讯控股」）一律返回「未能识别」。
