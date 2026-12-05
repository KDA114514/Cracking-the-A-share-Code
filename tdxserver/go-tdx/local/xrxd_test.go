package local

import (
	"math"
	"testing"
)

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

	if got[2].Close != 8.0 {
		t.Fatalf("最新日应保持原价 8.0，得到 %v", got[2].Close)
	}
	wantOld := math.Round((10.0-0.5)/1.3*100) / 100
	if math.Abs(got[1].Close-wantOld) > 1e-9 {
		t.Fatalf("除权前日 close 应为 %v，得到 %v", wantOld, got[1].Close)
	}
	if math.Abs(got[0].Close-math.Round((9.9-0.5)/1.3*100)/100) > 1e-9 {
		t.Fatalf("更早日 close 仿射结果不符: %v", got[0].Close)
	}
}

func TestApplyQFQEventsSkipsFutureEvents(t *testing.T) {
	events := []XrxdEvent{
		{Date: "20250101", Fenhong: 9},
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

func TestApplyQFQProportionalShareSplit(t *testing.T) {
	events := []XrxdEvent{{Date: "20200602", Songzhuangu: 8}}
	records := []DayRecord{
		{Date: "2020-05-29", Close: 175.09},
		{Date: "2020-06-01", Close: 186.18},
		{Date: "2020-06-02", Close: 100.50},
	}
	got := ApplyQFQProportional(records, events)

	if got[2].Close != 100.50 {
		t.Fatalf("最新日应保持原价，得到 %v", got[2].Close)
	}
	want := 186.18 / 1.8
	if math.Abs(got[1].Close-want) > 1e-9 {
		t.Fatalf("除权前日 close 应为 %v，得到 %v", want, got[1].Close)
	}
	if r := got[2].Close/got[1].Close - 1; math.Abs(r) > 0.05 {
		t.Fatalf("复权后除权日收益率应正常（|r|<5%%），得到 %.4f", r)
	}
}

func TestApplyQFQProportionalCashDividend(t *testing.T) {
	events := []XrxdEvent{{Date: "20240718", Fenhong: 3.21}}
	records := []DayRecord{
		{Date: "2024-07-17", Close: 9.04},
		{Date: "2024-07-18", Close: 8.77},
	}
	got := ApplyQFQProportional(records, events)

	want := 9.04 * (9.04 - 0.321) / 9.04
	if math.Abs(got[0].Close-want) > 1e-9 {
		t.Fatalf("派息日复权价应为 %v，得到 %v", want, got[0].Close)
	}
}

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
	want := 5 * math.Pow(0.9, years)
	if math.Abs(prop[0].Close-want) > 1e-9 {
		t.Fatalf("最早日复权价应为 %v，得到 %v", want, prop[0].Close)
	}

	aff := ApplyQFQEvents(records, events)
	if aff[0].Close > 0.5 {
		t.Logf("提示：仿射口径最早日 close=%v（本次未复现负价，但量级已远低于比例口径 %v）",
			aff[0].Close, prop[0].Close)
	}
}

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
