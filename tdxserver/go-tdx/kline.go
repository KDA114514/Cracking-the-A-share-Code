package tdxsource

import (
	"fmt"
	"time"

	inx "github.com/stock-analysis/tdxlib"
	"github.com/stock-analysis/tdxlib/protocol"
)

type KlineType uint8

const (
	KlineMinute   KlineType = 0
	Kline5Minute  KlineType = 1
	Kline15Minute KlineType = 2
	Kline30Minute KlineType = 3
	Kline60Minute KlineType = 4
	KlineDay      KlineType = 5
	KlineWeek     KlineType = 6
	KlineMonth    KlineType = 7
	KlineQuarter  KlineType = 8
	KlineYear     KlineType = 9
)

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

const klinePageSize uint16 = 800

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
				return []KlineItem{}, nil
			}
			return klineItems(all), nil
		}
	}
}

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
