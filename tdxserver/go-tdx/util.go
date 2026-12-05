package tdxsource

import (
	"strings"
)

func ensureMarketPrefix(code string) string {
	code = strings.ToUpper(strings.TrimSpace(code))
	if strings.HasPrefix(code, "SH") || strings.HasPrefix(code, "SZ") ||
		strings.HasPrefix(code, "BJ") {
		return code
	}
	clean := CleanCode(code)
	market := MarketOf(clean)
	if market == "" {
		market = "SZ"
	}
	return market + clean
}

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
	return ensureMarketPrefix(clean)
}
