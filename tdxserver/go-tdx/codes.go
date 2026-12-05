package tdxsource

import (
	"fmt"

	inx "github.com/stock-analysis/tdxlib"
	"github.com/stock-analysis/tdxlib/protocol"
)

type CodeItem struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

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
