package local

import "testing"

func TestApplyQFQInitBaseFactorIsDeterministic(t *testing.T) {
	records := []DayRecord{
		{Date: "2024-05-20", Open: 10.00, High: 10.20, Low: 9.80, Close: 10.00, Volume: 1000, Amount: 10000},
		{Date: "2024-05-21", Open: 10.00, High: 10.20, Low: 9.80, Close: 10.10, Volume: 1000, Amount: 10100},
		{Date: "2024-05-29", Open: 9.80, High: 10.10, Low: 9.70, Close: 9.90, Volume: 1000, Amount: 9900},
		{Date: "2024-05-31", Open: 9.90, High: 10.20, Low: 9.80, Close: 10.00, Volume: 1000, Amount: 10000},
		{Date: "2024-06-03", Open: 7.50, High: 8.20, Low: 7.40, Close: 8.00, Volume: 1000, Amount: 8000},
		{Date: "2024-06-04", Open: 8.00, High: 8.10, Low: 7.90, Close: 8.05, Volume: 1000, Amount: 8050},
	}
	gbbq := []GbbqRecord{
		{Code: "600000", Date: "20240530", Category: 3, C1: 0.5, C2: 10.0},
		{Code: "600000", Date: "20240601", Category: 1, C1: 3.0, C2: 10.0},
	}

	baseline := ApplyQFQ(records, gbbq)
	if len(baseline) != len(records) {
		t.Fatalf("返回长度 %d，期望 %d", len(baseline), len(records))
	}

	for i := 0; i < 200; i++ {
		got := ApplyQFQ(records, gbbq)
		for j := range baseline {
			if got[j].Close != baseline[j].Close || got[j].Open != baseline[j].Open {
				t.Fatalf("第 %d 次调用与首次不一致（复权价不确定）：\n  首次 %s Close=%.6f Open=%.6f\n  本次 %s Close=%.6f Open=%.6f",
					i+1,
					baseline[j].Date, baseline[j].Close, baseline[j].Open,
					got[j].Date, got[j].Close, got[j].Open)
			}
		}
	}
}

func TestApplyQFQScalesPricesAndKeepsVolume(t *testing.T) {
	records := []DayRecord{
		{Date: "2024-05-31", Open: 10, High: 10, Low: 10, Close: 10, Volume: 1234, Amount: 12340},
		{Date: "2024-06-03", Open: 10, High: 10, Low: 10, Close: 10, Volume: 1234, Amount: 12340},
	}
	gbbq := []GbbqRecord{{Code: "600000", Date: "20240601", Category: 1, C1: 5.0, C2: 10.0}}

	out := ApplyQFQ(records, gbbq)
	if len(out) != 2 {
		t.Fatalf("返回长度 %d，期望 2", len(out))
	}
	for i := range out {
		if out[i].Volume != records[i].Volume {
			t.Errorf("第 %d 条 Volume 被改动: %d -> %d", i, records[i].Volume, out[i].Volume)
		}
		if out[i].Amount != records[i].Amount {
			t.Errorf("第 %d 条 Amount 被改动: %v -> %v", i, records[i].Amount, out[i].Amount)
		}
	}
	if out[1].Close == records[1].Close {
		t.Errorf("除权日之后的 Close 未被调整：仍为 %v", out[1].Close)
	}
}

func TestApplyQFQEmptyInputs(t *testing.T) {
	if got := ApplyQFQ(nil, nil); len(got) != 0 {
		t.Errorf("ApplyQFQ(nil,nil) 返回 %d 条，期望 0", len(got))
	}
	recs := []DayRecord{{Date: "2024-05-31", Close: 10}}
	if got := ApplyQFQ(recs, nil); len(got) != 1 {
		t.Errorf("无 GBBQ 时应原样返回，实得 %d 条", len(got))
	}
}
