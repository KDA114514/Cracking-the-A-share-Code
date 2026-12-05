package local

type DayRecord struct {
	Date   string  `json:"date"`
	Open   float64 `json:"open"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Close  float64 `json:"close"`
	Amount float64 `json:"amount"`
	Volume int64   `json:"volume"`
}

type MinuteRecord struct {
	Time   string  `json:"time"`
	Open   float64 `json:"open"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Close  float64 `json:"close"`
	Volume int64   `json:"volume"`
	Amount float64 `json:"amount"`
}

type FinanceRecord struct {
	Code       string `json:"code"`
	ReportDate string `json:"report_date"`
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

type GbbqRecord struct {
	Code     string  `json:"code"`
	Date     string  `json:"date"`
	Category int     `json:"category"`
	C1       float64 `json:"c1"`
	C2       float64 `json:"c2"`
	C3       float64 `json:"c3"`
	C4       float64 `json:"c4"`
}
