package tdxsource

import (
	"testing"
	"time"

	"github.com/stock-analysis/tdxlib/protocol"
)

func fakeTrades(hhmmss ...string) protocol.Trades {
	out := make(protocol.Trades, 0, len(hhmmss))
	for _, s := range hhmmss {
		tm, err := time.Parse("15:04:05", s)
		if err != nil {
			panic(err)
		}
		out = append(out, &protocol.Trade{Time: tm, Volume: 1})
	}
	return out
}

func TestTradeAllPagesGlobalAscending(t *testing.T) {
	const size = 2
	pages := map[uint16]protocol.Trades{
		0: fakeTrades("09:33:00", "09:34:00"),
		2: fakeTrades("09:31:00", "09:32:00"),
		4: nil,
	}
	got, err := tradeAllPages(size, func(start uint16) (protocol.Trades, error) {
		return pages[start], nil
	})
	if err != nil {
		t.Fatalf("意外错误: %v", err)
	}
	want := []string{"09:31:00", "09:32:00", "09:33:00", "09:34:00"}
	if len(got) != len(want) {
		t.Fatalf("条数不对：got %d, want %d（%v）", len(got), len(want), times(got))
	}
	for i := range want {
		if got[i].Time != want[i] {
			t.Fatalf("第 %d 条时间不对：got %s, want %s（全部 %v）", i, got[i].Time, want[i], times(got))
		}
	}
}

func TestTradeAllPagesSingleShortPage(t *testing.T) {
	const size = 1800
	got, err := tradeAllPages(size, func(start uint16) (protocol.Trades, error) {
		if start != 0 {
			t.Fatalf("不足一页时不该请求第 2 页（start=%d）", start)
		}
		return fakeTrades("14:59:00", "15:00:00"), nil
	})
	if err != nil {
		t.Fatalf("意外错误: %v", err)
	}
	if len(got) != 2 || got[0].Time != "14:59:00" || got[1].Time != "15:00:00" {
		t.Fatalf("顺序不对：%v", times(got))
	}
}

func TestTradeAllPagesEmptyKeepsNil(t *testing.T) {
	got, err := tradeAllPages(1800, func(uint16) (protocol.Trades, error) { return nil, nil })
	if err != nil {
		t.Fatalf("意外错误: %v", err)
	}
	if got != nil {
		t.Fatalf("空结果应为 nil，实际 %#v", got)
	}
}

func TestTradeAllPagesErrorDropsPartial(t *testing.T) {
	wantErr := errFakeForTest{}
	got, err := tradeAllPages(2, func(start uint16) (protocol.Trades, error) {
		if start == 2 {
			return nil, wantErr
		}
		return fakeTrades("09:31:00", "09:32:00"), nil
	})
	if err == nil {
		t.Fatal("应把错误冒泡")
	}
	if got != nil {
		t.Fatalf("出错时不该返回部分结果，实际 %v", times(got))
	}
}

type errFakeForTest struct{}

func (errFakeForTest) Error() string { return "fake page error" }

func times(items []TradeItem) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, it.Time)
	}
	return out
}
