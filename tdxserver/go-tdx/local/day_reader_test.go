package local

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// writeDayFile 造一份单条记录的通达信日线 .day 文件。
func writeDayFile(t *testing.T, root, market, code string, amount float32) {
	t.Helper()
	dir := filepath.Join(root, "vipdoc", market, "lday")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("建目录失败: %v", err)
	}
	buf := make([]byte, 32)
	binary.LittleEndian.PutUint32(buf[0:4], 20240102)
	for _, off := range []int{4, 8, 12, 16} {
		binary.LittleEndian.PutUint32(buf[off:off+4], 1000)
	}
	binary.LittleEndian.PutUint32(buf[20:24], math.Float32bits(amount))
	binary.LittleEndian.PutUint32(buf[24:28], 100)
	path := filepath.Join(dir, market+code+".day")
	if err := os.WriteFile(path, buf, 0o644); err != nil {
		t.Fatalf("写 .day 失败: %v", err)
	}
}

// B 股与 ETF 共用 divisor=1000，但成交额 /100 只适用于基金。
// 修前用 divisor==1000 反推品类，900xxx/200xxx 的 Amount 恒被缩小 100 倍。
func TestReadDayFileBShareAmountNotDividedBy100(t *testing.T) {
	root := t.TempDir()
	writeDayFile(t, root, "sh", "900901", 12345)

	rows, err := ReadDayFile(root, "900901.SH")
	if err != nil {
		t.Fatalf("读 B 股日线失败: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("期望 1 条，实得 %d", len(rows))
	}
	if rows[0].Amount != 12345 {
		t.Fatalf("B 股成交额不应 /100，期望 12345，实得 %v", rows[0].Amount)
	}
	if rows[0].Close != 1.0 {
		t.Fatalf("B 股价格仍按 /1000 解析，期望 1.0，实得 %v", rows[0].Close)
	}
}

func TestReadDayFileETFAmountDividedBy100(t *testing.T) {
	root := t.TempDir()
	writeDayFile(t, root, "sh", "510050", 12345)

	rows, err := ReadDayFile(root, "510050.SH")
	if err != nil {
		t.Fatalf("读 ETF 日线失败: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("期望 1 条，实得 %d", len(rows))
	}
	if math.Abs(rows[0].Amount-123.45) > 1e-9 {
		t.Fatalf("ETF 成交额应 /100，期望 123.45，实得 %v", rows[0].Amount)
	}
}

// TestDayPriceDivisorCoversETFAndLOFSegments ETF/LOF 的 divisor 都应为 1000。
func TestDayPriceDivisorCoversETFAndLOFSegments(t *testing.T) {
	// ETF 段
	for _, c := range []string{
		"510050", "520500", "526000", "530000", "551000",
		"563000", "581000", "588000", "589000", "159001",
	} {
		if got := DayPriceDivisor(c); got != 1000 {
			t.Errorf("ETF %s divisor = %v, want 1000（否则价格放大 10 倍）", c, got)
		}
	}
	// LOF / 封闭式 / 分级基金：不是 ETF，但 .day 同样是 ÷1000 口径
	for _, c := range []string{"500001", "501000", "590001", "160105", "150019"} {
		if got := DayPriceDivisor(c); got != 1000 {
			t.Errorf("基金 %s divisor = %v, want 1000", c, got)
		}
	}
	// B 股：÷1000 但成交额不 /100（由 isETF 分支单独处理）
	for _, c := range []string{"900901", "200011"} {
		if got := DayPriceDivisor(c); got != 1000 {
			t.Errorf("B 股 %s divisor = %v, want 1000", c, got)
		}
	}
	// A 股（含科创板/创业板/北交所）：÷100
	for _, c := range []string{"600519", "000001", "300750", "688111", "832000"} {
		if got := DayPriceDivisor(c); got != 100 {
			t.Errorf("A 股 %s divisor = %v, want 100", c, got)
		}
	}
}
