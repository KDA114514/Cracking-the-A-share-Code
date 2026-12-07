// 分笔成交数据封装 — 当日/历史逐笔成交（Level2 级精度）
package tdxsource

import (
	"fmt"
	"time"

	inx "github.com/stock-analysis/tdxlib"
	"github.com/stock-analysis/tdxlib/protocol"
)

// TradeItem 一笔分时成交
type TradeItem struct {
	Time   string  `json:"time"`   // HH:MM 格式
	Price  float64 `json:"price"`  // 成交价
	Volume int     `json:"volume"` // 成交量(手)
	Status int     `json:"status"` // 0=买入, 1=卖出, 2=中性
}

// tradeItems 把协议层分笔列表转成 TradeItem（时间统一 HH:MM:SS）。
//
// 空列表返回 nil（不是空切片）：调用方直接把它当接口的 data 返回，
// nil 序列化成 null、空切片序列化成 [] —— 这是改动前的既有契约，别顺手换成 []。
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

// tradeAllPages 按 size 分页拉全量：**整页前置**（后取的更旧页放到前面），页内顺序保持。
//
// ⚠️ 2026-12-03 **行为修复**（不是等价重构）：原实现把每条都插到切片头部
// （`append([]TradeItem{{...}}, items...)`），这会把**一页内的顺序也反转掉**，
// 于是「页内乱序 + 页间旧页在前」—— 与 tdxlib 的同名全量函数
// （`resp.List = append(r.List, resp.List...)`，整页前置）不一致，两页以上时全局顺序是错的。
// 现在与参考库对齐，`TestTradeAllPagesGlobalAscending` 钉住「页内升序 + 旧页在前」。
//
// size 必须由调用方传：当日分笔单页上限 1800、历史分笔 2000 —— 协议上限，不能合并。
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

// GetMinuteTrade 获取当日分笔成交
// code: 股票代码（6位，自动加市场前缀）
// start: 起始位置（0=最新）
// count: 数量（最多1800）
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

// GetHistoryMinuteTrade 获取历史分笔成交
// code: 股票代码（6位）
// date: 日期 YYYYMMDD
// start: 起始位置（0=最新）
// count: 数量（最多2000）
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

// GetMinuteTradeAll 获取当日全量分笔成交（自动分页拉取）
// 注意：交易进行中调用会有少量遗漏（分页间隔内的新成交）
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

// GetHistoryMinuteTradeDay 获取指定日期全量历史分笔成交（自动分页拉取）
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

// GetTodayTrades 便捷函数 — 获取今日所有分笔成交，自动处理时间和编码
func GetTodayTrades(code string) ([]TradeItem, error) {
	now := time.Now()
	dateStr := now.Format("20060102")

	if now.Hour() < 15 || (now.Hour() == 15 && now.Minute() < 5) {
		// 盘中使用 GetMinuteTrade
		return GetMinuteTradeAll(code)
	}
	// 盘后使用 GetHistoryMinuteTradeDay
	return GetHistoryMinuteTradeDay(code, dateStr)
}
