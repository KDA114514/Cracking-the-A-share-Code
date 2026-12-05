package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	tdx "github.com/stock-analysis/tdxsource"
	tdxlib "github.com/stock-analysis/tdxlib"
)

func writeJSON(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(payload)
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

func marketPrefix(code string) string {
	switch exchangeOf(code) {
	case 1:
		return "sh"
	case 2:
		return "bj"
	default:
		return "sz"
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"ok": true, "service": "tdxserver"})
}

func handleQuote(w http.ResponseWriter, r *http.Request) {
	raw := r.URL.Query().Get("codes")
	if raw == "" {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("codes required"))
		return
	}
	codes := strings.Split(raw, ",")
	items, err := tdx.GetQuote(codes...)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "data": items})
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	raw := r.URL.Query().Get("codes")
	if raw == "" {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("codes required"))
		return
	}
	codes := strings.Split(raw, ",")
	items, err := tdx.GetQuote(codes...)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "data": items})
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
	count := 100
	if v := r.URL.Query().Get("count"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			count = n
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
	items, err := tdx.GetKline(code, kt, 0, uint16(count))
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "data": items})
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
		writeJSON(w, map[string]any{"ok": true, "categories": cats})
		return
	}
	for _, c := range cats {
		if c.Name == name || c.Filename == name {
			text, err := tdx.GetCompanyContent(code, ex, c.Filename, c.Start, c.Length)
			if err != nil {
				writeErr(w, http.StatusBadGateway, err)
				return
			}
			writeJSON(w, map[string]any{"ok": true, "name": c.Name, "content": text})
			return
		}
	}
	writeErr(w, http.StatusNotFound, fmt.Errorf("category not found: %s", name))
}

func handleSuggest(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("q required"))
		return
	}
	all, err := tdx.GetAllCodes()
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	upper := strings.ToUpper(q)
	type item struct {
		Name   string `json:"name"`
		Code   string `json:"code"`
		Market string `json:"market"`
		Exact  bool   `json:"exact"`
	}
	var out []item
	for _, c := range all {
		codeMatch := c.Code == upper
		nameMatch := strings.Contains(c.Name, q)
		if !codeMatch && !nameMatch {
			continue
		}
		out = append(out, item{
			Name:   c.Name,
			Code:   c.Code,
			Market: marketPrefix(c.Code),
			Exact:  codeMatch || c.Name == q,
		})
		if len(out) >= 20 {
			break
		}
	}
	writeJSON(w, map[string]any{"ok": true, "candidates": out})
}

func handleFinance(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("code required"))
		return
	}
	item, err := tdx.GetFinance(code)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "data": item})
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
	writeJSON(w, map[string]any{"ok": true, "data": items})
}

func handleCodes(w http.ResponseWriter, r *http.Request) {
	items, err := tdx.GetAllCodes()
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, map[string]any{"ok": true, "data": items})
}

func initCodes() {
	codes, err := tdxlib.NewCodes()
	if err != nil {
		log.Printf("codes init failed: %v", err)
		return
	}
	tdxlib.DefaultCodes = codes
	log.Printf("codes initialized")
}

func main() {
	initCodes()
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/quote", handleQuote)
	mux.HandleFunc("/index", handleIndex)
	mux.HandleFunc("/kline", handleKline)
	mux.HandleFunc("/f10", handleF10)
	mux.HandleFunc("/suggest", handleSuggest)
	mux.HandleFunc("/finance", handleFinance)
	mux.HandleFunc("/sector", handleSector)
	mux.HandleFunc("/codes", handleCodes)

	addr := "127.0.0.1:8770"
	log.Printf("tdxserver listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("listen failed: %v", err)
	}
}
