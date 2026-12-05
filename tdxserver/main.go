package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	tdxlib "github.com/stock-analysis/tdxlib"
	tdx "github.com/stock-analysis/tdxsource"
)

func writeData(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "data": data})
}

func writeErr(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{"ok": false, "msg": err.Error()})
}

func exchangeOf(code string) uint8 {
	if len(code) == 0 {
		return 0
	}
	switch code[0] {
	case '6':
		return 1
	case '4', '8', '9':
		return 2
	default:
		return 0
	}
}

func marketOf(code string) string {
	switch exchangeOf(code) {
	case 1:
		return "sh"
	case 2:
		return "bj"
	default:
		return "sz"
	}
}

var nameCache map[string]string

func loadNames() {
	if nameCache != nil {
		return
	}
	nameCache = map[string]string{}
	items, err := tdx.GetAllCodes()
	if err != nil {
		return
	}
	for _, it := range items {
		nameCache[it.Code] = it.Name
	}
}

func nameOf(code string) string {
	loadNames()
	return nameCache[code]
}

func barStamp(items []tdx.KlineItem) (string, string) {
	if len(items) == 0 {
		return "", ""
	}
	t, err := time.Parse(time.RFC3339, items[len(items)-1].Time)
	if err != nil {
		return "", ""
	}
	return t.Format("2006-01-02"), t.Format("15:04:05")
}

func stockStamp(code string) (string, string) {
	items, err := tdx.GetKline(code, tdx.KlineMinute, 0, 1)
	if err != nil {
		return "", ""
	}
	return barStamp(items)
}

func indexStamp(code string) (string, string) {
	items, err := tdx.GetIndexKline(code, tdx.KlineMinute, 0, 1)
	if err != nil {
		return "", ""
	}
	return barStamp(items)
}

var indexNames = map[string]string{
	"000001": "上证指数", "399001": "深证成指", "399006": "创业板指",
	"000905": "中证500", "000852": "中证1000", "000300": "沪深300",
	"999999": "上证指数",
}

func indexPrefix(code string) string {
	c := strings.TrimSpace(code)
	if len(c) == 8 {
		return c
	}
	if len(c) != 6 {
		return c
	}
	if strings.HasPrefix(c, "399") {
		return "sz" + c
	}
	return "sh" + c
}

func indexName(code string) string {
	c := strings.TrimSpace(code)
	if len(c) == 8 {
		c = c[2:]
	}
	if n, ok := indexNames[c]; ok {
		return n
	}
	return nameOf(c)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeData(w, map[string]any{"service": "tdxserver"})
}

func handleQuote(w http.ResponseWriter, r *http.Request) {
	raw := r.URL.Query().Get("codes")
	if raw == "" {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("codes required"))
		return
	}
	items, err := tdx.GetQuote(strings.Split(raw, ",")...)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	writeData(w, items)
}

func handleStock(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("code required"))
		return
	}
	quotes, err := tdx.GetQuote(code)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	if len(quotes) == 0 {
		writeErr(w, http.StatusNotFound, fmt.Errorf("no quote for %s", code))
		return
	}
	q := quotes[0]
	price := q.Close
	prev := q.LastClose
	chg := price - prev
	chgPct := 0.0
	if prev > 0 {
		chgPct = chg / prev * 100
	}
	qDate, qTime := stockStamp(code)
	out := map[string]any{
		"name": nameOf(code), "code": code, "market": marketOf(code),
		"price": price, "prev_close": prev, "open": q.Open,
		"high": q.High, "low": q.Low, "volume": q.Volume, "amount": q.Amount,
		"chg": chg, "chg_pct": chgPct, "date": qDate, "time": qTime,
		"buy_price": q.BuyPrice, "buy_vol": q.BuyVol,
		"sell_price": q.SellPrice, "sell_vol": q.SellVol,
	}
	if fin, err := tdx.GetFinance(code); err == nil && fin != nil {
		total := fin.ZongGuBen
		float := fin.LiuTongGuBen
		if price > 0 && total > 0 {
			out["total_mv"] = total * price
		}
		if price > 0 && float > 0 {
			out["float_mv"] = float * price
			out["turnover"] = q.Amount / (float * price) * 100
		}
		out["total_shares"] = total
		out["float_shares"] = float
	}
	if ind := tdxIndustry(code); ind != "" {
		out["industry"] = ind
		parts := strings.Split(ind, "-")
		out["industry_short"] = strings.TrimSpace(parts[len(parts)-1])
	}
	writeData(w, out)
}

func tdxIndustry(code string) string {
	cats, err := tdx.GetCompanyCategories(code, exchangeOf(code))
	if err != nil || len(cats) == 0 {
		return ""
	}
	for _, c := range cats {
		if c.Name == "公司概况" {
			text, err := tdx.GetCompanyContent(code, exchangeOf(code), c.Filename, c.Start, c.Length)
			if err != nil {
				return ""
			}
			for _, line := range strings.Split(text, "\n") {
				if strings.Contains(line, "通达信研究行业") {
					segs := strings.Split(line, "│")
					if len(segs) >= 3 {
						return strings.TrimSpace(segs[2])
					}
				}
			}
			return ""
		}
	}
	return ""
}

func handleIndexQuote(w http.ResponseWriter, r *http.Request) {
	raw := r.URL.Query().Get("codes")
	if raw == "" {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("codes required"))
		return
	}
	codes := strings.Split(raw, ",")
	for i, c := range codes {
		codes[i] = indexPrefix(c)
	}
	items, err := tdx.GetQuote(codes...)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, q := range items {
		price := q.Close
		prev := q.LastClose
		chg := price - prev
		chgPct := 0.0
		if prev > 0 {
			chgPct = chg / prev * 100
		}
		qDate, qTime := indexStamp(q.Code)
		out = append(out, map[string]any{
			"code": q.Code, "name": indexName(q.Code), "market": q.Exchange,
			"price": price, "prev_close": prev, "chg": chg, "chg_pct": chgPct,
			"amount": q.Amount, "open": q.Open, "high": q.High, "low": q.Low,
			"volume": q.Volume, "date": qDate, "time": qTime,
		})
	}
	writeData(w, out)
}

func handleKline(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("code required"))
		return
	}
	period := r.URL.Query().Get("period")
	if period == "" {
		period = "day"
	}
	count := 60
	if v := r.URL.Query().Get("count"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			count = n
		}
	}
	start := 0
	if v := r.URL.Query().Get("start"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			start = n
		}
	}
	var kt tdx.KlineType
	switch period {
	case "minute":
		kt = tdx.KlineMinute
	case "5m":
		kt = tdx.Kline5Minute
	case "15m":
		kt = tdx.Kline15Minute
	case "30m":
		kt = tdx.Kline30Minute
	case "60m":
		kt = tdx.Kline60Minute
	case "week":
		kt = tdx.KlineWeek
	case "month":
		kt = tdx.KlineMonth
	case "quarter":
		kt = tdx.KlineQuarter
	case "year":
		kt = tdx.KlineYear
	default:
		kt = tdx.KlineDay
	}
	isIndex := r.URL.Query().Get("index") == "1"
	var (
		items []tdx.KlineItem
		err   error
	)
	if isIndex {
		items, err = tdx.GetIndexKline(code, kt, uint16(start), uint16(count))
	} else {
		items, err = tdx.GetKline(code, kt, uint16(start), uint16(count))
	}
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	writeData(w, items)
}

func handleFinance(w http.ResponseWriter, r *http.Request) {
	raw := r.URL.Query().Get("codes")
	if raw == "" {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("codes required"))
		return
	}
	codes := strings.Split(raw, ",")
	out := make([]any, 0, len(codes))
	for _, c := range codes {
		item, err := tdx.GetFinance(c)
		if err != nil || item == nil {
			continue
		}
		out = append(out, item)
	}
	writeData(w, out)
}

func handleSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("q required"))
		return
	}
	limit := 10
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	all, err := tdx.GetAllCodes()
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	upper := strings.ToUpper(q)
	out := make([]map[string]any, 0, limit)
	for _, c := range all {
		codeMatch := c.Code == upper
		nameMatch := strings.Contains(c.Name, q)
		if !codeMatch && !nameMatch {
			continue
		}
		out = append(out, map[string]any{
			"name": c.Name, "code": c.Code, "market": marketOf(c.Code),
			"exact": codeMatch || c.Name == q,
		})
		if len(out) >= limit {
			break
		}
	}
	writeData(w, out)
}

func handleIndustry(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("code required"))
		return
	}
	ind := tdxIndustry(code)
	if ind == "" {
		writeErr(w, http.StatusNotFound, fmt.Errorf("industry not found for %s", code))
		return
	}
	parts := strings.Split(ind, "-")
	writeData(w, map[string]any{
		"industry3": ind,
		"industry_short": strings.TrimSpace(parts[len(parts)-1]),
	})
}

func handleF10(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("code required"))
		return
	}
	ex := exchangeOf(code)
	cats, err := tdx.GetCompanyCategories(code, ex)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	name := r.URL.Query().Get("name")
	if name == "" {
		writeData(w, cats)
		return
	}
	for _, c := range cats {
		if c.Name == name || c.Filename == name {
			text, err := tdx.GetCompanyContent(code, ex, c.Filename, c.Start, c.Length)
			if err != nil {
				writeErr(w, http.StatusBadGateway, err)
				return
			}
			writeData(w, map[string]any{"name": c.Name, "content": text})
			return
		}
	}
	writeErr(w, http.StatusNotFound, fmt.Errorf("category not found: %s", name))
}

func handleSector(w http.ResponseWriter, r *http.Request) {
	kind := r.URL.Query().Get("type")
	if kind == "" {
		kind = "industry"
	}
	var (
		items any
		err   error
	)
	switch kind {
	case "concept":
		items, err = tdx.GetConceptBlocks()
	case "style":
		items, err = tdx.GetStyleBlocks()
	case "region":
		items, err = tdx.GetRegionBlocks()
	default:
		items, err = tdx.GetIndustryBlocks()
	}
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	writeData(w, items)
}

func handleCodes(w http.ResponseWriter, r *http.Request) {
	items, err := tdx.GetAllCodes()
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	writeData(w, items)
}

func initCodes() {
	codes, err := tdxlib.NewCodes()
	if err != nil {
		log.Printf("codes init failed: %v", err)
		return
	}
	tdxlib.DefaultCodes = codes
	loadNames()
	log.Printf("codes initialized, %d names", len(nameCache))
}

func main() {
	initCodes()

	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/stock", handleStock)
	mux.HandleFunc("/quote", handleQuote)
	mux.HandleFunc("/index/quote", handleIndexQuote)
	mux.HandleFunc("/kline", handleKline)
	mux.HandleFunc("/finance", handleFinance)
	mux.HandleFunc("/search", handleSearch)
	mux.HandleFunc("/industry", handleIndustry)
	mux.HandleFunc("/f10", handleF10)
	mux.HandleFunc("/sector", handleSector)
	mux.HandleFunc("/codes", handleCodes)

	addr := os.Getenv("TDX_SERVER_ADDR")
	if addr == "" {
		addr = "127.0.0.1:9010"
	}
	log.Printf("tdxserver listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("listen failed: %v", err)
	}
}
