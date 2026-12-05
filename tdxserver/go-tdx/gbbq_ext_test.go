package tdxsource

import (
	"encoding/json"
	"testing"
)

// TestVolumeToSharesUnits Q1（2026-12-02）：成交量单位必须由调用方显式声明。
//
// 旧实现硬编码「Volume 是手」×100，而 scan 路径传的是本地 parquet（单位是股，
// 实测 600519 `amount/(close*volume)≈0.999`）⇒ 换手率放大 100 倍，
// 「日均换手 > 8%」恒真、妖股分类系统性误判。
//
// 这条测试锁换算关系本身（纯函数，不连网也不读 gbbq）：同一只票同一天，
// VolumeLots 必须比 VolumeShares 大整整 100 倍。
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

// 零值必须非法：漏传单位要报错，不能静默按「股」算（那又是一条静默错数的路）。
func TestGetTurnoverRatesRejectsUnknownUnit(t *testing.T) {
	if _, _, err := GetTurnoverRates("600519", nil, VolumeUnitUnknown); err == nil {
		t.Fatal("未声明单位时必须报错")
	}
}

// TestTurnoverItemHasDataContract 锁定「无数据」与「0% 换手率」必须可区分。
//
// 背景（2026-11-23 复审，批次 6）：
// 原先 GetTurnover 在拿不到当日成交量时，用「流通股本 × 1%」冒充成交量：
//
//	volume   = Float * 0.01
//	turnover = volume / Float * 100   ⇒  恒等于 1.00%
//
// 于是任何取不到成交量的股票都返回 1.0%，一个看起来完全正常的假数字，
// 既查不出来，又会静默影响阈值判断。按「原始数据原则」已改成返回 HasData=false。
//
// 这条测试守的是：HasData 字段不许被删。删掉它，调用方就只剩 Turnover==0 一条线，
// 而「真的几乎没成交」的股票 Turnover 也是 0 —— 两者再也分不开。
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

// TestTurnoverItemHasDataTrue 有数据时 HasData 必须为 true，且字段原样透出。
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
