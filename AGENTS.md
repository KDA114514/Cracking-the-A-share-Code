# AGENTS.md · 玩转A股

给在本仓工作的 agent 的硬规矩。改动前先读这里。

## 版本号

**patch 位固定两位。** 不是语义化版本的三位，是四位写法：

```
1.3.6  →  1.3.61  →  1.3.62  →  ……  →  1.3.99  →  1.4.0
```

- 1.3.6 之后是 `1.3.61`，**不是** `1.3.7`
- 1.3.99 之后进位到 `1.4.0`
- 目的：放慢版本号增长，不为小改动频繁跳号

### 三处必须一致

| 位置 | 文件 |
|---|---|
| `APP_VERSION` | `个股推荐诊断/core/config.py` |
| git tag | `v1.3.61` |
| 运行中的 `/health` | 由 `APP_VERSION` 输出 |

**改版本号和发 tag 必须同一批做完。** 分两次做必然差一位：上一次先改了 `APP_VERSION=1.3.5` 再发 `v1.3.6`，`/health` 就永远报落后一版，看着像在跑旧代码。

发版后实测确认，不靠推断：

```bash
curl -s http://127.0.0.1:8765/health   # version 应等于最新 tag
grep APP_VERSION 个股推荐诊断/core/config.py
gh release list --limit 1
```

## 分支

开分支一律基于 `origin/main`：

```bash
git fetch origin main && git checkout -b <name> origin/main
```

不要基于本地合并产物开分支 —— 本地 merge commit 的 tree 可能与远端相同但 SHA 不同，GitHub 会判成冲突。

合并时带 `--delete-branch`；用 `gh pr close` 关闭的 PR 要手动补删分支。

## 维护验收

- 报告 HTML 在隔离的 iframe 中运行。改动嵌入方式时，用真实报告操作图表、切换日期和主题。
- 日志轮转要看归档是否按留存数清理；看到启动与访问日志就只算验证了落盘。
- 行情合并后对照源响应核对日期和时间，包含盘后快照。设置自动保存要操作后刷新，并检查存储失败时的反馈。
