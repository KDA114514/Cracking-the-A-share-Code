package tdxsource

import (
	"fmt"
	inx "github.com/stock-analysis/tdxlib"
	"github.com/stock-analysis/tdxlib/protocol"
	"log"
	"sync"
	"time"
)

var (
	gbbqMu   sync.Mutex
	gbbqInst *inx.Gbbq
)

func getGbbq() (*inx.Gbbq, error) {
	gbbqMu.Lock()
	defer gbbqMu.Unlock()
	if gbbqInst != nil {
		return gbbqInst, nil
	}
	var err error
	gbbqInst, err = inx.NewGbbq()
	if err != nil {
		gbbqInst = nil
	}
	return gbbqInst, err
}

type TurnoverItem struct {
	Code     string  `json:"code"`
	Turnover float64 `json:"turnover"`
	Volume   int64   `json:"volume"`
	HasData bool `json:"has_data"`
}

type VolumeUnit uint8

const (
	VolumeUnitUnknown VolumeUnit = iota
	VolumeShares
	VolumeLots
)

func volumeToShares(v int64, unit VolumeUnit) int64 {
	if unit == VolumeLots {
		return v * 100
	}
	return v
}

func GetTurnoverRates(code string, klines []KlineItem, unit VolumeUnit) (rates []float64, hasData []bool, err error) {
	if unit != VolumeShares && unit != VolumeLots {
		return nil, nil, fmt.Errorf("GetTurnoverRates(%s): 成交量单位未声明，必须显式传 VolumeShares 或 VolumeLots", code)
	}
	gb, err := getGbbq()
	if err != nil {
		return nil, nil, err
	}
	cleanCode := CleanCode(code)
	rates = make([]float64, len(klines))
	hasData = make([]bool, len(klines))
	for i, k := range klines {
		t, parseErr := parseKlineTime(k.Time)
		if parseErr != nil {
			continue
		}
		eq := gb.GetEquity(cleanCode, t)
		if eq == nil || eq.Float <= 0 {
			continue
		}
		volumeInShares := volumeToShares(k.Volume, unit)
		rates[i] = eq.Turnover(volumeInShares)
		hasData[i] = true
	}
	return rates, hasData, nil
}

func parseKlineTime(s string) (time.Time, error) {
	for _, layout := range []string{time.RFC3339, "2006-01-02", "20060102", "2006-01-02T15:04:05"} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("无法解析K线时间: %s", s)
}

func GetTurnover(code string) (*TurnoverItem, error) {
	gb, err := getGbbq()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	cleanCode := CleanCode(code)

	var volume int64 = 0
	p, poolErr := GetPool()
	if poolErr == nil {
		_ = p.Do(func(c *inx.Client) error {
			resp, e := c.GetKlineDay(ensureMarketPrefix(code), 0, 1)
			if e == nil && len(resp.List) > 0 {
				volume = resp.List[0].Volume * 100
			}
			return nil
		})
	}
	if volume <= 0 {
		log.Printf("[换手率] %s 无当日成交量（数据源未返回），返回无数据而非估算值", code)
		return &TurnoverItem{Code: code, HasData: false}, nil
	}
	turnover := gb.GetTurnover(cleanCode, now, volume)
	return &TurnoverItem{
		Code:     code,
		Turnover: turnover,
		Volume:   volume,
		HasData:  true,
	}, nil
}

func gbbqKlineItems(ks []*protocol.Kline) []KlineItem {
	items := make([]KlineItem, len(ks))
	for i, k := range ks {
		items[i] = KlineItem{
			Time:      k.Time.Format(time.RFC3339),
			Open:      k.Open.Float64(),
			High:      k.High.Float64(),
			Low:       k.Low.Float64(),
			Close:     k.Close.Float64(),
			LastClose: k.Last.Float64(),
			Volume:    k.Volume,
			Amount:    k.Amount.Float64(),
		}
	}
	return items
}

func GetQFQKlineDay(code string) ([]KlineItem, error) {
	gb, err := getGbbq()
	if err != nil {
		return nil, err
	}
	ks, err := gb.QFQKlineDay(CleanCode(code))
	if err != nil {
		return nil, fmt.Errorf("QFQKlineDay 失败: %w", err)
	}
	return gbbqKlineItems(ks), nil
}

func GetHFQKlineDay(code string) ([]KlineItem, error) {
	gb, err := getGbbq()
	if err != nil {
		return nil, err
	}
	ks, err := gb.HFQKlineDay(CleanCode(code))
	if err != nil {
		return nil, fmt.Errorf("HFQKlineDay 失败: %w", err)
	}
	return gbbqKlineItems(ks), nil
}
