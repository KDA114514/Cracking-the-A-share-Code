// XDXR 除权除息事件（网络四元组）与仿射复权。
//
// 数据来源：data/finance/gbbq.parquet（go-backend/common/gbbqstore 从 TDX 网络
// GetGbbqAll 物化的 category=1「除权除息」原始四元组，随项目目录同步，
// 两台机器共享一份，不再依赖通达信安装目录里的 gbbq.dat）。
// 本包只保留事件类型与复权算法；parquet 读写由消费方（common/gbbqstore）负责。
//
// 复权模型与 tdxlib protocol.PreKlines.Factors 一致（仿射变换，通达信桌面端
// 逐分对齐口径）：price_adj = A*price_raw + B，而非简化比例缩放——
//   - A 由送转/配股累积（m=(10+送转+配股)/10）
//   - B 由现金分红累积并随后续送配缩放（c=(分红−配股×配股价)/10）
//
// 简化比例法（adjust.go CalculateAdjustFactor）在有现金分红时会系统性偏离
// 通达信，故本地 .day 复权统一升级为仿射口径。
//
// 【前复权三套实现的分工 —— 2026-11-23 复审整理，禁止再新增第四套】
//
//	函数 / 位置                     数据源                  算法                    消费方 / 要求
//	ApplyQFQEvents（本文件）        项目 gbbq.parquet 事件  仿射 A*p+B、取整到分     展示：/tdx/kline/qfq，
//	                                                        与通达信桌面端逐分对齐   必须跟客户端对上
//	ApplyQFQProportional（本文件）  项目 gbbq.parquet 事件  连乘比例、不取整         计算：ML 特征 / 回测，
//	                                                        高分红长历史股不会变负   要的是收益率可比
//	ApplyQFQ（adjust.go）           通达信文本 gbbq.dat     因子连乘（简化比例）     仅 gbbq.parquet 缺失时
//	                                                        现金分红时系统性偏离     降级；**红线保留能力**
//
// 三者对同一只高分红股会给出**不同的复权价**，这是刻意设计（用途本就不同：
// 展示要跟通达信一致、计算要保证收益率不被仿射取整放大）。但任何**降级切换**
// 都必须在日志里留痕 —— 静默换口径会让 ML 特征不可复现（2026-11-23 复审）。
package local

import (
	"math"
	"sort"
	"strings"
)

// XrxdEvent 单条除权除息事件（网络 category=1 四元组原值，无损存储）。
type XrxdEvent struct {
	Date        string  // YYYYMMDD（ex-day 除权除息日）
	Fenhong     float64 // 分红（每 10 股派 n 元）
	Peigujia    float64 // 配股价
	Songzhuangu float64 // 送转股（每 10 股送转 n 股）
	Peigu       float64 // 配股（每 10 股配 n 股）
}

// mc 单事件的仿射系数：m=(10+送转+配股)/10，c=(分红−配股×配股价)/10。
// 除权参考价 P_adj = (P − c) / m（与 tdxlib XRXD.Pre 等价）。
func (e XrxdEvent) mc() (m, c float64) {
	m = (10 + e.Songzhuangu + e.Peigu) / 10
	c = (e.Fenhong - e.Peigu*e.Peigujia) / 10
	if m == 0 {
		m = 1
	}
	return
}

// ApplyQFQEvents 对不复权日线应用仿射前复权（锚定最新交易日 A=1,B=0）。
//
// 关键口径（与 tdxlib protocol.Factors 一致）：
//   - 丢弃 ex-day 严格晚于最新交易日的事件（已公告未生效的分红不得平移历史）
//   - 事件按【日期位置】施加而非依赖 ex-day 命中交易日，停牌缺口内的事件不丢失
//   - 价格 = round_half_up(A*raw + B)，四舍五入到分（通达信用逢五进一）
func ApplyQFQEvents(records []DayRecord, events []XrxdEvent) []DayRecord {
	if len(records) == 0 || len(events) == 0 {
		return records
	}

	type ev struct {
		dateCompact string // YYYYMMDD
		m, c        float64
	}
	evs := make([]ev, 0, len(events))
	for _, e := range events {
		m, c := e.mc()
		evs = append(evs, ev{dateCompact: e.Date, m: m, c: c})
	}
	sort.Slice(evs, func(i, j int) bool { return evs[i].dateCompact < evs[j].dateCompact })

	latest := compactDate(records[len(records)-1].Date) // 假设 records 按日期升序
	// 丢弃未来事件（已公告未生效）
	drop := 0
	for drop < len(evs) && evs[drop].dateCompact > latest {
		drop++
	}
	evs = evs[drop:]
	if len(evs) == 0 {
		return records
	}

	out := make([]DayRecord, len(records))
	a, b := 1.0, 0.0
	ei := len(evs) - 1
	for i := len(records) - 1; i >= 0; i-- {
		rec := records[i]
		cur := compactDate(rec.Date)
		for ei >= 0 && evs[ei].dateCompact > cur { // ex-day 严格晚于当前交易日
			em, ec := evs[ei].m, evs[ei].c
			a = a / em
			b = b - a*ec
			ei--
		}
		out[i] = DayRecord{
			Date:   rec.Date,
			Open:   roundHalfUp2(a*rec.Open + b),
			High:   roundHalfUp2(a*rec.High + b),
			Low:    roundHalfUp2(a*rec.Low + b),
			Close:  roundHalfUp2(a*rec.Close + b),
			Volume: rec.Volume,
			Amount: rec.Amount,
		}
	}
	return out
}

// roundHalfUp2 四舍五入（逢五进一，通达信口径）到 2 位小数。
func roundHalfUp2(v float64) float64 {
	return math.Round(v*100) / 100
}

// ApplyQFQProportional 按「除权日实际价格」连乘比例的前复权（数值计算用）。
//
// 与 ApplyQFQEvents（仿射 A*price+B）的差别在现金分红项的处理：
//
//	ratio_i = (P_ex前一交易日 - c_i) / (P_ex前一交易日 * m_i)
//
// 用**分红率**而非绝对分红额，从最新交易日往回连乘缩放。因而：
//   - 复权价恒 > 0（只要 c < P），不会像仿射模型那样被累计现金分红吃成负数
//   - 高分红长历史股不会趋零：实测 000429 仿射口径 2015 年价被压到 0.01 元、
//     000830 与 600183 更出现 -0.05 / -0.02 的负价；本函数为 1.5 元量级
//   - 不做四舍五入到分，保留 double 全精度（复权价可能只有几分钱，取整会让
//     收益率放大成几百个百分点）
//
// 适用面：ML 数据集、回测等需要**数值正确**的场景。
// 前端 K 线展示仍走 ApplyQFQEvents —— 那是与通达信桌面端逐分对齐的显示口径。
func ApplyQFQProportional(records []DayRecord, events []XrxdEvent) []DayRecord {
	if len(records) == 0 || len(events) == 0 {
		return records
	}

	type ev struct {
		dateCompact string
		m, c        float64
	}
	evs := make([]ev, 0, len(events))
	for _, e := range events {
		m, c := e.mc()
		evs = append(evs, ev{dateCompact: e.Date, m: m, c: c})
	}
	sort.Slice(evs, func(i, j int) bool { return evs[i].dateCompact < evs[j].dateCompact })

	latest := compactDate(records[len(records)-1].Date) // 假设 records 按日期升序
	drop := 0
	for drop < len(evs) && evs[drop].dateCompact > latest {
		drop++
	}
	evs = evs[drop:]
	if len(evs) == 0 {
		return records
	}

	out := make([]DayRecord, len(records))
	factor := 1.0
	ei := len(evs) - 1
	for i := len(records) - 1; i >= 0; i-- {
		rec := records[i]
		cur := compactDate(rec.Date)
		// ex-day 严格晚于当前交易日 ⇒ 该事件作用在当前及更早的价格上。
		// 此刻 rec 正是 ex-day 之前最后一个有记录的交易日（停牌缺口自动跳过），
		// 用它作为 P_ex前一交易日 计算分红率。
		for ei >= 0 && evs[ei].dateCompact > cur {
			m, c := evs[ei].m, evs[ei].c
			prev := rec.Close
			var ratio float64
			if prev > 0 && prev > c {
				ratio = (prev - c) / (prev * m)
			} else {
				ratio = 1 / m // 价格缺失/异常时退化为纯送转比例
			}
			factor *= ratio
			ei--
		}
		out[i] = DayRecord{
			Date:   rec.Date,
			Open:   rec.Open * factor,
			High:   rec.High * factor,
			Low:    rec.Low * factor,
			Close:  rec.Close * factor,
			Volume: rec.Volume,
			Amount: rec.Amount,
		}
	}
	return out
}

// compactDate "YYYY-MM-DD"/"YYYYMMDD" 统一为 YYYYMMDD 紧凑格式。
func compactDate(d string) string {
	if len(d) == 10 && strings.Contains(d, "-") {
		return d[:4] + d[5:7] + d[8:10]
	}
	return d
}
