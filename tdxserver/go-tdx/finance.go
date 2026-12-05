package tdxsource

import (
	"fmt"
	inx "github.com/stock-analysis/tdxlib"
	"github.com/stock-analysis/tdxlib/protocol"
)

type FinanceItem struct {
	Code               string  `json:"code"`
	Name               string  `json:"name,omitempty"`
	LiuTongGuBen       float64 `json:"流通股本"`
	Province           uint16  `json:"地域码"`
	Industry           uint16  `json:"行业码"`
	UpdatedDate        string  `json:"更新日期"`
	IPODate            string  `json:"上市日期"`
	ZongGuBen          float64 `json:"总股本"`
	ZongZiChan         float64 `json:"总资产"`
	LiuDongZiChan      float64 `json:"流动资产"`
	GuDingZiChan       float64 `json:"固定资产"`
	WuXingZiChan       float64 `json:"无形资产"`
	GuDongRenShu       float64 `json:"股东户数"`
	LiuDongFuZhai      float64 `json:"流动负债"`
	ChangQiFuZhai      float64 `json:"长期负债"`
	ZiBenGongJiJin     float64 `json:"资本公积金"`
	JingZiChan         float64 `json:"净资产"`
	ZhuYingShouRu      float64 `json:"主营收入"`
	ZhuYingLiRun       float64 `json:"主营利润"`
	YingYeLiRun        float64 `json:"营业利润"`
	TouZiShouYi        float64 `json:"投资收益"`
	JingYingXianJinLiu float64 `json:"经营现金流"`
	LiRunZongHe        float64 `json:"利润总额"`
	JingLiRun          float64 `json:"净利润"`
	WeiFenLiRun        float64 `json:"未分配利润"`
}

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

func codeToMarket(code string) protocol.Exchange {
	switch MarketOf(CleanCode(code)) {
	case "SH":
		return protocol.ExchangeSH
	case "BJ":
		return protocol.ExchangeBJ
	}
	return protocol.ExchangeSZ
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
