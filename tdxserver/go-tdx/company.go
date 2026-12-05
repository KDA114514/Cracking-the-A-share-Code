// F10 公司信息 — GetCompanyCategory + GetCompanyContent 协议
package tdxsource

import (
	"fmt"
	inx "github.com/stock-analysis/tdxlib"
	"github.com/stock-analysis/tdxlib/protocol"
)

// CompanyCategory F10 分类条目
type CompanyCategory struct {
	Name     string `json:"name"`
	Filename string `json:"filename"`
	Start    uint32 `json:"start"`
	Length   uint32 `json:"length"`
}

// GetCompanyCategories 获取 F10 公司信息分类目录
// code: 6位股票代码, exchange: 0=深 1=沪 2=京
func GetCompanyCategories(code string, exchange uint8) ([]CompanyCategory, error) {
	p, err := GetPool()
	if err != nil {
		return nil, err
	}
	var items []CompanyCategory
	err = p.Do(func(c *inx.Client) error {
		resp, e := c.GetCompanyCategory(protocol.Exchange(exchange), CleanCode(code))
		if e != nil {
			return fmt.Errorf("GetCompanyCategory 失败: %w", e)
		}
		for _, cat := range resp {
			items = append(items, CompanyCategory{
				Name:     cat.Name,
				Filename: cat.Filename,
				Start:    cat.Start,
				Length:   cat.Length,
			})
		}
		return nil
	})
	return items, err
}

// GetCompanyContent 获取 F10 公司信息指定分类的内容（GBK 文本）
func GetCompanyContent(code string, exchange uint8, filename string, start, length uint32) (string, error) {
	p, err := GetPool()
	if err != nil {
		return "", err
	}
	var content string
	err = p.Do(func(c *inx.Client) error {
		resp, e := c.GetCompanyContent(protocol.Exchange(exchange), CleanCode(code), filename, start, length)
		if e != nil {
			return fmt.Errorf("GetCompanyContent 失败: %w", e)
		}
		content = resp
		return nil
	})
	return content, err
}

// DetectExByCode 根据代码判断交易所: 0=深 1=沪 2=京
func DetectExByCode(code string) uint8 {
	switch MarketOf(CleanCode(code)) {
	case "SH":
		return 1
	case "BJ":
		return 2
	}
	return 0 // 深市 + 段位表不认识的码（与原行为一致）
}
