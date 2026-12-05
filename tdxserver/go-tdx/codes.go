// 通达信股票代码管理（市场分类、代码映射）
package tdxsource

import (
	"fmt"

	inx "github.com/stock-analysis/tdxlib"
	"github.com/stock-analysis/tdxlib/protocol"
)

// CodeItem 股票代码条目
type CodeItem struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// GetCodes 获取指定交易所的全部股票代码（自动过滤指数，避免指数与股票撞码）
func GetCodes(exchange protocol.Exchange) ([]CodeItem, error) {
	p, err := GetPool()
	if err != nil {
		return nil, err
	}
	var items []CodeItem
	err = p.Do(func(c *inx.Client) error {
		resp, e := c.GetCodeAll(exchange)
		if e != nil {
			return fmt.Errorf("GetCodes 失败: %w", e)
		}
		for _, ci := range resp.List {
			// 过滤指数（如沪市 sh000001 上证指数与深市 sz000001 平安银行撞码），
			// 股票列表混入指数会导致搜索/分析出现同名异股错乱
			if protocol.IsIndex(exchange.String() + ci.Code) {
				continue
			}
			items = append(items, CodeItem{
				Code: ci.Code,
				Name: ci.Name,
			})
		}
		return nil
	})
	return items, err
}

// GetAllCodes 获取沪深两市全部股票代码
func GetAllCodes() ([]CodeItem, error) {
	sz, err := GetCodes(protocol.ExchangeSZ)
	if err != nil {
		return nil, fmt.Errorf("获取深圳代码失败: %w", err)
	}
	sh, err := GetCodes(protocol.ExchangeSH)
	if err != nil {
		return nil, fmt.Errorf("获取上海代码失败: %w", err)
	}
	return append(sz, sh...), nil
}
