package local

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/stock-analysis/tdxsource"
)

type MarketType int

const (
	MarketSH MarketType = iota
	MarketSZ
	MarketBJ
)

func DayPriceDivisor(code string) float64 {
	clean := tdxsource.CleanCode(code)
	if len(clean) != 6 {
		return 100.0
	}
	if strings.HasPrefix(clean, "900") || strings.HasPrefix(clean, "200") {
		return 1000.0
	}
	if tdxsource.IsETFCode(clean) {
		return 1000.0
	}
	if strings.HasPrefix(clean, "50") || strings.HasPrefix(clean, "51") ||
		strings.HasPrefix(clean, "56") || strings.HasPrefix(clean, "58") ||
		strings.HasPrefix(clean, "59") || strings.HasPrefix(clean, "15") ||
		strings.HasPrefix(clean, "16") {
		return 1000.0
	}
	return 100.0
}

func DayFilePath(tdxPath, code string) string {
	market := detectMarket(code)
	clean := tdxsource.CleanCode(code)
	return filepath.Join(tdxPath, "vipdoc", market, "lday", fmt.Sprintf("%s%s.day", market, clean))
}

func ReadDayFile(tdxPath, code string) ([]DayRecord, error) {
	filePath := DayFilePath(tdxPath, code)
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("读取日线文件失败 %s: %w", filePath, err)
	}

	recSize := 32
	if len(data) < recSize {
		return nil, fmt.Errorf("日线文件过短 %s: %d bytes", filePath, len(data))
	}

	numRecs := len(data) / recSize
	divisor := DayPriceDivisor(code)
	isETF := tdxsource.IsETFCode(tdxsource.CleanCode(code))

	records := make([]DayRecord, 0, numRecs)
	for i := 0; i+recSize <= len(data); i += recSize {
		dateVal := binary.LittleEndian.Uint32(data[i : i+4])
		openVal := binary.LittleEndian.Uint32(data[i+4 : i+8])
		highVal := binary.LittleEndian.Uint32(data[i+8 : i+12])
		lowVal := binary.LittleEndian.Uint32(data[i+12 : i+16])
		closeVal := binary.LittleEndian.Uint32(data[i+16 : i+20])
		amountRaw := math.Float32frombits(binary.LittleEndian.Uint32(data[i+20 : i+24]))
		volume := binary.LittleEndian.Uint32(data[i+24 : i+28])

		if openVal == 0 || highVal == 0 || lowVal == 0 || closeVal == 0 {
			continue
		}

		year := dateVal / 10000
		month := (dateVal % 10000) / 100
		day := dateVal % 100

		if year < 1990 || year > 2100 || month < 1 || month > 12 || day < 1 || day > 31 {
			continue
		}

		dateStr := fmt.Sprintf("%04d-%02d-%02d", year, month, day)
		amount := float64(amountRaw)
		if isETF {
			amount /= 100.0
		}

		records = append(records, DayRecord{
			Date:   dateStr,
			Open:   float64(openVal) / divisor,
			High:   float64(highVal) / divisor,
			Low:    float64(lowVal) / divisor,
			Close:  float64(closeVal) / divisor,
			Amount: amount,
			Volume: int64(volume),
		})
	}

	if len(records) == 0 {
		return nil, fmt.Errorf("日线文件无有效记录: %s", filePath)
	}

	return records, nil
}

func detectMarket(code string) string {
	upper := strings.ToUpper(strings.TrimSpace(code))
	switch {
	case strings.HasSuffix(upper, ".SH"):
		return "sh"
	case strings.HasSuffix(upper, ".SZ"):
		return "sz"
	case strings.HasSuffix(upper, ".BJ"):
		return "bj"
	}
	clean := tdxsource.CleanCode(code)
	if len(clean) != 6 {
		return "sz"
	}
	if market := tdxsource.MarketOf(clean); market != "" {
		return strings.ToLower(market)
	}
	return "sz"
}
