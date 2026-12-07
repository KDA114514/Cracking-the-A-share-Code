# Cracking the A-share Code

An open-source A-share research assistant: daily closing reports, a policy &
sentiment radar, stock picks, and per-stock diagnosis. The desktop side runs a
local Python service you open in a browser; the Android app reads the same
report set.

[中文](README.zh-CN.md)

## Features

- **Closing report** — what drove the day's tape, with every figure traceable.
- **Policy & sentiment radar** — themes driven by policy and news.
- **Stock picks** — four buckets (oversold, expectation, right-side, short-term),
  each with reasoning, catalysts, risks and sources.
- **Weekly strategy** — generated Sunday 19:45: next week's scenarios, the two
  highest-probability entry days, and a cost-ranked build-up list.
- **Report history** — closing reports for every trading day this week
  (including last Friday); the radar keeps the last 5 issues.
- **Stock diagnosis** — enter a name, a 6-digit A-share code (main board, STAR,
  ChiNext, BSE) or a 5-digit Hong Kong code to see live quotes plus a
  three-part diagnosis. A-shares quote from the local Tongdaxin service first
  and fall back to public sources when it is unavailable.

## Quick start

The local web version needs Windows and Python 3.8+ (check **Add Python to
PATH** during install). No third-party Python packages required.

1. Open the `个股推荐诊断/` folder and double-click `启动.bat`.
2. The browser opens <http://127.0.0.1:8765> automatically.

The service binds `0.0.0.0:8765` by default so the Android app can reach it over
the LAN. Override with the `HOST` and `PORT` environment variables.

The repository ships report snapshots. Double-click `更新报告.bat` in the repo
root to run `sync_reports.py`, which downloads the latest four reports and the
pick pool from Tencent Cloud COS and backfills browsable history from the cloud
index; refresh the page afterwards.

Report pages:

| URL | Content |
|---|---|
| <http://127.0.0.1:8765/report/close> | Closing report |
| <http://127.0.0.1:8765/report/policy> | Policy & sentiment radar |
| <http://127.0.0.1:8765/report/recommend> | Stock picks |
| <http://127.0.0.1:8765/report/weekly> | Weekly strategy |

Append `?date=YYYYMMDD` to `/report/close` or `/report/policy` to open an
earlier issue; `/api/report_list` returns the available dates.

Service status: <http://127.0.0.1:8765/health> — version, uptime, report counts,
and whether the data bridge is online.

## Market data

A-share quotes can come from a local Tongdaxin (通达信) service instead of public
APIs. Build and run it from `tdxserver/`; it listens on `127.0.0.1:9010` and the
Python service picks it up automatically. Set `TDX_BRIDGE_DISABLE=1` to skip it
entirely, or `TDX_BRIDGE_BASE` to point at a different host.

## Repository layout

```
├── 个股推荐诊断/         Python service: api/ routes, services/ logic,
│                        data/ sources, core/ config, static/ web UI
├── tdxserver/            Optional Go Tongdaxin quote service (:9010)
├── stock_diagnose/       Flutter app source (Android)
├── web/                  React/Vite front end and Tauri desktop shell
├── 数据源/                Go libraries behind the Tongdaxin bridge
├── 发布/                  Desktop packaging scripts
├── 收盘报告/              Closing report snapshots
├── 政策舆情报告/          Policy radar snapshots
├── 个股推荐/              Pick pool snapshots
├── 周度策略/              Weekly strategy snapshots
├── sync_reports.py       Pull reports and pick pool from Tencent Cloud COS
└── 更新报告.bat          Pull the latest reports
```

## Android

`stock_diagnose/` is a Flutter project that reimplements the quote and diagnosis
logic in Dart. It reads reports over the LAN or from Tencent Cloud COS.
Prebuilt Windows and Android installers for the React/Tauri pick-and-diagnosis
interface are on [GitHub Releases](../../releases).

## Contributing

Issues and pull requests are welcome. If you redistribute or fork this project,
please credit the original author and link back to the original repository.

## Disclaimer

This tool is for informational purposes only and is not investment advice.
Markets carry risk; invest with caution.
