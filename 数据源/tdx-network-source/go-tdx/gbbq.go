// 通达信复权因子处理
package tdxsource

import (
	"fmt"

	inx "github.com/stock-analysis/tdxlib"
)

// GbbqItem 股本变迁（除权除息）数据点
type GbbqItem struct {
	Code     string  `json:"code"`
	Date     string  `json:"date"`
	Category int     `json:"category"`
	C1       float64 `json:"c1"`
	C2       float64 `json:"c2"`
	C3       float64 `json:"c3"`
	C4       float64 `json:"c4"`
}

// GetGbbq 获取指定股票的股本变迁数据
func GetGbbq(code string) ([]GbbqItem, error) {
	p, err := GetPool()
	if err != nil {
		return nil, err
	}
	var items []GbbqItem
	err = p.Do(func(c *inx.Client) error {
		resp, e := c.GetGbbq(ensureMarketPrefix(code))
		if e != nil {
			return fmt.Errorf("GetGbbq 失败: %w", e)
		}
		for _, g := range resp.List {
			items = append(items, GbbqItem{
				Code:     code,
				Date:     g.Time.Format("20060102"),
				Category: g.Category,
				C1:       g.C1,
				C2:       g.C2,
				C3:       g.C3,
				C4:       g.C4,
			})
		}
		return nil
	})
	return items, err
}

// GetGbbqAll 获取全量股本变迁数据（按股票代码分组）
func GetGbbqAll() (map[string][]GbbqItem, error) {
	p, err := GetPool()
	if err != nil {
		return nil, err
	}
	result := make(map[string][]GbbqItem)
	err = p.Do(func(c *inx.Client) error {
		resp, e := c.GetGbbqAll()
		if e != nil {
			return fmt.Errorf("GetGbbqAll 失败: %w", e)
		}
		for code, list := range resp {
			var items []GbbqItem
			for _, g := range list {
				items = append(items, GbbqItem{
					Code:     code,
					Date:     g.Time.Format("20060102"),
					Category: g.Category,
					C1:       g.C1,
					C2:       g.C2,
					C3:       g.C3,
					C4:       g.C4,
				})
			}
			result[code] = items
		}
		return nil
	})
	return result, err
}
