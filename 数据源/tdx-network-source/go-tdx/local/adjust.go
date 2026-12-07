// 通达信 GBBQ（股本变迁/复权因子）本地文件解析
//
// GBBQ 数据存储在通达信安装目录下的 GBBQ 文件中，
// 包含每只股票的除权除息记录，用于复权计算。
package local

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/stock-analysis/tdxsource"
)

// GBBQFilePath 构建 GBBQ 文件路径
// {tdx_path}/T0002/hq_cache/gbbq.dat
func GBBQFilePath(tdxPath string) string {
	return filepath.Join(tdxPath, "T0002", "hq_cache", "gbbq.dat")
}

// ReadGBBQFile 读取本地 GBBQ 复权因子数据
// tdxPath: 通达信安装目录
// code: 6位股票代码（可选，为空则返回全部）
func ReadGBBQFile(tdxPath, code string) ([]GbbqRecord, error) {
	filePath := GBBQFilePath(tdxPath)
	f, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("打开 GBBQ 文件失败 %s: %w", filePath, err)
	}
	defer f.Close()

	cleanCode := tdxsource.CleanCode(code)
	var results []GbbqRecord

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// 格式: code|date|category|c1|c2|c3|c4
		parts := strings.Split(line, "|")
		if len(parts) < 7 {
			continue
		}

		stockCode := parts[0]
		if cleanCode != "" && stockCode != cleanCode {
			continue
		}

		cat, _ := strconv.Atoi(parts[2])
		c1, _ := strconv.ParseFloat(parts[3], 64)
		c2, _ := strconv.ParseFloat(parts[4], 64)
		c3, _ := strconv.ParseFloat(parts[5], 64)
		c4, _ := strconv.ParseFloat(parts[6], 64)

		results = append(results, GbbqRecord{
			Code:     stockCode,
			Date:     parts[1],
			Category: cat,
			C1:       c1,
			C2:       c2,
			C3:       c3,
			C4:       c4,
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("读取 GBBQ 文件失败: %w", err)
	}

	return results, nil
}

// ReadGBBQByCode 读取指定股票的 GBBQ 数据
func ReadGBBQByCode(tdxPath, code string) ([]GbbqRecord, error) {
	return ReadGBBQFile(tdxPath, code)
}

// CalculateAdjustFactor 计算复权因子
// 根据 GBBQ 记录计算前复权/后复权的调整因子
// 返回 map[日期YYYYMMDD]复权因子
func CalculateAdjustFactor(records []GbbqRecord) map[string]float64 {
	// 复权因子计算逻辑（简化版）：
	// category=1(送股): factor *= 1 / (1 + c1/c2)
	// category=3(分红): factor *= (close - c1) / close
	// category=4(转增): factor *= 1 / (1 + c1/c2)

	factors := make(map[string]float64)
	factor := 1.0

	// 按日期从旧到新排列
	// 前复权：从最早的日期开始累积
	for i := len(records) - 1; i >= 0; i-- {
		rec := records[i]
		switch rec.Category {
		case 1: // 送股
			factor *= 1.0 / (1.0 + rec.C1/rec.C2)
		case 2: // 配股
			if rec.C2 > 0 {
				factor *= (1.0 + rec.C1/rec.C2*rec.C3/rec.C4) / (1.0 + rec.C1/rec.C2)
			}
		case 3: // 分红
			if rec.C2 > 0 {
				factor *= (rec.C2 - rec.C1) / rec.C2
			}
		case 4: // 转增
			factor *= 1.0 / (1.0 + rec.C1/rec.C2)
		case 5: // 增发
		case 6: // 缩股
			factor *= rec.C1 / rec.C2
		case 7: // 送配
			if rec.C3 > 0 {
				factor *= (1.0 + rec.C1/rec.C3) / (1.0 + rec.C1/rec.C3 + rec.C2/rec.C3)
			}
		}
		factors[rec.Date] = factor
	}

	return factors
}

// ApplyQFQ 对日线数据应用前复权
// 返回前复权后的日线数据
func ApplyQFQ(records []DayRecord, gbbqRecords []GbbqRecord) []DayRecord {
	factors := CalculateAdjustFactor(gbbqRecords)

	// 取「最早日期」对应的复权因子作为基础（确定性）。
	//
	// ⚠️ 原实现是 `for _, f := range factors { baseFactor = f; break }` —— 但 Go 规范
	// 明确规定 map 迭代顺序未指定且被**随机化**，取首元素等价于随机取样：同一份 GBBQ
	// + 同一份日线，两次调用可能得到不同的复权价。该路径生产可达（ml/builder.go 与
	// tdx/local_handler.go 在 GBBQ 事件不可用时回退到 ReadQFQDayFile → ApplyQFQ）。
	// 2026-09-28 审计修复。
	var baseFactor float64 = 1.0
	earliest := ""
	for _, r := range gbbqRecords {
		if earliest == "" || r.Date < earliest {
			earliest = r.Date
		}
	}
	if earliest != "" {
		if f, ok := factors[earliest]; ok {
			baseFactor = f
		}
	}
	if baseFactor == 0 {
		baseFactor = 1.0
	}

	qfqRecords := make([]DayRecord, len(records))
	for i, rec := range records {
		dateKey := strings.ReplaceAll(rec.Date, "-", "")
		factor, ok := factors[dateKey]
		if !ok {
			factor = baseFactor
		}
		baseFactor = factor

		qfqRecords[i] = DayRecord{
			Date:   rec.Date,
			Open:   rec.Open * factor,
			High:   rec.High * factor,
			Low:    rec.Low * factor,
			Close:  rec.Close * factor,
			Volume: rec.Volume,
			Amount: rec.Amount,
		}
	}

	return qfqRecords
}

// ReadQFQDayFile 读取前复权日线数据
func ReadQFQDayFile(tdxPath, code string) ([]DayRecord, error) {
	// 1. 读取日线
	dayRecords, err := ReadDayFile(tdxPath, code)
	if err != nil {
		return nil, fmt.Errorf("读取日线失败: %w", err)
	}

	// 2. 读取复权因子
	gbbqRecords, err := ReadGBBQByCode(tdxPath, code)
	if err != nil {
		// GBBQ 文件不存在时，返回原始日线
		return dayRecords, nil
	}

	// 3. 应用前复权
	return ApplyQFQ(dayRecords, gbbqRecords), nil
}
