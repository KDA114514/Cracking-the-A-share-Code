// Gbbq 高级操作 — 前复权/后复权/换手率
// 使用独立的 Gbbq 客户端连接（区别于连接池）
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
		gbbqInst = nil // 失败时重置，下次自动重试
	}
	return gbbqInst, err
}

// TurnoverItem 换手率计算结果
type TurnoverItem struct {
	Code     string  `json:"code"`
	Turnover float64 `json:"turnover"` // 换手率(%)；HasData=false 时无意义
	Volume   int64   `json:"volume"`   // 成交量(股)
	// HasData 为 false 表示「拿不到当日成交量，无法计算换手率」。
	//
	// 调用方必须用它区分「0% 换手率」与「没有数据」—— 不要用 Turnover==0 判断，
	// 真的可能有几乎没成交的股票，那时 0 是真实值。
	HasData bool `json:"has_data"`
}

// VolumeUnit 声明调用方传入的 K 线成交量单位（2026-12-02 审计 Q1）。
//
// 同一个 `KlineItem.Volume` 在两处数据源里单位不同：本地 parquet（`data/stock_daily`，
// `amount/(close*volume)≈1`）是**股**；通达信协议 / Gbbq 复权序列（`GetQFQKlineDay`）
// 是**手**。旧实现硬编码「Volume 是手」×100，于是本地那一侧换手率放大 100 倍
// ——「日均换手 > 8%」恒真，妖股分类系统性误判。单位必须由调用方显式声明，
// 不能再靠注释约定。
type VolumeUnit uint8

const (
	// VolumeUnitUnknown 未声明单位：GetTurnoverRates 直接报错。
	// 特意让零值非法 —— 漏传参数时**报错**而不是静默按「股」算，
	// 否则又是一条「不抛错、数字悄悄错」的路（2026-12-02 审核建议）。
	VolumeUnitUnknown VolumeUnit = iota
	// VolumeShares 股（本地 parquet 日线，`localkline.ReadDaily` 的口径）
	VolumeShares
	// VolumeLots 手（通达信协议日线与 Gbbq 前/后复权序列的原始单位，×100 = 股）
	VolumeLots
)

// volumeToShares 把调用方声明的成交量单位换算成股（纯函数，便于单测）。
func volumeToShares(v int64, unit VolumeUnit) int64 {
	if unit == VolumeLots {
		return v * 100
	}
	return v
}

// GetTurnoverRates 批量计算历史换手率（使用TDX Gbbq的流通股本数据）
// 对每根K线，使用当日的流通股本计算换手率，比统一用最新流通股本更准确
//
// unit 必须与 klines 的 Volume 来源一致（见 `VolumeUnit`）：本地 parquet 传
// `VolumeShares`，`GetQFQKlineDay` 系列传 `VolumeLots`。传错不会报错，只会把换手率
// 放大/缩小 100 倍 —— 这是本函数最容易踩的坑，所以做成必填参数。
//
// 返回 (日换手率%, 每根K线是否有数据, error)。hasData[i]==false 表示那天拿不到
// 当日流通股本（gbbq 无记录或日期解析失败），此时 rates[i] 为 0 但**不代表
// 「换手率 0%」**。调用方求均值必须按 hasData 过滤：把缺失日当 0 计入分母会
// 低估均值，进而让「3日均 / 前5日均」的比值虚高，造成换手率异动误报。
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

// parseKlineTime 兼容解析 K 线日期
// 上游构造 KlineItem 时日期格式不统一：网络返回 RFC3339("2026-07-30T00:00:00+08:00")，
// 本地 parquet 可能是 "YYYY-MM-DD" 或 "YYYYMMDD"，统一在此兼容
func parseKlineTime(s string) (time.Time, error) {
	for _, layout := range []string{time.RFC3339, "2006-01-02", "20060102", "2006-01-02T15:04:05"} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("无法解析K线时间: %s", s)
}

// GetTurnover 获取个股当前换手率（唯一口径 = 当日成交量 ÷ 当日流通股本 × 100）
//
// 换手率在本项目里只有这一种算法（底层 Equity.Turnover）。
// 唯一例外是 scan/classifier_demon.go 的兜底估算（原生数据缺失时用**最新**流通股本近似，
// 那里有显式注释与日志），它不得用于对外展示的换手率。
//
// 取不到当日成交量时返回 HasData=false，**不估算**。
func GetTurnover(code string) (*TurnoverItem, error) {
	gb, err := getGbbq()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	// 取6位纯代码（Gbbq 内部会加前缀）
	cleanCode := CleanCode(code)

	// 从池中获取当日K线取成交量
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
		// 拿不到当日成交量，就没有换手率可言。
		//
		// 历史实现在这里用「流通股本 × 1%」冒充成交量顶上：代进 Turnover 正好抵消，
		// 换手率恒等于 1.00% —— 一个看起来完全正常、查不出来、还会静默影响阈值判断的假数字。
		// 按「原始数据原则」：没有就是没有，返回 HasData=false，由调用方决定怎么展示。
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

// gbbqKlineItems 复权日 K → KlineItem。
//
// 与 kline.go 的 klineItems 的差别是**没有 UpCount/DownCount**：复权日线不带涨跌家数，
// 这两个字段保持零值（原实现同样没填）。两者不能合并 —— 合并就得给 KlineItem 加
// 「是否复权」的开关，而零值本身就是正确语义。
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

// GetQFQKlineDay 获取前复权日K线（全量历史）
func GetQFQKlineDay(code string) ([]KlineItem, error) {
	gb, err := getGbbq()
	if err != nil {
		return nil, err
	}
	// Gbbq 内部自己加前缀，传6位纯代码
	ks, err := gb.QFQKlineDay(CleanCode(code))
	if err != nil {
		return nil, fmt.Errorf("QFQKlineDay 失败: %w", err)
	}
	return gbbqKlineItems(ks), nil
}

// GetHFQKlineDay 获取后复权日K线（全量历史）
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
