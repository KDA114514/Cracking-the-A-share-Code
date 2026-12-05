// 通达信集合竞价数据处理
package tdxsource

import (
	"fmt"

	inx "github.com/stock-analysis/tdxlib"
)

// CallAuctionItem 集合竞价数据点
type CallAuctionItem struct {
	Time      string  `json:"time"`
	Price     float64 `json:"price"`
	Match     int64   `json:"match"`
	Unmatched int64   `json:"unmatched"`
	Flag      int8    `json:"flag"`
}

// GetCallAuction 获取集合竞价数据
func GetCallAuction(code string) ([]CallAuctionItem, error) {
	p, err := GetPool()
	if err != nil {
		return nil, err
	}
	var items []CallAuctionItem
	err = p.Do(func(c *inx.Client) error {
		resp, e := c.GetCallAuction(ensureMarketPrefix(code))
		if e != nil {
			return fmt.Errorf("GetCallAuction 失败: %w", e)
		}
		for _, ca := range resp.List {
			items = append(items, CallAuctionItem{
				Time:      ca.Time.Format("15:04:05"),
				Price:     ca.Price.Float64(),
				Match:     ca.Match,
				Unmatched: ca.Unmatched,
				Flag:      ca.Flag,
			})
		}
		return nil
	})
	return items, err
}
