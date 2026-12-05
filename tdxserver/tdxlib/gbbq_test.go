// gbbq 数据库加载测试 — 验证 xorm 旧版 gbbq.db 的 time.Time 字段能被 go-sqlite 驱动解析。
// 数据库缺失时自动跳过。
package tdx

import (
	"testing"
	"time"

	"github.com/stock-analysis/tdxlib/lib/db"
	"github.com/stock-analysis/tdxlib/protocol"
)

// TestGbbqLoadingFromExistingDB 验证从 xorm 旧版创建的 gbbq.db 读取数据时，
// time.Time 字段能否被 glebarez/go-sqlite 驱动正确解析。
// 数据库路径：go-backend/data/database/gbbq.db（xorm 存储格式：TEXT '2025-04-24 07:00:00'）
//
// 若数据库文件不存在则跳过（开发机本地验证用）。
func TestGbbqLoadingFromExistingDB(t *testing.T) {
	dbPath := "../go-backend/data/database/gbbq.db"
	d, err := db.NewSqlite(dbPath)
	if err != nil {
		t.Skipf("跳过：无法打开数据库 %s: %v", dbPath, err)
	}
	defer d.Close()

	// 复制 loading() 的核心查询
	rows, err := d.Query("SELECT `Code`, `Time`, `Category`, `C1`, `C2`, `C3`, `C4` FROM `gbbq` ORDER BY `Time` ASC")
	if err != nil {
		t.Fatalf("Query 失败: %v", err)
	}
	defer rows.Close()

	var count int
	var firstTime, lastTime time.Time
	var sampleCode string
	for rows.Next() {
		g := &protocol.Gbbq{}
		if err := rows.Scan(&g.Code, &g.Time, &g.Category, &g.C1, &g.C2, &g.C3, &g.C4); err != nil {
			t.Fatalf("Scan 失败（第 %d 行）: %v", count+1, err)
		}
		if count == 0 {
			firstTime = g.Time
			sampleCode = g.Code
		}
		lastTime = g.Time
		count++
	}
	if err = rows.Err(); err != nil {
		t.Fatalf("rows.Err: %v", err)
	}

	if count == 0 {
		t.Fatal("读取到 0 行数据，预期 18 万+ 行")
	}
	t.Logf("读取成功：共 %d 行", count)
	t.Logf("首行：code=%s time=%s", sampleCode, firstTime.Format("2006-01-02 15:04:05"))
	t.Logf("末行 time=%s", lastTime.Format("2006-01-02 15:04:05"))

	// 验证 time.Time 被正确解析（非零值）
	if firstTime.IsZero() {
		t.Fatal("首行 Time 解析为零值，说明驱动未能解析 TEXT 时间格式")
	}
	// xorm 存储的时间都是 07:00:00（UTC+8 的 15:00 转换）
	if firstTime.Hour() != 7 {
		t.Logf("警告：首行 Hour=%d，预期 7（xorm 存储为 07:00:00）", firstTime.Hour())
	}
}

// TestGbbqCreateTableCompat 验证新 CREATE TABLE 语句与旧表结构兼容
func TestGbbqCreateTableCompat(t *testing.T) {
	// 使用内存数据库测试建表
	d, err := db.NewSqlite(":memory:")
	if err != nil {
		t.Fatalf("无法打开内存数据库: %v", err)
	}
	defer d.Close()

	_, err = d.Exec("CREATE TABLE IF NOT EXISTS `gbbq` (`Code` TEXT, `Time` DATETIME, `Category` INTEGER, `C1` REAL, `C2` REAL, `C3` REAL, `C4` REAL)")
	if err != nil {
		t.Fatalf("建表失败: %v", err)
	}

	// 插入 xorm 格式的时间字符串
	_, err = d.Exec("INSERT INTO `gbbq` (`Code`, `Time`, `Category`, `C1`, `C2`, `C3`, `C4`) VALUES (?, ?, ?, ?, ?, ?, ?)",
		"sh600000", "2025-04-24 07:00:00", 1, 1.5, 0.0, 0.0, 0.0)
	if err != nil {
		t.Fatalf("插入失败: %v", err)
	}

	// 读回验证
	var g protocol.Gbbq
	err = d.QueryRow("SELECT `Code`, `Time`, `Category`, `C1`, `C2`, `C3`, `C4` FROM `gbbq` WHERE `Code`=?", "sh600000").
		Scan(&g.Code, &g.Time, &g.Category, &g.C1, &g.C2, &g.C3, &g.C4)
	if err != nil {
		t.Fatalf("读取失败: %v", err)
	}
	if g.Code != "sh600000" {
		t.Errorf("Code=%s，预期 sh600000", g.Code)
	}
	if g.Time.IsZero() {
		t.Error("Time 解析为零值")
	}
	t.Logf("读回：code=%s time=%s cat=%d c1=%v", g.Code, g.Time.Format("2006-01-02 15:04:05"), g.Category, g.C1)
}
