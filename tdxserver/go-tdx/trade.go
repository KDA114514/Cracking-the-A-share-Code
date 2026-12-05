package tdxsource

import (
	"fmt"
	"time"

	inx "github.com/stock-analysis/tdxlib"
	"github.com/stock-analysis/tdxlib/protocol"
)

type TradeItem struct {
	Time   string  `json:"time"`
	Price  float64 `json:"price"`
	Volume int     `json:"volume"`
	Status int     `json:"status"`
}

func tradeItems(list protocol.Trades) []TradeItem {
	if len(list) == 0 {
		return nil
	}
	out := make([]TradeItem, 0, len(list))
	for _, t := range list {
		out = append(out, TradeItem{
			Time:   t.Time.Format("15:04:05"),
			Price:  t.Price.Float64(),
			Volume: t.Volume,
			Status: t.Status,
		})
	}
	return out
}

func tradeAllPages(size uint16, page func(start uint16) (protocol.Trades, error)) ([]TradeItem, error) {
	var items []TradeItem
	for start := uint16(0); ; start += size {
		list, err := page(start)
		if err != nil {
			return nil, err
		}
		items = append(tradeItems(list), items...)
		if len(list) < int(size) {
			return items, nil
		}
	}
}

func GetMinuteTrade(code string, start, count uint16) ([]TradeItem, error) {
	p, err := GetPool()
	if err != nil {
		return nil, err
	}
	var items []TradeItem
	err = p.Do(func(c *inx.Client) error {
		resp, e := c.GetMinuteTrade(ensureMarketPrefix(code), start, count)
		if e != nil {
			return fmt.Errorf("GetMinuteTrade 失败: %w", e)
		}
		items = tradeItems(resp.List)
		return nil
	})
	return items, err
}

func GetHistoryMinuteTrade(code, date string, start, count uint16) ([]TradeItem, error) {
	p, err := GetPool()
	if err != nil {
		return nil, err
	}
	var items []TradeItem
	err = p.Do(func(c *inx.Client) error {
		resp, e := c.GetHistoryMinuteTrade(date, ensureMarketPrefix(code), start, count)
		if e != nil {
			return fmt.Errorf("GetHistoryMinuteTrade 失败: %w", e)
		}
		items = tradeItems(resp.List)
		return nil
	})
	return items, err
}

func GetMinuteTradeAll(code string) ([]TradeItem, error) {
	p, err := GetPool()
	if err != nil {
		return nil, err
	}
	var items []TradeItem
	err = p.Do(func(c *inx.Client) error {
		const size = uint16(1800)
		got, e := tradeAllPages(size, func(start uint16) (protocol.Trades, error) {
			resp, err := c.GetMinuteTrade(ensureMarketPrefix(code), start, size)
			if err != nil {
				return nil, fmt.Errorf("GetMinuteTradeAll 失败: %w", err)
			}
			return resp.List, nil
		})
		items = got
		return e
	})
	return items, err
}

func GetHistoryMinuteTradeDay(code, date string) ([]TradeItem, error) {
	p, err := GetPool()
	if err != nil {
		return nil, err
	}
	var items []TradeItem
	err = p.Do(func(c *inx.Client) error {
		const size = uint16(2000)
		got, e := tradeAllPages(size, func(start uint16) (protocol.Trades, error) {
			resp, err := c.GetHistoryMinuteTrade(date, ensureMarketPrefix(code), start, size)
			if err != nil {
				return nil, fmt.Errorf("GetHistoryMinuteTradeDay 失败: %w", err)
			}
			return resp.List, nil
		})
		items = got
		return e
	})
	return items, err
}

func GetTodayTrades(code string) ([]TradeItem, error) {
	now := time.Now()
	dateStr := now.Format("20060102")

	if now.Hour() < 15 || (now.Hour() == 15 && now.Minute() < 5) {
		return GetMinuteTradeAll(code)
	}
	return GetHistoryMinuteTradeDay(code, dateStr)
}
