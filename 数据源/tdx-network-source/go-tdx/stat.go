// 通达信盘后统计数据封装
//
// 数据源: 通达信网络数据源（通过 block 协议下载 tdxstat.cfg / tdxstat2.cfg）
// 可直接从 zhb.zip 中提取，也可以通过 block 协议直接下载各 cfg 文件
// 无需浏览器，零 CDP 依赖
package tdxsource

import (
	"fmt"
	"log"

	"github.com/stock-analysis/tdxlib/protocol"
)

// ---------------------------- 数据类型 ----------------------------

// StockStatItem 个股综合统计指标（来自 tdxstat.cfg）
type StockStatItem struct {
	Market    uint8   `json:"market"`
	Code      string  `json:"code"`
	Date      string  `json:"date"`
	PETTM     float64 `json:"pe_ttm"`     // 市盈率(TTM)
	TrendDays int     `json:"trend_days"` // 连涨连跌天数
	ChangePct float64 `json:"change_pct"` // 涨跌幅%
	PEStatic  float64 `json:"pe_static"`  // 静态市盈率
	DivYield  float64 `json:"div_yield"`  // 股息率%
	Chg5      float64 `json:"chg_5"`      // 5日涨跌幅%
	Chg10     float64 `json:"chg_10"`     // 10日涨跌幅%
	Chg20     float64 `json:"chg_20"`     // 20日涨跌幅%
	Chg60     float64 `json:"chg_60"`     // 60日涨跌幅%
	ChgYTD    float64 `json:"chg_ytd"`    // 年初至今涨跌幅%
}

// StockStat2Item 个股资金流向 + 板块归属（来自 tdxstat2.cfg）
type StockStat2Item struct {
	Market     uint8   `json:"market"`
	Code       string  `json:"code"`
	Date       string  `json:"date"`
	BlockIndex string  `json:"block_index"` // 所属板块指数代码
	Amount     float64 `json:"amount"`      // 今日成交额(万元)
	AmountPrev float64 `json:"amount_prev"` // 昨日成交额(万元)
	IPOPrice   float64 `json:"ipo_price"`   // IPO发行价
	High52W    float64 `json:"high_52w"`    // 52周最高价
	Low52W     float64 `json:"low_52w"`     // 52周最低价
}

// ---------------------------- API 函数 ----------------------------

// GetStockStats 获取个股综合统计指标（tdxstat.cfg）
func GetStockStats() ([]StockStatItem, error) {
	data, err := downloadStatFile(protocol.FileTdxStat)
	if err != nil {
		return nil, err
	}
	rawList := protocol.ParseTdxStat(data)
	items := make([]StockStatItem, len(rawList))
	for i, s := range rawList {
		items[i] = StockStatItem{
			Market:    s.Market,
			Code:      s.Code,
			Date:      s.Date,
			PETTM:     s.PETTM,
			TrendDays: s.TrendDays,
			ChangePct: s.ChangePct,
			PEStatic:  s.PEStatic,
			DivYield:  s.DivYield,
			Chg5:      s.Chg5,
			Chg10:     s.Chg10,
			Chg20:     s.Chg20,
			Chg60:     s.Chg60,
			ChgYTD:    s.ChgYTD,
		}
	}
	log.Printf("[Stat] tdxstat.cfg 解析完成: %d 条", len(items))
	return items, nil
}

// GetStockStats2 获取个股资金流向 + 板块归属（tdxstat2.cfg）
func GetStockStats2() ([]StockStat2Item, error) {
	data, err := downloadStatFile(protocol.FileTdxStat2)
	if err != nil {
		return nil, err
	}
	rawList := protocol.ParseTdxStat2(data)
	items := make([]StockStat2Item, len(rawList))
	for i, s := range rawList {
		items[i] = StockStat2Item{
			Market:     s.Market,
			Code:       s.Code,
			Date:       s.Date,
			BlockIndex: s.BlockIndex,
			Amount:     s.Amount,
			AmountPrev: s.AmountPrev,
			IPOPrice:   s.IPOPrice,
			High52W:    s.High52W,
			Low52W:     s.Low52W,
		}
	}
	log.Printf("[Stat] tdxstat2.cfg 解析完成: %d 条", len(items))
	return items, nil
}

// GetStockBlockIndexMap 获取股票代码→板块指数代码映射
// 相当于 block_*.dat 的反向映射，无需名称匹配
func GetStockBlockIndexMap() (map[string]string, error) {
	stats, err := GetStockStats2()
	if err != nil {
		return nil, err
	}
	m := make(map[string]string, len(stats))
	for _, s := range stats {
		if s.BlockIndex != "" {
			m[s.Code] = s.BlockIndex
		}
	}
	return m, nil
}

// GetXgsg 获取新股申购信息
func GetXgsg() ([]*protocol.TdxXgsg, error) {
	data, err := downloadStatFile(protocol.FileXgsg)
	if err != nil {
		return nil, err
	}
	return protocol.ParseXgsg(data), nil
}

// downloadStatFile 尝试直接下载统计文件，失败时从 zhb.zip 中提取
func downloadStatFile(filename string) ([]byte, error) {
	// 策略1: 直接通过 block 协议下载
	data, err := downloadBlockFile(filename)
	if err == nil && len(data) > 0 {
		return data, nil
	}

	// 策略2: 从 zhb.zip 中提取
	log.Printf("[Stat] 直接下载 %s 失败(%v)，尝试从 zhb.zip 提取", filename, err)
	zhb, e := downloadZHB()
	if e != nil {
		return nil, fmt.Errorf("直接下载和 zhb.zip 均失败（%s: %v, zhb: %v）", filename, err, e)
	}
	content, ok := zhb[filename]
	if !ok {
		return nil, fmt.Errorf("zhb.zip 中未找到 %s", filename)
	}
	return content, nil
}
