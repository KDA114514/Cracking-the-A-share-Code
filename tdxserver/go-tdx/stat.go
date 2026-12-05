package tdxsource

import (
	"fmt"
	"log"

	"github.com/stock-analysis/tdxlib/protocol"
)


type StockStatItem struct {
	Market    uint8   `json:"market"`
	Code      string  `json:"code"`
	Date      string  `json:"date"`
	PETTM     float64 `json:"pe_ttm"`
	TrendDays int     `json:"trend_days"`
	ChangePct float64 `json:"change_pct"`
	PEStatic  float64 `json:"pe_static"`
	DivYield  float64 `json:"div_yield"`
	Chg5      float64 `json:"chg_5"`
	Chg10     float64 `json:"chg_10"`
	Chg20     float64 `json:"chg_20"`
	Chg60     float64 `json:"chg_60"`
	ChgYTD    float64 `json:"chg_ytd"`
}

type StockStat2Item struct {
	Market     uint8   `json:"market"`
	Code       string  `json:"code"`
	Date       string  `json:"date"`
	BlockIndex string  `json:"block_index"`
	Amount     float64 `json:"amount"`
	AmountPrev float64 `json:"amount_prev"`
	IPOPrice   float64 `json:"ipo_price"`
	High52W    float64 `json:"high_52w"`
	Low52W     float64 `json:"low_52w"`
}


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

func GetXgsg() ([]*protocol.TdxXgsg, error) {
	data, err := downloadStatFile(protocol.FileXgsg)
	if err != nil {
		return nil, err
	}
	return protocol.ParseXgsg(data), nil
}

func downloadStatFile(filename string) ([]byte, error) {
	data, err := downloadBlockFile(filename)
	if err == nil && len(data) > 0 {
		return data, nil
	}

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
