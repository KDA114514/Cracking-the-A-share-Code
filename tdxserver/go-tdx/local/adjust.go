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

func GBBQFilePath(tdxPath string) string {
	return filepath.Join(tdxPath, "T0002", "hq_cache", "gbbq.dat")
}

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

func ReadGBBQByCode(tdxPath, code string) ([]GbbqRecord, error) {
	return ReadGBBQFile(tdxPath, code)
}

func CalculateAdjustFactor(records []GbbqRecord) map[string]float64 {

	factors := make(map[string]float64)
	factor := 1.0

	for i := len(records) - 1; i >= 0; i-- {
		rec := records[i]
		switch rec.Category {
		case 1:
			factor *= 1.0 / (1.0 + rec.C1/rec.C2)
		case 2:
			if rec.C2 > 0 {
				factor *= (1.0 + rec.C1/rec.C2*rec.C3/rec.C4) / (1.0 + rec.C1/rec.C2)
			}
		case 3:
			if rec.C2 > 0 {
				factor *= (rec.C2 - rec.C1) / rec.C2
			}
		case 4:
			factor *= 1.0 / (1.0 + rec.C1/rec.C2)
		case 5:
		case 6:
			factor *= rec.C1 / rec.C2
		case 7:
			if rec.C3 > 0 {
				factor *= (1.0 + rec.C1/rec.C3) / (1.0 + rec.C1/rec.C3 + rec.C2/rec.C3)
			}
		}
		factors[rec.Date] = factor
	}

	return factors
}

func ApplyQFQ(records []DayRecord, gbbqRecords []GbbqRecord) []DayRecord {
	factors := CalculateAdjustFactor(gbbqRecords)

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

func ReadQFQDayFile(tdxPath, code string) ([]DayRecord, error) {
	dayRecords, err := ReadDayFile(tdxPath, code)
	if err != nil {
		return nil, fmt.Errorf("读取日线失败: %w", err)
	}

	gbbqRecords, err := ReadGBBQByCode(tdxPath, code)
	if err != nil {
		return dayRecords, nil
	}

	return ApplyQFQ(dayRecords, gbbqRecords), nil
}
