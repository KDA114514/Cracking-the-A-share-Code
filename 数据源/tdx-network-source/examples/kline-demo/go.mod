module kline-demo

go 1.27

require github.com/stock-analysis/tdxsource v0.0.0

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/dustin/go-humanize v1.0.1 // indirect
	github.com/fatih/color v1.18.0 // indirect
	github.com/glebarez/go-sqlite v1.23.0 // indirect
	github.com/go-sql-driver/mysql v1.10.1 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/injoyai/base v1.2.23 // indirect
	github.com/injoyai/conv v1.2.8 // indirect
	github.com/injoyai/ios v1.2.6 // indirect
	github.com/injoyai/logs v1.0.12 // indirect
	github.com/json-iterator/go v1.1.12 // indirect
	github.com/mattn/go-colorable v0.1.16 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd // indirect
	github.com/modern-go/reflect2 v1.0.2 // indirect
	github.com/ncruces/go-strftime v1.0.0 // indirect
	github.com/pelletier/go-toml/v2 v2.1.1 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/robfig/cron/v3 v3.0.1 // indirect
	github.com/stock-analysis/tdxlib v0.0.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.43.0 // indirect
	gopkg.in/ini.v1 v1.67.3 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
	modernc.org/libc v1.74.4 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.11.0 // indirect
	modernc.org/sqlite v1.57.0 // indirect
)

// 被引用的模块都是本地目录（未发布到 proxy），使用方必须自己补这几条 replace。
// 路径相对本文件所在目录：examples/kline-demo -> 包根。
replace (
	github.com/injoyai/base => ../../injoyai-base
	github.com/stock-analysis/tdxlib => ../../tdxlib
	github.com/stock-analysis/tdxsource => ../../go-tdx
)
