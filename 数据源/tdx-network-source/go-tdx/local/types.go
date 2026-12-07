// Package local 提供通达信本地 TDX 数据文件解析
//
// 目录结构约定：
//   {TDX_PATH}/vipdoc/{sh|sz}/lday/{sh|sz}{code}.day    — 日线
//   {TDX_PATH}/vipdoc/{sh|sz}/minline/{sh|sz}{code}.lc1  — 1分钟线
//   {TDX_PATH}/vipdoc/{sh|sz}/fzline/{sh|sz}{code}.lc5   — 5分钟线
//   {TDX_PATH}/vipdoc/ds/lday/{market}#{code}.day         — 期货日线(扩展市场)
//   {TDX_PATH}/vipdoc/cw/gpcwYYYYMMDD.dat                 — 财务数据
package local

// DayRecord 通达信日线数据点
type DayRecord struct {
	Date   string  `json:"date"` // YYYY-MM-DD
	Open   float64 `json:"open"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Close  float64 `json:"close"`
	Amount float64 `json:"amount"` // 成交额(元)
	Volume int64   `json:"volume"` // 成交量(股/手)
}

// MinuteRecord 通达信分钟线数据点
type MinuteRecord struct {
	Time   string  `json:"time"` // YYYY-MM-DD HH:MM:SS
	Open   float64 `json:"open"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Close  float64 `json:"close"`
	Volume int64   `json:"volume"`
	Amount float64 `json:"amount"`
}

// FinanceRecord 通达信财务数据点 (gpcw.dat)
type FinanceRecord struct {
	Code       string `json:"code"`
	ReportDate string `json:"report_date"` // YYYYMMDD
	// 以下字段对应 gpcw.dat 中的列
	NetProfit          float64 `json:"净利润,omitempty"`
	RevenueGrowth      float64 `json:"营收增速,omitempty"`
	GrossMargin        float64 `json:"毛利率,omitempty"`
	ROE                float64 `json:"净资产收益率,omitempty"`
	OperatingRevenue   float64 `json:"主营收入,omitempty"`
	OperatingProfit    float64 `json:"营业利润,omitempty"`
	TotalAssets        float64 `json:"总资产,omitempty"`
	CurrentAssets      float64 `json:"流动资产,omitempty"`
	FixedAssets        float64 `json:"固定资产,omitempty"`
	CurrentLiabilities float64 `json:"流动负债,omitempty"`
	TotalEquity        float64 `json:"净资产,omitempty"`
}

// GbbqRecord 股本变迁(除权除息)记录
type GbbqRecord struct {
	Code     string  `json:"code"`
	Date     string  `json:"date"`     // YYYYMMDD
	Category int     `json:"category"` // 1=送股,2=配股,3=分红,4=转增...
	C1       float64 `json:"c1"`
	C2       float64 `json:"c2"`
	C3       float64 `json:"c3"`
	C4       float64 `json:"c4"`
}
