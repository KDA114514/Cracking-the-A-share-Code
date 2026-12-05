// 扩展行情封装 — 期货/港股/全球指数（TdxExHq 协议，端口 7727）
// 连接池统一由 tdxsource.go 管理，本文件只调用 GetExPool()
package tdxsource

import (
	"fmt"

	inx "github.com/stock-analysis/tdxlib"
	"github.com/stock-analysis/tdxlib/protocol"
)

// ---------------------------- 数据类型 ----------------------------

// ExMarketItem 扩展市场
type ExMarketItem struct {
	Market    uint16 `json:"market"`
	Category  uint8  `json:"category"`
	Name      string `json:"name"`
	ShortName string `json:"short_name"`
}

// ExInstrumentItem 扩展品种
type ExInstrumentItem struct {
	Category uint8  `json:"category"`
	Market   uint8  `json:"market"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Desc     string `json:"desc"`
}

// ExQuoteItem 扩展行情五档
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

// ExKlineItem 扩展K线
//
// 没有成交额：ExHq 协议的 K 线响应每根 32 字节，OHLC + 持仓 + 成交量 + 结算价
// 已占满，不存在第 4 个附加槽位（详见 tdxlib/protocol/model_ex.go 的 ExKline 注释）。
// 要成交额请走同花顺 `/ths/futures/bars`。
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

// ExMinuteTickItem 扩展分时
type ExMinuteTickItem struct {
	Hour         int     `json:"hour"`
	Minute       int     `json:"minute"`
	Price        float64 `json:"price"`
	AvgPrice     float64 `json:"avg_price"`
	Volume       uint32  `json:"volume"`
	OpenInterest uint32  `json:"open_interest"`
}

// ExTradeTickItem 扩展分笔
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

// ---------------------------- API 函数 ----------------------------

// GetExMarkets 获取扩展市场列表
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

// ExQuoteListItem 扩展行情批量快照（用于期货/港股列表行情）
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

// GetExQuoteList 获取扩展行情批量列表快照
// market: 市场代码, category: 类别(2=港股 3=期货)
// start: 起始偏移, count: 数量(最大500)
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

// GetExInstruments 获取扩展品种列表（分页）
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

// GetExQuote 获取扩展行情五档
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

// GetExBars 获取扩展K线
// category: 0=5分,1=15分,2=30分,3=60分,4=日,5=周,6=月,7=1分,8=1分2,9=日2,10=季,11=年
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

// exPoolItems 扩展行情的公共壳：取扩展连接池 → 拉一次 → 逐条映射。
//
// 当日与历史只差 client 方法（历史多一个 date）、错误文案与结果字段，
// 分别由 fetch 闭包与 conv 吸收。op 必须传原函数名（错误文案是日志与前端提示的一部分）。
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

// exMinuteTickItem 扩展分时槽 → ExMinuteTickItem。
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

// exTradeTickItem 扩展分笔槽 → ExTradeTickItem。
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

// GetExMinute 获取扩展当日分时
func GetExMinute(market uint8, code string) ([]ExMinuteTickItem, error) {
	return exPoolItems("ExMinute",
		func(c *inx.Client) ([]protocol.ExMinuteTick, error) { return c.ExMinute(market, code) },
		exMinuteTickItem)
}

// GetExHistMinute 获取扩展历史分时（date=YYYYMMDD）
func GetExHistMinute(market uint8, code string, date uint32) ([]ExMinuteTickItem, error) {
	return exPoolItems("ExHistMinute",
		func(c *inx.Client) ([]protocol.ExMinuteTick, error) { return c.ExHistMinute(market, code, date) },
		exMinuteTickItem)
}

// GetExTrade 获取扩展当日分笔成交
func GetExTrade(market uint8, code string, start, count uint16) ([]ExTradeTickItem, error) {
	return exPoolItems("ExTrade",
		func(c *inx.Client) ([]protocol.ExTradeTick, error) { return c.ExTrade(market, code, start, count) },
		exTradeTickItem)
}

// GetExHistTrade 获取扩展历史分笔成交（date=YYYYMMDD）
func GetExHistTrade(market uint8, code string, date uint32, start, count uint16) ([]ExTradeTickItem, error) {
	return exPoolItems("ExHistTrade",
		func(c *inx.Client) ([]protocol.ExTradeTick, error) {
			return c.ExHistTrade(market, code, date, start, count)
		},
		exTradeTickItem)
}
