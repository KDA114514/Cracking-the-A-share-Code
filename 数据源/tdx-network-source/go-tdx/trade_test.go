package tdxsource

import (
	"testing"
	"time"

	"github.com/stock-analysis/tdxlib/protocol"
)

// fakeTrades 造一页「页内按时间升序」的协议分笔（start=0 的那页是**最新**的一批）。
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

// 分页拼接必须是「页内升序 + 旧页在前」= 全局升序。
//
// 这是 2026-12-03 修的 bug：原实现逐条插到头部，会把页内顺序也反转
// （两页 × 每页 2 条时得到 33,34,31,32 而不是 31,32,33,34）。
func TestTradeAllPagesGlobalAscending(t *testing.T) {
	const size = 2
	pages := map[uint16]protocol.Trades{
		0: fakeTrades("09:33:00", "09:34:00"), // start=0 → 最新的一页
		2: fakeTrades("09:31:00", "09:32:00"), // start=2 → 更旧的一页
		4: nil,                                // 不足一页 ⇒ 结束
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

// 单页不足 size 时立即结束，顺序原样返回。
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

// 一条都没有时返回 nil（JSON null），不是空切片 —— 与改动前一致。
func TestTradeAllPagesEmptyKeepsNil(t *testing.T) {
	got, err := tradeAllPages(1800, func(uint16) (protocol.Trades, error) { return nil, nil })
	if err != nil {
		t.Fatalf("意外错误: %v", err)
	}
	if got != nil {
		t.Fatalf("空结果应为 nil，实际 %#v", got)
	}
}

// 取数失败必须冒泡，且不返回部分结果。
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
