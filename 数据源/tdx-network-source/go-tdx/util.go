// 通达信工具函数（编解码、协议解析等）
package tdxsource

import (
	"strings"
)

// ensureMarketPrefix 补全证券代码的交易所前缀（SH/SZ/BJ）。
func ensureMarketPrefix(code string) string {
	code = strings.ToUpper(strings.TrimSpace(code))
	if strings.HasPrefix(code, "SH") || strings.HasPrefix(code, "SZ") ||
		strings.HasPrefix(code, "BJ") {
		return code
	}
	clean := CleanCode(code)
	market := MarketOf(clean)
	if market == "" {
		// 段位表不认识的前缀（退市整理/特殊品种）按深市兜底：通达信 vipdoc 默认布局是 sz。
		// 注意这是「目录布局兜底」不是「交易所判定兜底」——文件不存在时 ReadDayFile 显式报错。
		market = "SZ"
	}
	return market + clean
}

// ensureIndexMarketPrefix 指数代码前缀补全。指数与证券分开判（000001 两种含义）。
func ensureIndexMarketPrefix(code string) string {
	code = strings.ToUpper(strings.TrimSpace(code))
	if strings.HasPrefix(code, "SH") || strings.HasPrefix(code, "SZ") ||
		strings.HasPrefix(code, "BJ") {
		return code
	}
	clean := CleanCode(code)
	if market := IndexMarketOf(clean); market != "" {
		return market + clean
	}
	// 未收录的指数段（如 932000 中证A500）兜底用证券规则
	return ensureMarketPrefix(clean)
}
