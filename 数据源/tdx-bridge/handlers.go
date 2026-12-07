package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	tdx "github.com/stock-analysis/tdxsource"
	"github.com/stock-analysis/tdxlib/protocol"
)

var (
	cache = newTTL()
	group = newFlight()
	sem   = make(chan struct{}, 4) // 同时最多 4 个 TDX 调用，避免给行情服务器压力
)

// ---------- 通用 ----------

type apiResp struct {
	OK     bool   `json:"ok"`
	Data   any    `json:"data,omitempty"`
	Error  string `json:"error,omitempty"`
	Cached bool   `json:"cached,omitempty"`
	TS     int64  `json:"ts"`
	Ms     int64  `json:"ms"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func okData(w http.ResponseWriter, data any, cached bool, started time.Time) {
	writeJSON(w, 200, apiResp{OK: true, Data: data, Cached: cached,
		TS: time.Now().Unix(), Ms: time.Since(started).Milliseconds()})
}

func fail(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, apiResp{OK: false, Error: err.Error(), TS: time.Now().Unix()})
}

func withSem(fn func() (any, error)) (any, error) {
	sem <- struct{}{}
	defer func() { <-sem }()
	return fn()
}

func cachedFetch(key string, ttl time.Duration, fn func() (any, error)) (any, bool, error) {
	if v, ok := cache.get(key); ok {
		return v, true, nil
	}
	v, err := group.do(key, func() (any, error) {
		if v, ok := cache.get(key); ok {
			return v, nil
		}
		v, err := withSem(fn)
		if err == nil {
			cache.set(key, v, ttl)
		}
		return v, err
	})
	return v, false, err
}

func qs(r *http.Request, k, def string) string {
	v := strings.TrimSpace(r.URL.Query().Get(k))
	if v == "" {
		return def
	}
	return v
}

func csv(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.ToUpper(strings.TrimSpace(p))
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func atoi(s string, def int) int {
	if v, err := strconv.Atoi(s); err == nil {
		return v
	}
	return def
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, code: 200}
		next.ServeHTTP(sw, r)
		log.Printf("[bridge] %s %s -> %d (%dms)", r.Method, r.URL.RequestURI(), sw.code, time.Since(start).Milliseconds())
	})
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (s *statusWriter) WriteHeader(c int) {
	s.code = c
	s.ResponseWriter.WriteHeader(c)
}

// ---------- 路由 ----------

func routes(mux *http.ServeMux) {
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/quote", handleQuote)
	mux.HandleFunc("/index/quote", handleIndexQuote)
	mux.HandleFunc("/kline", handleKline)
	mux.HandleFunc("/minute", handleMinute)
	mux.HandleFunc("/trade", handleTrade)
	mux.HandleFunc("/finance", handleFinance)
	mux.HandleFunc("/stat", handleStat)
	mux.HandleFunc("/fundamental", handleFundamental)
	mux.HandleFunc("/stock", handleStock)
	mux.HandleFunc("/f10/cats", handleF10Cats)
	mux.HandleFunc("/f10/content", handleF10Content)
	mux.HandleFunc("/f10", handleF10)
	mux.HandleFunc("/codes", handleCodes)
	mux.HandleFunc("/search", handleSearch)
	mux.HandleFunc("/blocks", handleBlocks)
	mux.HandleFunc("/industry", handleIndustry)
	mux.HandleFunc("/diag/sources", handleDiagSources)
	mux.HandleFunc("/diag/hy", handleDiagHy)
	go func() {
		for range time.Tick(5 * time.Minute) {
			cache.purge()
		}
	}()
}

// ---------- health ----------

func handleHealth(w http.ResponseWriter, r *http.Request) {
	codesMu.RLock()
	nCodes := len(codesAll)
	codesMu.RUnlock()
	writeJSON(w, 200, map[string]any{
		"ok":         true,
		"service":    "tdx-bridge",
		"uptime_sec": int(time.Since(startAt).Seconds()),
		"cache":      cache.size(),
		"codes":      nCodes,
		"stat":       statReady(),
		"blocks":     blocksReady(),
		"ts":         time.Now().Unix(),
	})
}

// ---------- 行情 ----------

type quoteOut struct {
	Exchange  string     `json:"exchange"`
	Code      string     `json:"code"`
	Name      string     `json:"name"`
	Open      float64    `json:"open"`
	High      float64    `json:"high"`
	Low       float64    `json:"low"`
	Close     float64    `json:"close"`
	LastClose float64    `json:"last_close"`
	Volume    int        `json:"volume"`
	Amount    float64    `json:"amount"`
	Chg       float64    `json:"chg"`
	ChgPct    float64    `json:"chg_pct"`
	BuyPrice  [5]float64 `json:"buy_price"`
	BuyVol    [5]int     `json:"buy_vol"`
	SellPrice [5]float64 `json:"sell_price"`
	SellVol   [5]int     `json:"sell_vol"`
	Time      string     `json:"time"`
}

func quoteMany(codes []string) ([]quoteOut, error) {
	items, err := tdx.GetQuote(codes...)
	if err != nil || len(items) == 0 {
		// 批量失败时逐只兜底（某只停牌/代码异常不应拖垮整批）
		var out []quoteOut
		var lastErr error = err
		for _, c := range codes {
			one, e := tdx.GetQuote(c)
			if e != nil || len(one) == 0 {
				if e != nil {
					lastErr = e
				}
				continue
			}
			out = append(out, toQuoteOut(one[0]))
		}
		if len(out) == 0 {
			if lastErr == nil {
				lastErr = fmt.Errorf("未取到行情")
			}
			return nil, lastErr
		}
		return out, nil
	}
	out := make([]quoteOut, 0, len(items))
	for _, it := range items {
		out = append(out, toQuoteOut(it))
	}
	return out, nil
}

func toQuoteOut(it tdx.QuoteItem) quoteOut {
	price := it.Close
	if price <= 0 {
		price = it.LastClose
	}
	chg := price - it.LastClose
	pct := 0.0
	if it.LastClose > 0 {
		pct = chg / it.LastClose * 100
	}
	return quoteOut{
		Exchange: it.Exchange, Code: it.Code, Name: nameOf(it.Code),
		Open: it.Open, High: it.High, Low: it.Low, Close: it.Close, LastClose: it.LastClose,
		Volume: it.Volume, Amount: it.Amount, Chg: chg, ChgPct: pct,
		BuyPrice: it.BuyPrice, BuyVol: it.BuyVol, SellPrice: it.SellPrice, SellVol: it.SellVol,
		Time: time.Now().Format("15:04:05"),
	}
}

func handleQuote(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	codes := csv(r.URL.Query().Get("codes"))
	if len(codes) == 0 {
		fail(w, 400, fmt.Errorf("缺少 codes 参数"))
		return
	}
	v, cached, err := cachedFetch("quote:"+strings.Join(codes, ","), 2*time.Second, func() (any, error) {
		return quoteMany(codes)
	})
	if err != nil {
		fail(w, 502, err)
		return
	}
	okData(w, v, cached, started)
}

var indexNames = map[string]string{
	"000001": "上证指数", "399001": "深证成指", "399006": "创业板指",
	"000680": "科创综指", "000905": "中证500", "000852": "中证1000",
	"899050": "北证50", "000300": "沪深300", "000016": "上证50",
}

type indexQuoteOut struct {
	Code     string  `json:"code"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	PrevClose float64 `json:"prev_close"`
	Chg      float64 `json:"chg"`
	ChgPct   float64 `json:"chg_pct"`
	Amount   float64 `json:"amount"`
	Date     string  `json:"date"`
}

func handleIndexQuote(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	codes := csv(r.URL.Query().Get("codes"))
	if len(codes) == 0 {
		codes = []string{"000001", "399001", "399006", "000680", "000905", "000852"}
	}
	key := "idx:" + strings.Join(codes, ",")
	v, cached, err := cachedFetch(key, 5*time.Second, func() (any, error) {
		out := make([]indexQuoteOut, 0, len(codes))
		var firstErr error
		for _, c := range codes {
			ks, e := tdx.GetIndexKline(c, tdx.KlineDay, 0, 3)
			if e != nil || len(ks) == 0 {
				if e != nil && firstErr == nil {
					firstErr = e
				}
				continue
			}
			last := ks[len(ks)-1]
			prev := 0.0
			if len(ks) >= 2 {
				prev = ks[len(ks)-2].Close
			}
			chg := last.Close - prev
			pct := 0.0
			if prev > 0 {
				pct = chg / prev * 100
			}
			name := indexNames[c]
			if name == "" {
				name = c
			}
			out = append(out, indexQuoteOut{
				Code: c, Name: name, Price: last.Close, PrevClose: prev,
				Chg: chg, ChgPct: pct, Amount: last.Amount, Date: last.Time[:10],
			})
		}
		if len(out) == 0 {
			if firstErr == nil {
				firstErr = fmt.Errorf("指数行情未取到")
			}
			return nil, firstErr
		}
		return out, nil
	})
	if err != nil {
		fail(w, 502, err)
		return
	}
	okData(w, v, cached, started)
}

// ---------- K 线 ----------

var klinePeriods = map[string]tdx.KlineType{
	"1m": tdx.KlineMinute, "5m": tdx.Kline5Minute, "15m": tdx.Kline15Minute,
	"30m": tdx.Kline30Minute, "60m": tdx.Kline60Minute,
	"day": tdx.KlineDay, "week": tdx.KlineWeek, "month": tdx.KlineMonth,
	"quarter": tdx.KlineQuarter, "year": tdx.KlineYear,
}

func handleKline(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	code := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("code")))
	if code == "" {
		fail(w, 400, fmt.Errorf("缺少 code 参数"))
		return
	}
	period := qs(r, "period", "day")
	kt, okp := klinePeriods[period]
	if !okp {
		fail(w, 400, fmt.Errorf("不支持的 period: %s", period))
		return
	}
	count := atoi(qs(r, "count", "60"), 60)
	if count <= 0 || count > 800 {
		count = 60
	}
	start := atoi(qs(r, "start", "0"), 0)
	isIndex := qs(r, "index", "0") == "1"
	adjust := qs(r, "adjust", "none")

	key := fmt.Sprintf("kl:%s:%s:%d:%d:%v:%s", code, period, count, start, isIndex, adjust)
	v, cached, err := cachedFetch(key, 20*time.Second, func() (any, error) {
		if adjust != "none" && period == "day" && !isIndex {
			var all []tdx.KlineItem
			var e error
			if adjust == "hfq" {
				all, e = tdx.GetHFQKlineDay(code)
			} else {
				all, e = tdx.GetQFQKlineDay(code)
			}
			if e != nil {
				return nil, e
			}
			if len(all) > count {
				all = all[len(all)-count:]
			}
			return all, nil
		}
		if isIndex {
			return tdx.GetIndexKline(code, kt, uint16(start), uint16(count))
		}
		return tdx.GetKline(code, kt, uint16(start), uint16(count))
	})
	if err != nil {
		fail(w, 502, err)
		return
	}
	okData(w, v, cached, started)
}

// ---------- 分时 / 逐笔 ----------

func handleMinute(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	if code == "" {
		fail(w, 400, fmt.Errorf("缺少 code 参数"))
		return
	}
	date := strings.TrimSpace(r.URL.Query().Get("date"))
	v, cached, err := cachedFetch("min:"+code+":"+date, 10*time.Second, func() (any, error) {
		return tdx.GetMinute(code, date)
	})
	if err != nil {
		fail(w, 502, err)
		return
	}
	okData(w, v, cached, started)
}

func handleTrade(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	if code == "" {
		fail(w, 400, fmt.Errorf("缺少 code 参数"))
		return
	}
	date := strings.TrimSpace(r.URL.Query().Get("date"))
	all := qs(r, "all", "0") == "1"
	key := fmt.Sprintf("trade:%s:%s:%v", code, date, all)
	v, cached, err := cachedFetch(key, 5*time.Second, func() (any, error) {
		if date == "" {
			if all {
				return tdx.GetMinuteTradeAll(code)
			}
			return tdx.GetMinuteTrade(code, 0, 200)
		}
		if all {
			return tdx.GetHistoryMinuteTradeDay(code, date)
		}
		return tdx.GetHistoryMinuteTrade(code, date, 0, 200)
	})
	if err != nil {
		fail(w, 502, err)
		return
	}
	okData(w, v, cached, started)
}

// ---------- 财务 / 统计 ----------

// moneyScale 修正上游库的单位偏差。
//
// tdxlib 的 finance 解码把资产/负债/利润类字段按「万元」×10000 处理（model_finance.go），
// 实测原始值单位是「千元」，×10000 后整体放大 10 倍：
//   600519 净资产 应约 2712 亿元，库输出 2.712e12；
//   601398 总资产 应约 57.8 万亿元，库输出 5.78e14。
// 股本类字段（总股本/流通股本）单位是「万股」，×10000 正确，不能一起除。
const moneyScale = 10.0

// financeOut 是「单位已修正为元」的财务快照（英文键，便于 Python 直接消费）。
type financeOut struct {
	Code         string  `json:"code"`
	Name         string  `json:"name,omitempty"`
	UpdatedDate  string  `json:"updated_date"`
	IPODate      string  `json:"ipo_date"`
	TotalShares  float64 `json:"total_shares"`  // 股
	FloatShares  float64 `json:"float_shares"`  // 股
	Shareholders float64 `json:"shareholders"`  // 户
	TotalAssets  float64 `json:"total_assets"`  // 元
	NetAssets    float64 `json:"net_assets"`    // 元
	CurrentAssets float64 `json:"current_assets"`
	FixedAssets  float64 `json:"fixed_assets"`
	IntangibleAssets float64 `json:"intangible_assets"`
	CurrentLiab  float64 `json:"current_liabilities"`
	LongLiab     float64 `json:"long_liabilities"`
	CapitalReserve float64 `json:"capital_reserve"`
	Revenue      float64 `json:"revenue"`       // 主营收入 元
	MainProfit   float64 `json:"main_profit"`
	OperatingProfit float64 `json:"operating_profit"`
	InvestmentIncome float64 `json:"investment_income"`
	OperatingCashflow float64 `json:"operating_cashflow"`
	TotalProfit  float64 `json:"total_profit"`
	NetProfit    float64 `json:"net_profit"`
	RetainedEarnings float64 `json:"retained_earnings"`
	Source       string  `json:"source"`
}

func toFinanceOut(f *tdx.FinanceItem) *financeOut {
	if f == nil {
		return nil
	}
	m := func(v float64) float64 {
		if v == 0 {
			return 0
		}
		return v / moneyScale
	}
	return &financeOut{
		Code: f.Code, Name: nameOf(f.Code),
		UpdatedDate: f.UpdatedDate, IPODate: f.IPODate,
		TotalShares: f.ZongGuBen, FloatShares: f.LiuTongGuBen, Shareholders: f.GuDongRenShu,
		TotalAssets: m(f.ZongZiChan), NetAssets: m(f.JingZiChan),
		CurrentAssets: m(f.LiuDongZiChan), FixedAssets: m(f.GuDingZiChan),
		IntangibleAssets: m(f.WuXingZiChan),
		CurrentLiab: m(f.LiuDongFuZhai), LongLiab: m(f.ChangQiFuZhai),
		CapitalReserve: m(f.ZiBenGongJiJin),
		Revenue: m(f.ZhuYingShouRu), MainProfit: m(f.ZhuYingLiRun),
		OperatingProfit: m(f.YingYeLiRun), InvestmentIncome: m(f.TouZiShouYi),
		OperatingCashflow: m(f.JingYingXianJinLiu),
		TotalProfit: m(f.LiRunZongHe), NetProfit: m(f.JingLiRun),
		RetainedEarnings: m(f.WeiFenLiRun),
		Source: "通达信",
	}
}

func financeOf(code string) *financeOut {
	v, _, err := cachedFetch("fin:"+code, 10*time.Minute, func() (any, error) {
		it, e := tdx.GetFinance(code)
		if e != nil {
			return nil, e
		}
		return toFinanceOut(it), nil
	})
	if err != nil {
		return nil
	}
	if f, ok := v.(*financeOut); ok {
		return f
	}
	return nil
}

func handleFinance(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	codes := csv(r.URL.Query().Get("codes"))
	if len(codes) == 0 {
		fail(w, 400, fmt.Errorf("缺少 codes 参数"))
		return
	}
	out := make([]*financeOut, 0, len(codes))
	var firstErr error
	for _, c := range codes {
		f := financeOf(c)
		if f == nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("%s 财务未取到", c)
			}
			continue
		}
		out = append(out, f)
	}
	if len(out) == 0 {
		fail(w, 502, firstErr)
		return
	}
	okData(w, out, false, started)
}

type statRec struct {
	Code      string  `json:"code"`
	Date      string  `json:"date"`
	PETTM     float64 `json:"pe_ttm"`
	PEStatic  float64 `json:"pe_static"`
	DivYield  float64 `json:"div_yield"`
	TrendDays int     `json:"trend_days"`
	ChangePct float64 `json:"change_pct"`
	Chg5      float64 `json:"chg_5"`
	Chg10     float64 `json:"chg_10"`
	Chg20     float64 `json:"chg_20"`
	Chg60     float64 `json:"chg_60"`
	ChgYTD    float64 `json:"chg_ytd"`
}

var (
	statMu      sync.RWMutex
	statByCode  map[string]statRec
	statLoading bool
	statLoaded  time.Time
)

func statReady() bool {
	statMu.RLock()
	defer statMu.RUnlock()
	return statByCode != nil
}

func statFor(code string) *statRec {
	statMu.RLock()
	m := statByCode
	statMu.RUnlock()
	if m == nil {
		go ensureStat()
		return nil
	}
	if r, ok := m[code]; ok {
		return &r
	}
	return nil
}

func ensureStat() {
	statMu.Lock()
	if statByCode != nil || statLoading {
		statMu.Unlock()
		return
	}
	statLoading = true
	statMu.Unlock()
	defer func() {
		statMu.Lock()
		statLoading = false
		statMu.Unlock()
	}()

	// 磁盘缓存 10 分钟
	fp := filepath.Join(dataDir, "stat.json")
	if fi, err := os.Stat(fp); err == nil && time.Since(fi.ModTime()) < 10*time.Minute {
		var m map[string]statRec
		if b, e := os.ReadFile(fp); e == nil && json.Unmarshal(b, &m) == nil && len(m) > 0 {
			statMu.Lock()
			statByCode = m
			statLoaded = fi.ModTime()
			statMu.Unlock()
			log.Printf("[bridge] 统计缓存载入: %d 条", len(m))
			return
		}
	}

	items, err := tdx.GetStockStats()
	if err != nil {
		log.Printf("[bridge] 统计下载失败: %v", err)
		return
	}
	m := make(map[string]statRec, len(items))
	for _, it := range items {
		m[it.Code] = statRec{
			Code: it.Code, Date: it.Date, PETTM: it.PETTM, PEStatic: it.PEStatic,
			DivYield: it.DivYield, TrendDays: it.TrendDays, ChangePct: it.ChangePct,
			Chg5: it.Chg5, Chg10: it.Chg10, Chg20: it.Chg20, Chg60: it.Chg60, ChgYTD: it.ChgYTD,
		}
	}
	statMu.Lock()
	statByCode = m
	statLoaded = time.Now()
	statMu.Unlock()
	if b, e := json.Marshal(m); e == nil {
		_ = os.WriteFile(fp, b, 0o644)
	}
	log.Printf("[bridge] 统计就绪: %d 条", len(m))
}

func handleStat(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	codes := csv(r.URL.Query().Get("codes"))
	v, cached, err := cachedFetch("statq:"+strings.Join(codes, ","), 30*time.Second, func() (any, error) {
		if statByCode == nil {
			ensureStat()
		}
		statMu.RLock()
		m := statByCode
		statMu.RUnlock()
		if m == nil {
			return nil, fmt.Errorf("统计尚未就绪")
		}
		if len(codes) == 0 {
			return m, nil
		}
		out := make(map[string]statRec, len(codes))
		for _, c := range codes {
			if r, ok := m[c]; ok {
				out[c] = r
			}
		}
		return out, nil
	})
	if err != nil {
		fail(w, 503, err)
		return
	}
	okData(w, v, cached, started)
}

// ---------- 个股综合（行情 + 财务 + 估值） ----------

func boardOf(code string) string {
	switch {
	case strings.HasPrefix(code, "688"), strings.HasPrefix(code, "689"):
		return "科创板"
	case strings.HasPrefix(code, "300"), strings.HasPrefix(code, "301"):
		return "创业板"
	case strings.HasPrefix(code, "920"), strings.HasPrefix(code, "8"), strings.HasPrefix(code, "4"):
		return "北交所"
	case strings.HasPrefix(code, "6"):
		return "沪市主板"
	default:
		return "深市主板"
	}
}

func handleFundamental(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	code := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("code")))
	if code == "" {
		fail(w, 400, fmt.Errorf("缺少 code 参数"))
		return
	}
	v, cached, err := cachedFetch("fund:"+code, 3*time.Second, func() (any, error) {
		return buildFundamental(code)
	})
	if err != nil {
		fail(w, 502, err)
		return
	}
	okData(w, v, cached, started)
}

// handleStock 一次返回「行情 + 估值 + 行业」，对应 app.py 里 sina_stock + em_stock
// 两个公网接口的合并结果，字段名与旧实现保持一致，便于直接替换。
func handleStock(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	code := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("code")))
	if code == "" {
		fail(w, 400, fmt.Errorf("缺少 code 参数"))
		return
	}
	v, cached, err := cachedFetch("stock:"+code, 3*time.Second, func() (any, error) {
		f, e := buildFundamental(code)
		if e != nil {
			return nil, e
		}
		ind, idx := industryOf(code)
		if ind == "" {
			// 行业板块还没载入时给一次同步机会，避免首屏「未获取」
			ensureBlocks("industry")
			ind, idx = industryOf(code)
		}
		f["industry"] = ind
		if idx != "" {
			f["industry_index"] = idx
		}
		f["asof"] = time.Now().Format("2006-01-02 15:04:05")
		return f, nil
	})
	if err != nil {
		fail(w, 502, err)
		return
	}
	okData(w, v, cached, started)
}

func buildFundamental(code string) (map[string]any, error) {
	qs, err := quoteMany([]string{code})
	if err != nil || len(qs) == 0 {
		if err == nil {
			err = fmt.Errorf("行情未取到")
		}
		return nil, err
	}
	q := qs[0]
	price := q.Close
	suspended := false
	if price <= 0 {
		// 停牌/无成交：退回昨收价并显式标记，绝不把「0 涨跌」当成正常行情
		price = q.LastClose
		suspended = true
	}

	f := financeOf(code)

	out := map[string]any{
		"name": q.Name, "code": code, "price": price, "prev_close": q.LastClose,
		"open": q.Open, "high": q.High, "low": q.Low,
		"volume": q.Volume, "volume_unit": "手",
		"amount": q.Amount, "chg": q.Chg, "chg_pct": q.ChgPct,
		"suspended": suspended,
		// 上市板块（沪市主板/创业板/科创板/北交所），**不是**东财那个「地域板块」
		"market_board": boardOf(code),
		"source":       "通达信",
	}
	if suspended {
		out["chg_pct"] = nil
		out["chg"] = nil
	}
	if out["name"] == "" || out["name"] == nil {
		out["name"] = code
	}

	var totalShares, floatShares float64
	if f != nil {
		totalShares = f.TotalShares
		floatShares = f.FloatShares
	}
	// 总市值/流通市值/换手率：实测与东财、腾讯完全一致，可以放行
	if totalShares > 0 && price > 0 {
		out["total_mv"] = price * totalShares
	}
	if floatShares > 0 && price > 0 {
		out["float_mv"] = price * floatShares
	}
	if floatShares > 0 && q.Volume > 0 {
		out["turnover"] = float64(q.Volume) * 100 / floatShares * 100
	}
	out["total_shares"] = totalShares
	out["float_shares"] = floatShares

	// 通达信盘后统计（tdxstat.cfg）单独放 stat 里：
	// 它的 PE(TTM) 与东财 f162 口径不一致（实测最多差 48%），净资产含少数股东权益，
	// 所以 **不输出 pe / pb**，避免上游拿去做「假数据」。
	if st := statFor(code); st != nil {
		out["stat_date"] = st.Date
		out["stat"] = map[string]any{
			"pe_ttm":     st.PETTM,
			"pe_static":  st.PEStatic,
			"div_yield":  st.DivYield,
			"trend_days": st.TrendDays,
			"chg_5":      st.Chg5,
			"chg_10":     st.Chg10,
			"chg_20":     st.Chg20,
			"chg_60":     st.Chg60,
			"chg_ytd":    st.ChgYTD,
		}
	}

	// 行业：本机连的服务器 block_hy.dat 返回 0 字节，绝大多数股票取不到，
	// 取到才给，取不到就留空由上游回退东财。
	if ind, idx := industryOf(code); ind != "" {
		out["industry"] = ind
		if idx != "" {
			out["industry_index"] = idx
		}
	}
	return out, nil
}

func closeOnDate(code, yyyymmdd string) float64 {
	if len(yyyymmdd) != 8 {
		return 0
	}
	want := yyyymmdd[:4] + "-" + yyyymmdd[4:6] + "-" + yyyymmdd[6:]
	ks, err := tdx.GetKline(code, tdx.KlineDay, 0, 15)
	if err != nil {
		return 0
	}
	for i := len(ks) - 1; i >= 0; i-- {
		if strings.HasPrefix(ks[i].Time, want) {
			return ks[i].Close
		}
	}
	return 0
}

// ---------- F10 ----------

func handleF10Cats(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	if code == "" {
		fail(w, 400, fmt.Errorf("缺少 code 参数"))
		return
	}
	ex := tdx.DetectExByCode(code)
	v, cached, err := cachedFetch("f10c:"+code, time.Hour, func() (any, error) {
		return tdx.GetCompanyCategories(code, ex)
	})
	if err != nil {
		fail(w, 502, err)
		return
	}
	okData(w, v, cached, started)
}

func handleF10Content(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	file := strings.TrimSpace(r.URL.Query().Get("file"))
	if code == "" || file == "" {
		fail(w, 400, fmt.Errorf("缺少 code/file 参数"))
		return
	}
	start := uint32(atoi(qs(r, "start", "0"), 0))
	length := uint32(atoi(qs(r, "length", "0"), 0))
	ex := tdx.DetectExByCode(code)
	v, cached, err := cachedFetch(fmt.Sprintf("f10x:%s:%s:%d:%d", code, file, start, length), time.Hour, func() (any, error) {
		return tdx.GetCompanyContent(code, ex, file, start, length)
	})
	if err != nil {
		fail(w, 502, err)
		return
	}
	okData(w, v, cached, started)
}

func handleF10(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	cat := strings.TrimSpace(r.URL.Query().Get("cat"))
	if code == "" {
		fail(w, 400, fmt.Errorf("缺少 code 参数"))
		return
	}
	ex := tdx.DetectExByCode(code)
	v, cached, err := cachedFetch("f10:"+code+":"+cat, time.Hour, func() (any, error) {
		cats, e := tdx.GetCompanyCategories(code, ex)
		if e != nil {
			return nil, e
		}
		if len(cats) == 0 {
			return nil, fmt.Errorf("F10 分类为空")
		}
		pick := cats[0]
		if cat != "" {
			found := false
			for _, c := range cats {
				if c.Name == cat {
					pick = c
					found = true
					break
				}
			}
			if !found {
				for _, c := range cats {
					if strings.Contains(c.Name, cat) {
						pick = c
						found = true
						break
					}
				}
			}
			if !found {
				names := make([]string, 0, len(cats))
				for _, c := range cats {
					names = append(names, c.Name)
				}
				return nil, fmt.Errorf("未找到分类 %q，可选: %s", cat, strings.Join(names, "/"))
			}
		}
		txt, e := tdx.GetCompanyContent(code, ex, pick.Filename, pick.Start, pick.Length)
		if e != nil {
			return nil, e
		}
		return map[string]any{"category": pick.Name, "filename": pick.Filename, "content": txt}, nil
	})
	if err != nil {
		fail(w, 502, err)
		return
	}
	okData(w, v, cached, started)
}

// ---------- 代码表 / 搜索 ----------

type codeRec struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Market string `json:"market"`
}

var (
	codesMu      sync.RWMutex
	codesAll     []codeRec
	codesByCode  map[string]codeRec
	codesLoading bool
	codesLoaded  time.Time
)

func nameOf(code string) string {
	codesMu.RLock()
	defer codesMu.RUnlock()
	if codesByCode == nil {
		return ""
	}
	return codesByCode[strings.ToUpper(strings.TrimSpace(code))].Name
}

func codesReady() bool {
	codesMu.RLock()
	defer codesMu.RUnlock()
	return codesAll != nil
}

func ensureCodes(block bool) []codeRec {
	codesMu.RLock()
	list := codesAll
	codesMu.RUnlock()
	if list != nil {
		return list
	}
	if !block {
		go ensureCodes(true)
		return nil
	}
	codesMu.Lock()
	if codesAll != nil {
		list = codesAll
		codesMu.Unlock()
		return list
	}
	if codesLoading {
		codesMu.Unlock()
		// 等待其他协程加载完成（最多 15s）
		for i := 0; i < 150; i++ {
			time.Sleep(100 * time.Millisecond)
			codesMu.RLock()
			list = codesAll
			codesMu.RUnlock()
			if list != nil {
				return list
			}
		}
		return nil
	}
	codesLoading = true
	codesMu.Unlock()
	defer func() {
		codesMu.Lock()
		codesLoading = false
		codesMu.Unlock()
	}()

	// 磁盘缓存 12h
	fp := filepath.Join(dataDir, "codes.json")
	if fi, err := os.Stat(fp); err == nil && time.Since(fi.ModTime()) < 12*time.Hour {
		var cached []codeRec
		if b, e := os.ReadFile(fp); e == nil && json.Unmarshal(b, &cached) == nil && len(cached) > 100 {
			setCodes(cached, fi.ModTime())
			log.Printf("[bridge] 代码表缓存载入: %d 条", len(cached))
			return cached
		}
	}

	list = nil
	if items, err := tdx.GetAllCodes(); err == nil {
		for _, it := range items {
			list = append(list, codeRec{Code: it.Code, Name: it.Name, Market: tdx.MarketOf(it.Code)})
		}
	} else {
		log.Printf("[bridge] 沪深代码表下载失败: %v", err)
	}
	if items, err := tdx.GetCodes(protocol.ExchangeBJ); err == nil {
		for _, it := range items {
			list = append(list, codeRec{Code: it.Code, Name: it.Name, Market: "BJ"})
		}
	} else {
		log.Printf("[bridge] 北交所代码表下载失败: %v", err)
	}
	if len(list) == 0 {
		return nil
	}
	setCodes(list, time.Now())
	if b, e := json.Marshal(list); e == nil {
		_ = os.WriteFile(fp, b, 0o644)
	}
	log.Printf("[bridge] 代码表就绪: %d 条", len(list))
	return list
}

func setCodes(list []codeRec, at time.Time) {
	m := make(map[string]codeRec, len(list))
	for _, it := range list {
		m[it.Code] = it
	}
	codesMu.Lock()
	codesAll = list
	codesByCode = m
	codesLoaded = at
	codesMu.Unlock()
}

func handleCodes(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	market := strings.ToUpper(qs(r, "market", "all"))
	list := ensureCodes(true)
	if list == nil {
		fail(w, 503, fmt.Errorf("代码表尚未就绪"))
		return
	}
	if market != "ALL" {
		filtered := make([]codeRec, 0, len(list))
		for _, it := range list {
			if strings.EqualFold(it.Market, market) {
				filtered = append(filtered, it)
			}
		}
		list = filtered
	}
	okData(w, list, false, started)
}

type searchHit struct {
	Name   string `json:"name"`
	Code   string `json:"code"`
	Market string `json:"market"`
	Src    string `json:"src"`
	Exact  bool   `json:"exact"`
}

func normalizeSearch(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func handleSearch(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	q := r.URL.Query().Get("q")
	limit := atoi(qs(r, "limit", "10"), 10)
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	if strings.TrimSpace(q) == "" {
		okData(w, []searchHit{}, false, started)
		return
	}
	list := ensureCodes(true)
	if list == nil {
		fail(w, 503, fmt.Errorf("代码表尚未就绪"))
		return
	}
	nq := normalizeSearch(q)
	type scored struct {
		hit   searchHit
		score int
	}
	var hits []scored
	for _, it := range list {
		nname := normalizeSearch(it.Name)
		score := 99
		if it.Code == q || nname == nq {
			score = 0
		} else if strings.HasPrefix(nname, nq) || strings.HasPrefix(it.Code, q) {
			score = 1
		} else if strings.Contains(nname, nq) {
			score = 2
		}
		if score < 99 {
			hits = append(hits, scored{searchHit{
				Name: it.Name, Code: it.Code, Market: it.Market,
				Src: "通达信代码表", Exact: score == 0,
			}, score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].score != hits[j].score {
			return hits[i].score < hits[j].score
		}
		return hits[i].hit.Code < hits[j].hit.Code
	})
	out := make([]searchHit, 0, limit)
	for i := 0; i < len(hits) && i < limit; i++ {
		out = append(out, hits[i].hit)
	}
	okData(w, out, false, started)
}

// ---------- 板块 / 行业 ----------

type blockRec struct {
	Name  string   `json:"name"`
	Index string   `json:"index"`
	Codes []string `json:"codes"`
}

var (
	blocksMu   sync.RWMutex
	blocksBy   = map[string][]blockRec{}
	indMu      sync.RWMutex
	indByCode  map[string]string
	indIdxBy   map[string]string
	blockLoads = map[string]bool{}
)

func blocksReady() bool {
	blocksMu.RLock()
	defer blocksMu.RUnlock()
	return len(blocksBy) > 0
}

func blockFile(t string) string {
	switch t {
	case "concept":
		return "blocks_concept.json"
	case "style":
		return "blocks_style.json"
	case "region":
		return "blocks_region.json"
	default:
		return "blocks_industry.json"
	}
}

func ensureBlocks(t string) []blockRec {
	blocksMu.RLock()
	if b, ok := blocksBy[t]; ok {
		blocksMu.RUnlock()
		return b
	}
	blocksMu.RUnlock()

	blocksMu.Lock()
	if b, ok := blocksBy[t]; ok {
		blocksMu.Unlock()
		return b
	}
	if blockLoads[t] {
		blocksMu.Unlock()
		for i := 0; i < 100; i++ {
			time.Sleep(100 * time.Millisecond)
			blocksMu.RLock()
			b, ok := blocksBy[t]
			blocksMu.RUnlock()
			if ok {
				return b
			}
		}
		return nil
	}
	blockLoads[t] = true
	blocksMu.Unlock()
	defer func() {
		blocksMu.Lock()
		blockLoads[t] = false
		blocksMu.Unlock()
	}()

	fp := filepath.Join(dataDir, blockFile(t))
	if fi, err := os.Stat(fp); err == nil && time.Since(fi.ModTime()) < 2*time.Hour {
		var list []blockRec
		if b, e := os.ReadFile(fp); e == nil && json.Unmarshal(b, &list) == nil && len(list) > 0 {
			storeBlocks(t, list)
			log.Printf("[bridge] 板块缓存载入 %s: %d 个", t, len(list))
			return list
		}
	}

	var src []tdx.BlockItem
	var err error
	switch t {
	case "concept":
		src, err = tdx.GetConceptBlocks()
	case "style":
		src, err = tdx.GetStyleBlocks()
	case "region":
		src, err = tdx.GetRegionBlocks()
	default:
		src, err = tdx.GetIndustryBlocks()
	}
	if err != nil {
		log.Printf("[bridge] 板块 %s 下载失败: %v", t, err)
		return nil
	}
	list := make([]blockRec, 0, len(src))
	for _, b := range src {
		list = append(list, blockRec{Name: b.Name, Index: b.Index, Codes: b.Codes})
	}
	storeBlocks(t, list)
	if b, e := json.Marshal(list); e == nil {
		_ = os.WriteFile(fp, b, 0o644)
	}
	log.Printf("[bridge] 板块就绪 %s: %d 个", t, len(list))
	return list
}

func storeBlocks(t string, list []blockRec) {
	blocksMu.Lock()
	blocksBy[t] = list
	blocksMu.Unlock()
	if t != "industry" {
		return
	}
	idx := make(map[string]string, 6000)
	idxBy := make(map[string]string, 6000)
	for _, b := range list {
		for _, c7 := range b.Codes {
			if len(c7) != 7 {
				continue
			}
			code := c7[1:]
			if _, ok := idx[code]; !ok {
				idx[code] = b.Name
				idxBy[code] = b.Index
			}
		}
	}
	indMu.Lock()
	indByCode = idx
	indIdxBy = idxBy
	indMu.Unlock()
}

func industryOf(code string) (string, string) {
	if !blocksReady() {
		go ensureBlocks("industry")
		return "", ""
	}
	indMu.RLock()
	defer indMu.RUnlock()
	if indByCode == nil {
		return "", ""
	}
	return indByCode[code], indIdxBy[code]
}

func handleBlocks(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	t := qs(r, "type", "industry")
	list := ensureBlocks(t)
	if list == nil {
		fail(w, 503, fmt.Errorf("板块数据尚未就绪"))
		return
	}
	okData(w, list, false, started)
}

func handleIndustry(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	code := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("code")))
	if code == "" {
		fail(w, 400, fmt.Errorf("缺少 code 参数"))
		return
	}
	if !blocksReady() {
		go ensureBlocks("industry")
	}
	ind, idx := industryOf(code)
	okData(w, map[string]any{"code": code, "industry": ind, "index": idx}, false, started)
}

// ---------- 诊断 ----------

// handleDiagSources 逐个试一遍板块/行业相关数据源，返回成功与否和条数。
// 用于判断某台行情服务器是否提供 block_hy.dat / tdxhy.cfg / zhb.zip。
func handleDiagSources(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	type res struct {
		Name  string `json:"name"`
		OK    bool   `json:"ok"`
		Count int    `json:"count"`
		Error string `json:"error,omitempty"`
		Ms    int64  `json:"ms"`
	}
	tests := []struct {
		name string
		fn   func() (int, error)
	}{
		{"industry_blocks(block_hy.dat)", func() (int, error) {
			b, e := tdx.GetIndustryBlocks()
			return len(b), e
		}},
		{"concept_blocks(block_gn.dat)", func() (int, error) {
			b, e := tdx.GetConceptBlocks()
			return len(b), e
		}},
		{"style_blocks(block_zs.dat)", func() (int, error) {
			b, e := tdx.GetStyleBlocks()
			return len(b), e
		}},
		{"region_blocks(block_fg.dat)", func() (int, error) {
			b, e := tdx.GetRegionBlocks()
			return len(b), e
		}},
		{"tdxhy.cfg", func() (int, error) {
			b, e := tdx.GetTdxHy()
			return len(b), e
		}},
		{"zhb.zip→tdxzs.cfg", func() (int, error) {
			b, e := tdx.GetTdxZs()
			return len(b), e
		}},
		{"zhb.zip→tdxbk.cfg", func() (int, error) {
			b, e := tdx.GetTdxBk()
			return len(b), e
		}},
	}
	out := make([]res, 0, len(tests))
	for _, t := range tests {
		t0 := time.Now()
		n, e := t.fn()
		it := res{Name: t.name, OK: e == nil, Count: n, Ms: time.Since(t0).Milliseconds()}
		if e != nil {
			it.Error = e.Error()
		}
		out = append(out, it)
	}
	okData(w, out, false, started)
}

// handleDiagHy 观察 tdxhy.cfg / tdxzs.cfg 的实际字段，确认行业码→名称的映射方式。
func handleDiagHy(w http.ResponseWriter, r *http.Request) {
	started := time.Now()
	out := map[string]any{}
	hy, err := tdx.GetTdxHy()
	if err != nil {
		out["hy_error"] = err.Error()
	} else {
		sample := hy
		if len(sample) > 8 {
			sample = sample[:8]
		}
		out["hy_count"] = len(hy)
		out["hy_sample"] = sample
		// 统计 TdxHy 取值分布
		dist := map[string]int{}
		for _, h := range hy {
			dist[h.TdxHy]++
		}
		out["hy_distinct"] = len(dist)
		keys := make([]string, 0, len(dist))
		for k := range dist {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		if len(keys) > 60 {
			keys = keys[:60]
		}
		out["hy_keys"] = keys
		for _, c := range []string{"600519", "000001", "300750"} {
			for _, h := range hy {
				if h.Code == c {
					out["lookup_"+c] = h
					break
				}
			}
		}
	}
	zs, err := tdx.GetTdxZs()
	if err != nil {
		out["zs_error"] = err.Error()
	} else {
		ind := make([]tdx.TdxZsItem, 0, 32)
		for _, z := range zs {
			if strings.HasPrefix(z.Code, "880") {
				ind = append(ind, z)
			}
		}
		out["zs_count"] = len(zs)
		if len(ind) > 40 {
			ind = ind[:40]
		}
		out["zs_880_sample"] = ind
	}
	okData(w, out, false, started)
}

// ---------- 预热 ----------

func warmUp() {
	steps := []struct {
		name string
		fn   func()
	}{
		{"代码表", func() { ensureCodes(true) }},
		{"行业板块", func() { ensureBlocks("industry") }},
		{"统计指标", func() { ensureStat() }},
	}
	for _, s := range steps {
		func() {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("[bridge] 预热 %s panic: %v", s.name, r)
				}
			}()
			t0 := time.Now()
			s.fn()
			log.Printf("[bridge] 预热 %s 完成 (%dms)", s.name, time.Since(t0).Milliseconds())
		}()
	}
}
