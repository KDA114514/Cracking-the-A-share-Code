# Cracking the A-share Code

An open-source research assistant for the A-share (China stock) market: daily closing reports, pre-market outlook, policy and sentiment radar, stock picks and single-stock diagnostics. The desktop edition runs as a small local web app; an Android app shares the same reports.

[中文说明](README.zh-CN.md)

## Features

- **Closing report** — what moved the market today, with sources for every data point.
- **Policy & sentiment radar** — regulatory and news-driven themes.
- **Stock picks** — four buckets (oversold, expectation-driven, right-side momentum, short-term), each with rationale, catalysts, risks and source.
- **Stock diagnostics** — enter a name or 6-digit code (all A-share: SSE/SZSE main boards, STAR Market, ChiNext, BSE) and get live quotes plus a three-part diagnosis.

## Quick start

Requirements: Windows, Python 3.8+ (check *Add Python to PATH* during install). No third-party packages.

1. Open `个股推荐诊断/` and double-click `启动.bat`.
2. Your browser opens <http://127.0.0.1:8765>.

Reports included in the repository are a snapshot taken when the program was packaged. To pull the latest ones, double-click `更新报告.bat` in the repository root, then refresh the page.

Report pages:

| URL | Content |
|---|---|
| <http://127.0.0.1:8765/report/close> | Closing report |
| <http://127.0.0.1:8765/report/policy> | Policy & sentiment radar |
| <http://127.0.0.1:8765/report/recommend> | Stock picks |

## Repository layout

```
├── 个股推荐诊断/        local web app (server, diagnostics, static UI)
├── 收盘报告/            closing report snapshots
├── 政策舆情报告/        policy & sentiment radar snapshots
├── 个股推荐/            stock picks snapshots
├── sync_reports.py      sync script used by 更新报告.bat
├── 更新报告.bat         pull the latest reports
└── docs/                prompts, project notes and handoff docs
```

## Docs

- [Usage guide](docs/使用说明.txt)
- [Report specification (prompts)](docs/A股收盘报告-完整提示词.md)
- [Project memory](docs/MEMORY.md)
- [Project overview](docs/REAL%20WORK%20SITUATION%20MEMORY.md)
- [Handoff notes](docs/opencode工作交接提示词.md)
- [Example: policy & sentiment radar](docs/examples/政策舆情雷达-20261204.html)

## Contributing

Issues and pull requests are welcome. If you redistribute a modified version, please credit the original author and link back to this repository.

## Disclaimer

This tool is for information only and is not investment advice. Markets carry risk; invest prudently.
