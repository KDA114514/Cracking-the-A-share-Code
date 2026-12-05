package tdxsource

import (
	"fmt"

	inx "github.com/stock-analysis/tdxlib"
	"github.com/stock-analysis/tdxlib/protocol"
)


type ExMarketItem struct {
	Market    uint16 `json:"market"`
	Category  uint8  `json:"category"`
	Name      string `json:"name"`
	ShortName string `json:"short_name"`
}

type ExInstrumentItem struct {
	Category uint8  `json:"category"`
	Market   uint8  `json:"market"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Desc     string `json:"desc"`
}

type ExQuoteItem struct {
	Market   uint8      `json:"market"`
	Code     string     `json:"code"`
	PreClose float64    `json:"pre_close"`
	Open     float64    `json:"open"`
	High     float64    `json:"high"`
	Low      float64    `json:"low"`
	Price    float64    `json:"price"`
	Volume   uint32     `json:"volume"`
	Amount   float64    `json:"amount"`
	Hold     uint32     `json:"hold"`
	Bid      [5]float64 `json:"bid"`
	BidVol   [5]uint32  `json:"bid_vol"`
	Ask      [5]float64 `json:"ask"`
	AskVol   [5]uint32  `json:"ask_vol"`
}

type ExKlineItem struct {
	Datetime string  `json:"datetime"`
	Open     float64 `json:"open"`
	High     float64 `json:"high"`
	Low      float64 `json:"low"`
	Close    float64 `json:"close"`
	Volume   uint32  `json:"volume"`
	Hold     uint32  `json:"hold"`
	Settle   float64 `json:"settle"`
}

type ExMinuteTickItem struct {
	Hour         int     `json:"hour"`
	Minute       int     `json:"minute"`
	Price        float64 `json:"price"`
	AvgPrice     float64 `json:"avg_price"`
	Volume       uint32  `json:"volume"`
	OpenInterest uint32  `json:"open_interest"`
}

type ExTradeTickItem struct {
	Hour       int    `json:"hour"`
	Minute     int    `json:"minute"`
	Second     int    `json:"second"`
	Price      uint32 `json:"price"`
	Volume     uint32 `json:"volume"`
	ZengCang   int32  `json:"zengcang"`
	NatureName string `json:"nature_name"`
	Direction  int    `json:"direction"`
}


func GetExMarkets() ([]ExMarketItem, error) {
	p, err := GetExPool()
	if err != nil {
		return nil, err
	}
	var items []ExMarketItem
	err = p.Do(func(c *inx.Client) error {
		resp, e := c.ExMarkets()
		if e != nil {
			return fmt.Errorf("ExMarkets 失败: %w", e)
		}
		for _, m := range resp {
			items = append(items, ExMarketItem{
				Market:    m.Market,
				Category:  m.Category,
				Name:      m.Name,
				ShortName: m.ShortName,
			})
		}
		return nil
	})
	return items, err
}

type ExQuoteListItem struct {
	Market    uint8   `json:"market"`
	Code      string  `json:"code"`
	Price     float64 `json:"price"`
	PreClose  float64 `json:"pre_close"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Volume    int64   `json:"volume"`
	Hold      int64   `json:"hold"`
	Amount    float64 `json:"amount"`
	ChangePct float64 `json:"change_pct"`
}

func GetExQuoteList(market, category uint8, start, count uint16) ([]ExQuoteListItem, error) {
	p, err := GetExPool()
	if err != nil {
		return nil, err
	}
	var items []ExQuoteListItem
	err = p.Do(func(c *inx.Client) error {
		resp, e := c.ExQuoteList(market, category, start, count)
		if e != nil {
			return fmt.Errorf("ExQuoteList 失败: %w", e)
		}
		for _, q := range resp {
			chg := 0.0
			if q.PreClose > 0 {
				chg = (q.Price - q.PreClose) / q.PreClose * 100
			}
			items = append(items, ExQuoteListItem{
				Market:    market,
				Code:      q.Code,
				Price:     q.Price,
				PreClose:  q.PreClose,
				Open:      q.Open,
				High:      q.High,
				Low:       q.Low,
				Volume:    int64(q.ZongLiang),
				Hold:      int64(q.ChiCang),
				Amount:    q.Amount,
				ChangePct: chg,
			})
		}
		return nil
	})
	return items, err
}

func GetExInstruments(start uint32, count uint16) ([]ExInstrumentItem, error) {
	p, err := GetExPool()
	if err != nil {
		return nil, err
	}
	var items []ExInstrumentItem
	err = p.Do(func(c *inx.Client) error {
		resp, e := c.ExInstruments(start, count)
		if e != nil {
			return fmt.Errorf("ExInstruments 失败: %w", e)
		}
		for _, m := range resp {
			items = append(items, ExInstrumentItem{
				Category: m.Category,
				Market:   m.Market,
				Code:     m.Code,
				Name:     m.Name,
				Desc:     m.Desc,
			})
		}
		return nil
	})
	return items, err
}

func GetExQuote(market uint8, code string) (*ExQuoteItem, error) {
	p, err := GetExPool()
	if err != nil {
		return nil, err
	}
	var item *ExQuoteItem
	err = p.Do(func(c *inx.Client) error {
		q, e := c.ExQuote(market, code)
		if e != nil {
			return fmt.Errorf("ExQuote 失败: %w", e)
		}
		item = &ExQuoteItem{
			Market:   q.Market,
			Code:     q.Code,
			PreClose: q.PreClose,
			Open:     q.Open,
			High:     q.High,
			Low:      q.Low,
			Price:    q.Price,
			Volume:   q.ZongLiang,
			Hold:     q.ChiCang,
		}
		item.Bid = q.Bid
		item.BidVol = q.BidVol
		item.Ask = q.Ask
		item.AskVol = q.AskVol
		return nil
	})
	return item, err
}

func GetExBars(category, market uint8, code string, start, count uint16) ([]ExKlineItem, error) {
	p, err := GetExPool()
	if err != nil {
		return nil, err
	}
	var items []ExKlineItem
	err = p.Do(func(c *inx.Client) error {
		resp, e := c.ExBars(category, market, code, start, count)
		if e != nil {
			return fmt.Errorf("ExBars 失败: %w", e)
		}
		for _, k := range resp {
			items = append(items, ExKlineItem{
				Datetime: k.Datetime,
				Open:     k.Open,
				High:     k.High,
				Low:      k.Low,
				Close:    k.Close,
				Volume:   k.Trade,
				Hold:     k.Position,
				Settle:   k.Price,
			})
		}
		return nil
	})
	return items, err
}

func exPoolItems[T any, R any](op string, fetch func(c *inx.Client) ([]T, error), conv func(T) R) ([]R, error) {
	p, err := GetExPool()
	if err != nil {
		return nil, err
	}
	var items []R
	err = p.Do(func(c *inx.Client) error {
		resp, e := fetch(c)
		if e != nil {
			return fmt.Errorf("%s 失败: %w", op, e)
		}
		for _, t := range resp {
			items = append(items, conv(t))
		}
		return nil
	})
	return items, err
}

func exMinuteTickItem(t protocol.ExMinuteTick) ExMinuteTickItem {
	return ExMinuteTickItem{
		Hour:         t.Hour,
		Minute:       t.Minute,
		Price:        t.Price,
		AvgPrice:     t.AvgPrice,
		Volume:       t.Volume,
		OpenInterest: t.OpenInterest,
	}
}

func exTradeTickItem(t protocol.ExTradeTick) ExTradeTickItem {
	return ExTradeTickItem{
		Hour:       t.Hour,
		Minute:     t.Minute,
		Second:     t.Second,
		Price:      t.Price,
		Volume:     t.Volume,
		ZengCang:   t.ZengCang,
		NatureName: t.NatureName,
		Direction:  t.Direction,
	}
}

func GetExMinute(market uint8, code string) ([]ExMinuteTickItem, error) {
	return exPoolItems("ExMinute",
		func(c *inx.Client) ([]protocol.ExMinuteTick, error) { return c.ExMinute(market, code) },
		exMinuteTickItem)
}

func GetExHistMinute(market uint8, code string, date uint32) ([]ExMinuteTickItem, error) {
	return exPoolItems("ExHistMinute",
		func(c *inx.Client) ([]protocol.ExMinuteTick, error) { return c.ExHistMinute(market, code, date) },
		exMinuteTickItem)
}

func GetExTrade(market uint8, code string, start, count uint16) ([]ExTradeTickItem, error) {
	return exPoolItems("ExTrade",
		func(c *inx.Client) ([]protocol.ExTradeTick, error) { return c.ExTrade(market, code, start, count) },
		exTradeTickItem)
}

func GetExHistTrade(market uint8, code string, date uint32, start, count uint16) ([]ExTradeTickItem, error) {
	return exPoolItems("ExHistTrade",
		func(c *inx.Client) ([]protocol.ExTradeTick, error) {
			return c.ExHistTrade(market, code, date, start, count)
		},
		exTradeTickItem)
}
