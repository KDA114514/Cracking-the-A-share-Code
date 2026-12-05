package tdxsource

import "strings"

func CleanCode(code string) string {
	c := strings.ToUpper(strings.TrimSpace(code))
	if len(c) <= 6 {
		return c
	}
	for _, m := range []string{"SH", "SZ", "BJ"} {
		if strings.HasPrefix(c, m) {
			return c[len(m):]
		}
		if strings.HasSuffix(c, "."+m) {
			return c[:len(c)-len(m)-1]
		}
	}
	return c
}

func MarketOf(code string) string {
	if len(code) != 6 {
		return ""
	}
	switch code[:3] {
	case "900", "110", "113", "132", "204", "999":
		return "SH"
	case "920":
		return "BJ"
	case "400", "420":
		return "SZ"
	}
	switch code[0] {
	case '6', '5', '9':
		return "SH"
	case '0', '1', '2', '3':
		return "SZ"
	case '4', '8':
		return "BJ"
	}
	return ""
}

func IndexMarketOf(code string) string {
	if len(code) != 6 {
		return ""
	}
	switch {
	case strings.HasPrefix(code, "000"):
		return "SH"
	case strings.HasPrefix(code, "399"):
		return "SZ"
	case strings.HasPrefix(code, "899"):
		return "BJ"
	}
	return ""
}

func IsETFCode(code string) bool {
	if len(code) != 6 {
		return false
	}
	switch code[:2] {
	case "51", "56", "58", "15", "16":
		return true
	}
	return false
}
