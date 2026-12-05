package tdxsource

import (
	"encoding/json"
	"testing"
)

func TestVolumeToSharesUnits(t *testing.T) {
	cases := []struct {
		v        int64
		unit     VolumeUnit
		expected int64
	}{
		{10_000, VolumeShares, 10_000},
		{10_000, VolumeLots, 1_000_000},
		{0, VolumeLots, 0},
		{-1, VolumeShares, -1},
	}
	for _, c := range cases {
		if got := volumeToShares(c.v, c.unit); got != c.expected {
			t.Errorf("volumeToShares(%d, %d) = %d，应为 %d", c.v, c.unit, got, c.expected)
		}
	}
}

func TestGetTurnoverRatesRejectsUnknownUnit(t *testing.T) {
	if _, _, err := GetTurnoverRates("600519", nil, VolumeUnitUnknown); err == nil {
		t.Fatal("未声明单位时必须报错")
	}
}

func TestTurnoverItemHasDataContract(t *testing.T) {
	empty := &TurnoverItem{Code: "600519", HasData: false}
	raw, err := json.Marshal(empty)
	if err != nil {
		t.Fatalf("序列化失败: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("反序列化失败: %v", err)
	}

	hasData, ok := decoded["has_data"]
	if !ok {
		t.Fatalf("TurnoverItem 缺少 has_data 字段，调用方无法区分「无数据」与「0%% 换手率」: %s", raw)
	}
	if hasData != false {
		t.Fatalf("无数据时 has_data 应为 false，实际 %v", hasData)
	}
	if got, _ := decoded["turnover"].(float64); got != 0 {
		t.Fatalf("无数据时 turnover 应为 0（不带估算值），实际 %v", got)
	}
	if got, _ := decoded["volume"].(float64); got != 0 {
		t.Fatalf("无数据时 volume 应为 0（不许伪造成交量），实际 %v", got)
	}
}

func TestTurnoverItemHasDataTrue(t *testing.T) {
	item := &TurnoverItem{Code: "600519", Turnover: 0.86, Volume: 1080000, HasData: true}

	raw, err := json.Marshal(item)
	if err != nil {
		t.Fatalf("序列化失败: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("反序列化失败: %v", err)
	}

	if decoded["has_data"] != true {
		t.Fatalf("有数据时 has_data 应为 true，实际 %v", decoded["has_data"])
	}
	if got, _ := decoded["turnover"].(float64); got != 0.86 {
		t.Fatalf("turnover 应原样透出 0.86，实际 %v", got)
	}
	if got, _ := decoded["volume"].(float64); got != 1080000 {
		t.Fatalf("volume 应原样透出 1080000，实际 %v", got)
	}
}
