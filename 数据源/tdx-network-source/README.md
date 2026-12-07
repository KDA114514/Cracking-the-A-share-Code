# 通达信（TDX）网络行情数据源 · Go 版

纯 Go 实现的通达信数据源：TCP 直连行情服务器（7709），不装通达信客户端、不依赖任何行情软件。

## 能力

| 类别 | 说明 |
| --- | --- |
| K 线 | 日 / 周 / 月 / 季 / 年 / 1、5、15、30、60 分钟；单页 + 自动翻页全量 |
| 复权 | 前复权 / 后复权（基于除权除息因子） |
| 分时 / 逐笔 | 当日分时、当日与历史逐笔（含买卖方向） |
| 盘口 | 实时五档报价（支持批量） |
| 财务 | 股本、财务快照 |
| F10 | 公司资料 16 个分类（公司概况、财务分析、股东研究、经营分析、研报评级…），正文为文本 |
| 代码表 / 板块 | 全市场代码、行业 / 概念 / 风格 / 地域板块 |
| 扩展行情 | 期货 / 期权等 ExHq 通道 |

## 目录

```
tdx-network-source/
├─ tdxlib/          协议层：连接、连接池、测速、协议编解码
├─ go-tdx/          数据源层：统一 API（K线 / 报价 / 财务 / F10 ...）
│  └─ local/        附带：本地通达信数据目录解析（独立兜底，网络链路不依赖）
├─ injoyai-base/    本地化补丁的第三方基础库 fork（tdxlib 依赖）
└─ examples/
   ├─ kline-demo/   日线 + 盘口示例
   └─ f10-demo/     F10 分类与正文示例
```

## 环境

- **Go 1.27+**
- 能出网访问 TCP 7709
- 国内建议 `set GOPROXY=https://goproxy.cn,direct`

## 快速开始

```bat
cd examples/kline-demo && go run .
cd examples/f10-demo   && go run .
```

会先测速选服务器，然后输出行情 / F10 正文。

## 在自己项目里使用

模块未发布，用本地 `replace` 引用；`replace` 不跨模块传递，**引用方要自己写全**：

```go
require github.com/stock-analysis/tdxsource v0.0.0

replace (
	github.com/stock-analysis/tdxsource => /path/to/tdx-network-source/go-tdx
	github.com/stock-analysis/tdxlib    => /path/to/tdx-network-source/tdxlib
	github.com/injoyai/base             => /path/to/tdx-network-source/injoyai-base
)
```

```go
import tdx "github.com/stock-analysis/tdxsource"

kl, _ := tdx.GetKline("600000", tdx.KlineDay, 0, 30)   // 最新 30 根日线
q, _ := tdx.GetQuote("600000", "000001")               // 盘口
cats, _ := tdx.GetCompanyCategories("600000", 1)       // F10 分类（1=沪）
```

## 常用 API

| 函数 | 用途 |
| --- | --- |
| `GetKline / GetKlineAll` | K 线单页 / 全量（升序） |
| `GetIndexKline / GetIndexKlineAll` | 指数 K 线（指数必须用这组） |
| `GetQFQKlineDay / GetHFQKlineDay` | 前 / 后复权日线 |
| `GetMinute(code, date)` | 分时 |
| `GetMinuteTradeAll / GetHistoryMinuteTradeDay` | 当日 / 历史逐笔 |
| `GetQuote / BatchGetQuote` | 盘口五档 |
| `GetFinance / BatchGetFinance` | 财务快照 |
| `GetCompanyCategories / GetCompanyContent` | F10 分类 / 正文 |
| `GetAllCodes / GetCodes` | 代码表 |
| `GetIndustryBlocks / GetConceptBlocks / GetStyleBlocks / GetRegionBlocks` | 板块成分 |
| `GetExQuote / GetExBars / GetExMinute / GetExTrade` | 扩展行情（期货/期权） |
| `SpeedTest / ExSpeedTest` | 服务器测速 |

## 数据口径

- **时间**：K 线为 RFC3339（+08:00），日线固定 15:00。
- **价格**：元，`GetKline` 为不复权价。
- **成交量**：K 线 / 盘口 / 逐笔的 `Volume` 单位是**手**（1 手 = 100 股）。
- **成交额**：元；**财务**股本为股、金额为元。
- **逐笔方向**：`Status` 0=买、1=卖、2=中性。
- **空结果**：逐笔无数据返回 `nil`（JSON null），不是空数组。

## 说明

1. 协议非官方公开，服务器与字段可能随通达信升级变化；请控制频率，别高频轰炸。
2. `go mod tidy` 在 Go 1.27 下可能报 `golang.org/x/net/http3`（std 测试依赖的噪音），用 `go mod tidy -e` 或直接 `go run`。
3. `go-tdx/local` 是本地 vipdoc 解析，网络链路不需要它。
4. 第三方依赖 `injoyai/*` 版权归原作者，`injoyai-base` 是打了并发补丁的本地 fork，遵循上游许可。

## 来源

从个人股票分析系统抽取，保留原始包结构与必要注释。打包日期 2026-12-04。
