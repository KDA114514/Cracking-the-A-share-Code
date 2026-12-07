// 通达信分钟线数据获取
package tdxsource

import (
	"fmt"
	"time"

	inx "github.com/stock-analysis/tdxlib"
)

// MinuteItem 分时数据点
type MinuteItem struct {
	Time   string  `json:"time"`
	Price  float64 `json:"price"`
	Volume int     `json:"volume"`
}

// GetMinute 获取分时数据，date 格式 YYYYMMDD，为空则取当天
func GetMinute(code, date string) ([]MinuteItem, error) {
	p, err := GetPool()
	if err != nil {
		return nil, err
	}
	if date == "" {
		date = time.Now().Format("20060102")
	}
	var items []MinuteItem
	err = p.Do(func(c *inx.Client) error {
		resp, e := c.GetHistoryMinute(date, ensureMarketPrefix(code))
		if e != nil {
			return fmt.Errorf("GetHistoryMinute 失败: %w", e)
		}
		for _, m := range resp.List {
			items = append(items, MinuteItem{
				Time:   m.Time,
				Price:  m.Price.Float64(),
				Volume: m.Number,
			})
		}
		return nil
	})
	return items, err
}
