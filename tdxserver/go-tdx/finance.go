// 财务信息封装 — 流通股本/总股本/行业/地域/财务指标（TypeFinance 协议）
package tdxsource

import (
	"fmt"
	inx "github.com/stock-analysis/tdxlib"
	"github.com/stock-analysis/tdxlib/protocol"
)

// FinanceItem 个股财务/基本面信息
type FinanceItem struct {
	Code               string  `json:"code"`
	Name               string  `json:"name,omitempty"`
	LiuTongGuBen       float64 `json:"流通股本"` // 流通股本(股)
	Province           uint16  `json:"地域码"`
	Industry           uint16  `json:"行业码"`
	UpdatedDate        string  `json:"更新日期"` // YYYYMMDD
	IPODate            string  `json:"上市日期"` // YYYYMMDD
	ZongGuBen          float64 `json:"总股本"`  // 总股本(股)
	ZongZiChan         float64 `json:"总资产"`  // 总资产(元)
	LiuDongZiChan      float64 `json:"流动资产"` // 流动资产(元)
	GuDingZiChan       float64 `json:"固定资产"` // 固定资产(元)
	WuXingZiChan       float64 `json:"无形资产"` // 无形资产(元)
	GuDongRenShu       float64 `json:"股东户数"`
	LiuDongFuZhai      float64 `json:"流动负债"`  // 流动负债(元)
	ChangQiFuZhai      float64 `json:"长期负债"`  // 长期负债(元)
	ZiBenGongJiJin     float64 `json:"资本公积金"` // 资本公积金(元)
	JingZiChan         float64 `json:"净资产"`   // 净资产(元)
	ZhuYingShouRu      float64 `json:"主营收入"`  // 主营收入(元)
	ZhuYingLiRun       float64 `json:"主营利润"`  // 主营利润(元)
	YingYeLiRun        float64 `json:"营业利润"`  // 营业利润(元)
	TouZiShouYi        float64 `json:"投资收益"`  // 投资收益(元)
	JingYingXianJinLiu float64 `json:"经营现金流"` // 经营现金流(元)
	LiRunZongHe        float64 `json:"利润总额"`  // 利润总额(元)
	JingLiRun          float64 `json:"净利润"`   // 净利润(元)
	WeiFenLiRun        float64 `json:"未分配利润"` // 未分配利润(元)
}

// GetFinance 获取单只股票财务信息
// code: 6 位股票代码（自动识别市场前缀）
func GetFinance(code string) (*FinanceItem, error) {
	p, err := GetPool()
	if err != nil {
		return nil, err
	}
	var item *FinanceItem
	err = p.Do(func(c *inx.Client) error {
		market := codeToMarket(code)
		raw, e := c.GetFinanceInfo(market, code)
		if e != nil {
			return fmt.Errorf("GetFinance 失败: %w", e)
		}
		item = toFinanceItem(raw)
		return nil
	})
	return item, err
}

// BatchGetFinance 批量获取财务信息
func BatchGetFinance(codes []string) ([]*FinanceItem, error) {
	p, err := GetPool()
	if err != nil {
		return nil, err
	}
	items := make([]*FinanceItem, 0, len(codes))
	var muMutex = &errMutex{}
	err = p.Do(func(c *inx.Client) error {
		for _, code := range codes {
			market := codeToMarket(code)
			raw, e := c.GetFinanceInfo(market, code)
			if e != nil {
				muMutex.addErr(fmt.Errorf("GetFinance %s 失败: %w", code, e))
				continue
			}
			items = append(items, toFinanceItem(raw))
		}
		return muMutex.err()
	})
	return items, err
}

// codeToMarket 将股票代码转为 Exchange（0深 1沪 2京）。
func codeToMarket(code string) protocol.Exchange {
	switch MarketOf(CleanCode(code)) {
	case "SH":
		return protocol.ExchangeSH
	case "BJ":
		return protocol.ExchangeBJ
	}
	return protocol.ExchangeSZ // 深市 + 段位表不认识的码（与原行为一致）
}

func toFinanceItem(raw *protocol.FinanceInfo) *FinanceItem {
	updateStr := fmt.Sprintf("%08d", raw.UpdatedDate)
	ipoStr := fmt.Sprintf("%08d", raw.IPODate)
	if raw.UpdatedDate == 0 {
		updateStr = ""
	}
	if raw.IPODate == 0 {
		ipoStr = ""
	}
	return &FinanceItem{
		Code:               raw.Code,
		LiuTongGuBen:       raw.LiuTongGuBen,
		Province:           raw.Province,
		Industry:           raw.Industry,
		UpdatedDate:        updateStr,
		IPODate:            ipoStr,
		ZongGuBen:          raw.ZongGuBen,
		ZongZiChan:         raw.ZongZiChan,
		LiuDongZiChan:      raw.LiuDongZiChan,
		GuDingZiChan:       raw.GuDingZiChan,
		WuXingZiChan:       raw.WuXingZiChan,
		GuDongRenShu:       raw.GuDongRenShu,
		LiuDongFuZhai:      raw.LiuDongFuZhai,
		ChangQiFuZhai:      raw.ChangQiFuZhai,
		ZiBenGongJiJin:     raw.ZiBenGongJiJin,
		JingZiChan:         raw.JingZiChan,
		ZhuYingShouRu:      raw.ZhuYingShouRu,
		ZhuYingLiRun:       raw.ZhuYingLiRun,
		YingYeLiRun:        raw.YingYeLiRun,
		TouZiShouYi:        raw.TouZiShouYi,
		JingYingXianJinLiu: raw.JingYingXianJinLiu,
		LiRunZongHe:        raw.LiRunZongHe,
		JingLiRun:          raw.JingLiRun,
		WeiFenLiRun:        raw.WeiFenLiRun,
	}
}

// errMutex 简易错误收集器
type errMutex struct {
	errs []error
}

func (e *errMutex) addErr(err error) {
	e.errs = append(e.errs, err)
}

func (e *errMutex) err() error {
	if len(e.errs) == 0 {
		return nil
	}
	return fmt.Errorf("共 %d 个错误，首个: %w", len(e.errs), e.errs[0])
}
