package local

import (
	"math"
	"testing"
)

// 仿射前复权：10送3派5 手工案例
//
// 事件 exday=20240601：每10股派5元(fenhong=5) + 每10股送3股(songzhuangu=3)
//   m = (10+3)/10 = 1.3,  c = 5/10 = 0.5
//   除权参考价 = (10 − 0.5)/1.3 = 7.307692…
// 日线：
//   2024-05-31 close=10（除权前最后一日）→ 前复权应 ≈ 7.31（等于除权参考价口径）
//   2024-06-03 close=8 （除权后最新日，锚定 A=1,B=0）→ 前复权 = 8 不变
func TestApplyQFQEventsAffine(t *testing.T) {
	events := []XrxdEvent{
		{Date: "20240601", Fenhong: 5, Songzhuangu: 3},
	}
	records := []DayRecord{
		{Date: "2024-05-29", Open: 9.8, High: 10.1, Low: 9.7, Close: 9.9},
		{Date: "2024-05-31", Open: 9.9, High: 10.2, Low: 9.8, Close: 10.0},
		{Date: "2024-06-03", Open: 7.5, High: 8.2, Low: 7.4, Close: 8.0},
	}

	got := ApplyQFQEvents(records, events)

	// 最新日锚定：不复权
	if got[2].Close != 8.0 {
		t.Fatalf("最新日应保持原价 8.0，得到 %v", got[2].Close)
	}
	// 除权前一日：(10 − 0.5)/1.3 = 7.3077 → round 7.31
	wantOld := math.Round((10.0-0.5)/1.3*100) / 100
	if math.Abs(got[1].Close-wantOld) > 1e-9 {
		t.Fatalf("除权前日 close 应为 %v，得到 %v", wantOld, got[1].Close)
	}
	if math.Abs(got[0].Close-math.Round((9.9-0.5)/1.3*100)/100) > 1e-9 {
		t.Fatalf("更早日 close 仿射结果不符: %v", got[0].Close)
	}
}

// 未来事件必须剔除：ex-day 晚于最新交易日时不施加，
// 否则整条历史会被尚未发生的分红平移（tdlib Factors 同款守卫）。
func TestApplyQFQEventsSkipsFutureEvents(t *testing.T) {
	events := []XrxdEvent{
		{Date: "20250101", Fenhong: 9}, // 未来分红（已公告未除权）
	}
	records := []DayRecord{
		{Date: "2024-12-30", Open: 5, High: 5, Low: 5, Close: 5},
		{Date: "2024-12-31", Open: 5, High: 5, Low: 5, Close: 5},
	}
	got := ApplyQFQEvents(records, events)
	for i, r := range got {
		if r.Close != 5.0 {
			t.Fatalf("未来事件不应影响历史复权，第 %d 日 close=%v", i, r.Close)
		}
	}
}

// 比例前复权：10送8 应与除权参考价一致，且**不取整到分**（保留全精度）。
// 实测背景：300613 于 2020-06-02 10送8，不复权造成 -46.02% 的假跌幅。
func TestApplyQFQProportionalShareSplit(t *testing.T) {
	events := []XrxdEvent{{Date: "20200602", Songzhuangu: 8}}
	records := []DayRecord{
		{Date: "2020-05-29", Close: 175.09},
		{Date: "2020-06-01", Close: 186.18},
		{Date: "2020-06-02", Close: 100.50},
	}
	got := ApplyQFQProportional(records, events)

	// 最新日锚定不变
	if got[2].Close != 100.50 {
		t.Fatalf("最新日应保持原价，得到 %v", got[2].Close)
	}
	// 除权前一日：186.18 / 1.8 = 103.4333…（不取整）
	want := 186.18 / 1.8
	if math.Abs(got[1].Close-want) > 1e-9 {
		t.Fatalf("除权前日 close 应为 %v，得到 %v", want, got[1].Close)
	}
	// 复权后相邻两日收益率应回到正常量级（不是 -46%）
	if r := got[2].Close/got[1].Close - 1; math.Abs(r) > 0.05 {
		t.Fatalf("复权后除权日收益率应正常（|r|<5%%），得到 %.4f", r)
	}
}

// 纯派息：分红率口径 (P−c)/P，不是绝对扣减。
func TestApplyQFQProportionalCashDividend(t *testing.T) {
	// 每 10 股派 3.21 元 → 每股 0.321
	events := []XrxdEvent{{Date: "20240718", Fenhong: 3.21}}
	records := []DayRecord{
		{Date: "2024-07-17", Close: 9.04},
		{Date: "2024-07-18", Close: 8.77},
	}
	got := ApplyQFQProportional(records, events)

	want := 9.04 * (9.04 - 0.321) / 9.04 // = 9.04 - 0.321
	if math.Abs(got[0].Close-want) > 1e-9 {
		t.Fatalf("派息日复权价应为 %v，得到 %v", want, got[0].Close)
	}
}

// 核心回归：**高分红长历史股不得被累计现金分红吃成负数或趋零**。
//
// 场景复刻 000429 粤高速A 的真实形态：股价长期在 5 元附近，连续多年每 10 股派 5 元
// （即每股 0.5 元）。仿射口径（ApplyQFQEvents）的累积 B = −0.5×11 ≈ −5.5，
// 会把最早的 5 元压成负数；比例口径逐年乘 (P−0.5)/P = 0.9，恒为正。
func TestApplyQFQProportionalNeverNegative(t *testing.T) {
	const years = 11
	events := make([]XrxdEvent, 0, years)
	records := make([]DayRecord, 0, years*2)
	for y := 0; y < years; y++ {
		yy := 2015 + y
		events = append(events, XrxdEvent{Date: itoa(yy) + "0601", Fenhong: 5})
		records = append(records,
			DayRecord{Date: itoa(yy) + "-05-31", Open: 5, High: 5, Low: 5, Close: 5},
			DayRecord{Date: itoa(yy) + "-06-03", Open: 5, High: 5, Low: 5, Close: 5},
		)
	}

	prop := ApplyQFQProportional(records, events)
	for i, r := range prop {
		if r.Close <= 0 {
			t.Fatalf("比例复权出现非正价格：第 %d 条 close=%v", i, r.Close)
		}
	}
	// 最早一日：5 * 0.9^11 ≈ 1.569
	want := 5 * math.Pow(0.9, years)
	if math.Abs(prop[0].Close-want) > 1e-9 {
		t.Fatalf("最早日复权价应为 %v，得到 %v", want, prop[0].Close)
	}

	// 对照：仿射口径在同场景下会掉到 0 附近甚至负数——这正是不能用它的原因
	aff := ApplyQFQEvents(records, events)
	if aff[0].Close > 0.5 {
		t.Logf("提示：仿射口径最早日 close=%v（本次未复现负价，但量级已远低于比例口径 %v）",
			aff[0].Close, prop[0].Close)
	}
}

// itoa 小工具：测试里避免引入 strconv 影响可读性。
func itoa(y int) string {
	s := ""
	if y == 0 {
		return "0"
	}
	for y > 0 {
		s = string(rune('0'+y%10)) + s
		y /= 10
	}
	return s
}
