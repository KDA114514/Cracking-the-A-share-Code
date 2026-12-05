package tdxsource

import (
	"fmt"

	inx "github.com/stock-analysis/tdxlib"
)

type QuoteItem struct {
	Exchange  string     `json:"exchange"`
	Code      string     `json:"code"`
	Open      float64    `json:"open"`
	High      float64    `json:"high"`
	Low       float64    `json:"low"`
	Close     float64    `json:"close"`
	LastClose float64    `json:"last_close"`
	Volume    int        `json:"volume"`
	Amount    float64    `json:"amount"`
	BuyPrice  [5]float64 `json:"buy_price"`
	BuyVol    [5]int     `json:"buy_vol"`
	SellPrice [5]float64 `json:"sell_price"`
	SellVol   [5]int     `json:"sell_vol"`
}

func GetQuote(codes ...string) ([]QuoteItem, error) {
	p, err := GetPool()
	if err != nil {
		return nil, err
	}
	var items []QuoteItem
	err = p.Do(func(c *inx.Client) error {
		resp, e := c.GetQuote(codes...)
		if e != nil {
			return fmt.Errorf("GetQuote 失败: %w", e)
		}
		for _, q := range resp {
			item := QuoteItem{
				Exchange:  q.Exchange.String(),
				Code:      q.Code,
				Open:      q.K.Open.Float64(),
				High:      q.K.High.Float64(),
				Low:       q.K.Low.Float64(),
				Close:     q.K.Close.Float64(),
				LastClose: q.K.Last.Float64(),
				Volume:    q.TotalHand,
				Amount:    q.Amount,
			}
			for i := 0; i < 5; i++ {
				if i < len(q.BuyLevel) {
					item.BuyPrice[i] = q.BuyLevel[i].Price.Float64()
					item.BuyVol[i] = q.BuyLevel[i].Number
				}
				if i < len(q.SellLevel) {
					item.SellPrice[i] = q.SellLevel[i].Price.Float64()
					item.SellVol[i] = q.SellLevel[i].Number
				}
			}
			items = append(items, item)
		}
		return nil
	})
	return items, err
}

func BatchGetQuote(codes []string) ([]QuoteItem, error) {
	prefixed := make([]string, len(codes))
	for i, code := range codes {
		prefixed[i] = ensureMarketPrefix(code)
	}
	return GetQuote(prefixed...)
}
