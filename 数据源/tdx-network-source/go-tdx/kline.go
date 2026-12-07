// 通达信 K 线数据获取
package tdxsource

import (
	"fmt"
	"time"

	inx "github.com/stock-analysis/tdxlib"
	"github.com/stock-analysis/tdxlib/protocol"
)

// KlineType K线周期
type KlineType uint8

const (
	KlineMinute   KlineType = 0 // 1分钟
	Kline5Minute  KlineType = 1 // 5分钟
	Kline15Minute KlineType = 2 // 15分钟
	Kline30Minute KlineType = 3 // 30分钟
	Kline60Minute KlineType = 4 // 60分钟
	KlineDay      KlineType = 5 // 日线
	KlineWeek     KlineType = 6 // 周线
	KlineMonth    KlineType = 7 // 月线
	KlineQuarter  KlineType = 8 // 季度线
	KlineYear     KlineType = 9 // 年线
)

// KlineItem K线数据点
type KlineItem struct {
	Time      string  `json:"time"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	LastClose float64 `json:"last_close"`
	Volume    int64   `json:"volume"`
	Amount    float64 `json:"amount"`
	UpCount   int     `json:"up_count"`
	DownCount int     `json:"down_count"`
}

func getKlineFunc(c *inx.Client, kt KlineType, code string, start, count uint16) (*protocol.KlineResp, error) {
	switch kt {
	case KlineMinute:
		return c.GetKlineMinute(code, start, count)
	case Kline5Minute:
		return c.GetKline5Minute(code, start, count)
	case Kline15Minute:
		return c.GetKline15Minute(code, start, count)
	case Kline30Minute:
		return c.GetKline30Minute(code, start, count)
	case Kline60Minute:
		return c.GetKline60Minute(code, start, count)
	case KlineDay:
		return c.GetKlineDay(code, start, count)
	case KlineWeek:
		return c.GetKlineWeek(code, start, count)
	case KlineMonth:
		return c.GetKlineMonth(code, start, count)
	case KlineQuarter:
		return c.GetKlineQuarter(code, start, count)
	case KlineYear:
		return c.GetKlineYear(code, start, count)
	default:
		return c.GetKlineDay(code, start, count)
	}
}

// getIndexKlineFunc 指数专用K线获取（使用 KindIndex 协议解码）
func getIndexKlineFunc(c *inx.Client, kt KlineType, code string, start, count uint16) (*protocol.KlineResp, error) {
	switch kt {
	case KlineMinute:
		return c.GetIndexMinute(code, start, count)
	case Kline5Minute:
		return c.GetIndex5Minute(code, start, count)
	case Kline15Minute:
		return c.GetIndex15Minute(code, start, count)
	case Kline30Minute:
		return c.GetIndex30Minute(code, start, count)
	case Kline60Minute:
		return c.GetIndex60Minute(code, start, count)
	case KlineDay:
		return c.GetIndexDay(code, start, count)
	default:
		return c.GetIndex(uint8(kt), code, start, count)
	}
}

// GetKline 获取K线数据
// code: 股票代码（自动添加市场前缀）
// kt: K线周期
// start: 起始位置（0=最新）
// count: 数量（最大800）
func GetKline(code string, kt KlineType, start, count uint16) ([]KlineItem, error) {
	p, err := GetPool()
	if err != nil {
		return nil, err
	}
	var items []KlineItem
	err = p.Do(func(c *inx.Client) error {
		resp, e := getKlineFunc(c, kt, ensureMarketPrefix(code), start, count)
		if e != nil {
			return fmt.Errorf("GetKline 失败: %w", e)
		}
		items = klineItems(resp.List)
		return nil
	})
	return items, err
}

// klineItem 把协议层 K 线转成 KlineItem（时间统一 RFC3339）。
func klineItem(k *protocol.Kline) KlineItem {
	return KlineItem{
		Time:      k.Time.Format(time.RFC3339),
		Open:      k.Open.Float64(),
		High:      k.High.Float64(),
		Low:       k.Low.Float64(),
		Close:     k.Close.Float64(),
		LastClose: k.Last.Float64(),
		Volume:    k.Volume,
		Amount:    k.Amount.Float64(),
		UpCount:   k.UpCount,
		DownCount: k.DownCount,
	}
}

// klinePageSize 是 TDX 单页上限（start=0 拿最新一页，页内升序）。
const klinePageSize uint16 = 800

// klineItems 批量转换（`GetKline`/`GetIndexKline` 与分页版共用）。
//
// 空列表返回 nil：单页接口（GetKline/GetIndexKline）原来用 `var items []KlineItem`
// 再 append，0 条时是 nil（JSON null）。分页接口原本就返回非 nil 空切片，
// 由 klineAllPages 单独兜住（见那里）。
func klineItems(list []*protocol.Kline) []KlineItem {
	if len(list) == 0 {
		return nil
	}
	out := make([]KlineItem, 0, len(list))
	for _, k := range list {
		out = append(out, klineItem(k))
	}
	return out
}

// klineAllPages 按 pageSize 分页拉全量，**新页（更旧）前置**，保证返回全局升序（旧→新）。
//
// 方向不能反：TDX 协议 start=0 返回最新一页（页内升序），start 递增拿更旧的页，
// 所以要把更旧的页 append 到前面（与原版 GetKlineUntil 的 append(resp.List, all...) 一致）。
// 个股与指数只有取数函数与市场前缀不同，都由 page 闭包吸收。
func klineAllPages(pageSize uint16, page func(start uint16) ([]*protocol.Kline, error)) ([]KlineItem, error) {
	var all []*protocol.Kline
	for start := uint16(0); ; start += pageSize {
		list, err := page(start)
		if err != nil {
			return nil, err
		}
		all = append(list, all...)
		if len(list) < int(pageSize) {
			if len(all) == 0 {
				// 与原实现一致：GetKlineAll/GetIndexKlineAll 原先用 make(len(all)) 建切片，
				// 0 条时是非 nil 的空切片（JSON []），不是 null。
				return []KlineItem{}, nil
			}
			return klineItems(all), nil
		}
	}
}

// GetIndexKlineAll 获取指数全部K线（自动分页）
// 分页方向与 tdx-master 原版 GetKlineUntil 一致：新页（更旧数据）前置，
// 保证返回全局升序（旧→新）。TDX 协议 start=0 返回最新800条（页内升序），
// start 递增拿更旧的页；用 append(resp.List, all...) 把更旧的页放前面，
// 最终 [最旧页...最新页] 全局升序。
func GetIndexKlineAll(code string, kt KlineType) ([]KlineItem, error) {
	p, err := GetPool()
	if err != nil {
		return nil, err
	}
	var items []KlineItem
	err = p.Do(func(c *inx.Client) error {
		got, e := klineAllPages(klinePageSize, func(start uint16) ([]*protocol.Kline, error) {
			resp, err := getIndexKlineFunc(c, kt, ensureIndexMarketPrefix(code), start, klinePageSize)
			if err != nil {
				return nil, fmt.Errorf("GetIndexKlineAll 失败: %w", err)
			}
			return resp.List, nil
		})
		items = got
		return e
	})
	return items, err
}

// GetIndexKline 获取指数 K 线数据
func GetIndexKline(code string, kt KlineType, start, count uint16) ([]KlineItem, error) {
	p, err := GetPool()
	if err != nil {
		return nil, err
	}
	var items []KlineItem
	err = p.Do(func(c *inx.Client) error {
		resp, e := getIndexKlineFunc(c, kt, ensureIndexMarketPrefix(code), start, count)
		if e != nil {
			return fmt.Errorf("GetIndexKline 失败: %w", e)
		}
		items = klineItems(resp.List)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return items, nil
}

// GetKlineAll 获取全部K线（全局升序 旧→新，与 tdx-master 原版一致）
func GetKlineAll(code string, kt KlineType) ([]KlineItem, error) {
	p, err := GetPool()
	if err != nil {
		return nil, err
	}
	var items []KlineItem
	err = p.Do(func(c *inx.Client) error {
		got, e := klineAllPages(klinePageSize, func(start uint16) ([]*protocol.Kline, error) {
			resp, err := getKlineFunc(c, kt, ensureMarketPrefix(code), start, klinePageSize)
			if err != nil {
				return nil, fmt.Errorf("GetKlineAll 失败: %w", err)
			}
			return resp.List, nil
		})
		items = got
		return e
	})
	return items, err
}
