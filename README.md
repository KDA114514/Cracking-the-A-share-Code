# Cracking the A-share Code

An open-source research assistant for the A-share (China stock) market: daily closing reports, policy and sentiment radar, stock picks and single-stock diagnostics. On Windows, a local Python service serves a browser interface; the Android report viewer uses the same reports.

[中文说明](README.zh-CN.md)

## Features

- **Closing report** — what moved the market today, with sources for every data point.
- **Policy & sentiment radar** — regulatory and news-driven themes.
- **Stock picks** — four buckets (oversold, expectation-driven, right-side momentum, short-term), each with rationale, catalysts, risks and source.
- **Weekly strategy** — generated every Sunday 19:45 CST: next-week scenario map, the two highest-probability entry days and a ranked shortlist.
- **Report history** — page back through the closing reports of the current week (plus last Friday) and the last five radar issues.
- **Stock diagnostics** — enter a name, a 6-digit A-share code (including STAR Market, ChiNext and BSE), or a 5-digit Hong Kong stock code. The app shows live quotes and a three-part diagnosis. A-share quotes prefer the local TDX (TongDaXin) service when available and fall back to public data sources.

## Quick start

For the local browser app: Windows and Python 3.8+ (check *Add Python to PATH* during install). No third-party Python packages are required.

1. Open `个股推荐诊断/` and double-click `启动.bat`.
2. Your browser opens <http://127.0.0.1:8765>.

The bundled reports are snapshots. Double-click `更新报告.bat` in the repository root to run `sync_reports.py`, which downloads the latest four reports and stock-pick data from Tencent Cloud COS, plus the dated history listed in the cloud index. Refresh the page after syncing.

Report pages:

| URL | Content |
|---|---|
| <http://127.0.0.1:8765/report/close> | Closing report |
| <http://127.0.0.1:8765/report/policy> | Policy & sentiment radar |
| <http://127.0.0.1:8765/report/recommend> | Stock picks |
| <http://127.0.0.1:8765/report/weekly> | Weekly strategy |

Add `?date=YYYYMMDD` to `/report/close` or `/report/policy` to open an earlier issue; `/api/report_list` returns the available dates.

Service health: <http://127.0.0.1:8765/health> (version, uptime, report counts, TDX bridge status).

The Android report viewer uses these same report pages via the local network or Tencent Cloud COS. [GitHub Releases](../../releases) also offers Windows and Android packages for the React/Tauri stock picks and diagnostics interface.

## Repository layout

```
├── 个股推荐诊断/        Python service, browser UI, TDX client and stock-pick data
├── tdxserver/           optional Go service for TongDaXin market data
├── web/                 React/Vite frontend and Tauri app shell
├── 收盘报告/            closing report snapshots
├── 政策舆情报告/        policy & sentiment radar snapshots
├── 个股推荐/            stock picks snapshots
├── 周度策略/            weekly strategy snapshots
├── sync_reports.py      downloads reports and stock-pick data from Tencent Cloud COS
├── 更新报告.bat         pull the latest reports
└── docs/                prompts, project notes and handoff docs
```

## Docs

- [Usage guide](docs/使用说明.txt)
- [Report specification (prompts)](docs/A股收盘报告-完整提示词.md)
- [Project memory](docs/MEMORY.md)
- [Changelog](更新日志.md)
- [API reference](docs/API.md)
- [v0.1.2 review notes](docs/改版评估-20261206.md)
- [Project overview](docs/REAL%20WORK%20SITUATION%20MEMORY.md)
- [Handoff notes](docs/opencode工作交接提示词.md)
- [Example: policy & sentiment radar](docs/examples/政策舆情雷达-20261204.html)

## Contributing

Issues and pull requests are welcome. If you redistribute a modified version, please credit the original author and link back to this repository.

## Disclaimer

This tool is for information only and is not investment advice. Markets carry risk; invest prudently.
