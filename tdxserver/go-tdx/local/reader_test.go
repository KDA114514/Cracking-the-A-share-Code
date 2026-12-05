package local

import (
	"os"
	"path/filepath"
	"testing"
)

// 2026-11-27：/tdx/local/check 的 valid 决定 Python 端 TDX 数据源是否启用，
// 判据必须是「lday 里有 .day 文件」而不是「目录存在」——装了通达信但没下载
// 盘后数据时，读出来是空序列，报告可用会让上层拿到空 DataFrame。
func TestTDXPathExistsRequiresDayFiles(t *testing.T) {
	root := t.TempDir()

	// 1. 空路径 / 不存在的路径
	if NewReader("").TDXPathExists() {
		t.Error("空路径不该判为有效")
	}
	if NewReader(filepath.Join(root, "nope")).TDXPathExists() {
		t.Error("不存在的路径不该判为有效")
	}

	// 2. 目录齐全但没有 .day 文件
	shDay := filepath.Join(root, "vipdoc", "sh", "lday")
	szDay := filepath.Join(root, "vipdoc", "sz", "lday")
	for _, d := range []string{shDay, szDay} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatalf("建目录失败: %v", err)
		}
	}
	reader := NewReader(root)
	if reader.TDXPathExists() {
		t.Error("只有空目录、没有 .day 文件时不该判为有效")
	}
	if got := reader.DayFileCounts()["sh"]; got != 0 {
		t.Errorf("sh 计数应为 0，实际 %d", got)
	}

	// 3. 只有深市有数据 → 有效（原先只看 sh 会误判）
	if err := os.WriteFile(filepath.Join(szDay, "000001.day"), []byte("x"), 0o644); err != nil {
		t.Fatalf("写文件失败: %v", err)
	}
	if !reader.TDXPathExists() {
		t.Error("深市 lday 有 .day 文件时应判为有效")
	}
	counts := reader.DayFileCounts()
	if counts["sz"] != 1 || counts["sh"] != 0 {
		t.Errorf("计数不对: %v", counts)
	}
}
