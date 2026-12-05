package local

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTDXPathExistsRequiresDayFiles(t *testing.T) {
	root := t.TempDir()

	if NewReader("").TDXPathExists() {
		t.Error("空路径不该判为有效")
	}
	if NewReader(filepath.Join(root, "nope")).TDXPathExists() {
		t.Error("不存在的路径不该判为有效")
	}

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
