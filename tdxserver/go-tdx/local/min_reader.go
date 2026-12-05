package local

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/stock-analysis/tdxsource"
)

type MinutePeriod string

const (
	Period1Min  MinutePeriod = "1min"
	Period5Min  MinutePeriod = "5min"
	Period15Min MinutePeriod = "15min"
	Period30Min MinutePeriod = "30min"
	Period60Min MinutePeriod = "60min"
)

type minuteFileInfo struct {
	dir string
	ext string
}

var minutePeriodMap = map[MinutePeriod]minuteFileInfo{
	Period1Min:  {dir: "minline", ext: "lc1"},
	Period5Min:  {dir: "fzline", ext: "lc5"},
	Period15Min: {dir: "fzline", ext: "15"},
	Period30Min: {dir: "fzline", ext: "30"},
	Period60Min: {dir: "fzline", ext: "60"},
}

func isLc1Format(period MinutePeriod) bool {
	return period == Period1Min
}

func MinuteFilePath(tdxPath, code string, period MinutePeriod) (string, error) {
	info, ok := minutePeriodMap[period]
	if !ok {
		return "", fmt.Errorf("不支持的分钟线周期: %s", period)
	}
	market := detectMarket(code)
	clean := tdxsource.CleanCode(code)
	return filepath.Join(tdxPath, "vipdoc", market, info.dir,
		fmt.Sprintf("%s%s.%s", market, clean, info.ext)), nil
}

func readDateAndTime(dateVal uint16, timeVal uint16) (year, month, day, hour, minute int, ok bool) {
	year = int(dateVal)/2048 + 2004
	monthDay := int(dateVal) % 2048
	month = (monthDay / 100) % 100
	day = monthDay % 100

	if year < 2004 || year > 2100 || month < 1 || month > 12 || day < 1 || day > 31 {
		return 0, 0, 0, 0, 0, false
	}

	hour = int(timeVal) / 60
	minute = int(timeVal) % 60
	if hour > 23 || minute > 59 {
		return 0, 0, 0, 0, 0, false
	}

	return year, month, day, hour, minute, true
}

func readMinuteRecordsLc1(data []byte) []MinuteRecord {
	recSize := 32
	numRecs := len(data) / recSize
	records := make([]MinuteRecord, 0, numRecs)

	for i := 0; i+recSize <= len(data); i += recSize {
		dateVal := binary.LittleEndian.Uint16(data[i : i+2])
		timeVal := binary.LittleEndian.Uint16(data[i+2 : i+4])
		openRaw := binary.LittleEndian.Uint32(data[i+4 : i+8])
		highRaw := binary.LittleEndian.Uint32(data[i+8 : i+12])
		lowRaw := binary.LittleEndian.Uint32(data[i+12 : i+16])
		closeRaw := binary.LittleEndian.Uint32(data[i+16 : i+20])
		amount := math.Float32frombits(binary.LittleEndian.Uint32(data[i+20 : i+24]))
		volume := binary.LittleEndian.Uint32(data[i+24 : i+28])

		if openRaw == 0 || highRaw == 0 || lowRaw == 0 || closeRaw == 0 {
			continue
		}

		year, month, day, hour, minute, ok := readDateAndTime(dateVal, timeVal)
		if !ok {
			continue
		}

		timeStr := fmt.Sprintf("%04d-%02d-%02d %02d:%02d:00", year, month, day, hour, minute)

		records = append(records, MinuteRecord{
			Time:   timeStr,
			Open:   float64(openRaw) / 100.0,
			High:   float64(highRaw) / 100.0,
			Low:    float64(lowRaw) / 100.0,
			Close:  float64(closeRaw) / 100.0,
			Volume: int64(volume),
			Amount: float64(amount),
		})
	}

	return records
}

func readMinuteRecordsLc5(data []byte) []MinuteRecord {
	recSize := 32
	numRecs := len(data) / recSize
	records := make([]MinuteRecord, 0, numRecs)

	for i := 0; i+recSize <= len(data); i += recSize {
		dateVal := binary.LittleEndian.Uint16(data[i : i+2])
		timeVal := binary.LittleEndian.Uint16(data[i+2 : i+4])
		openP := math.Float32frombits(binary.LittleEndian.Uint32(data[i+4 : i+8]))
		highP := math.Float32frombits(binary.LittleEndian.Uint32(data[i+8 : i+12]))
		lowP := math.Float32frombits(binary.LittleEndian.Uint32(data[i+12 : i+16]))
		closeP := math.Float32frombits(binary.LittleEndian.Uint32(data[i+16 : i+20]))
		amount := math.Float32frombits(binary.LittleEndian.Uint32(data[i+20 : i+24]))
		volume := binary.LittleEndian.Uint32(data[i+24 : i+28])

		if openP <= 0 || highP <= 0 || lowP <= 0 || closeP <= 0 {
			continue
		}

		year, month, day, hour, minute, ok := readDateAndTime(dateVal, timeVal)
		if !ok {
			continue
		}

		timeStr := fmt.Sprintf("%04d-%02d-%02d %02d:%02d:00", year, month, day, hour, minute)

		records = append(records, MinuteRecord{
			Time:   timeStr,
			Open:   float64(openP),
			High:   float64(highP),
			Low:    float64(lowP),
			Close:  float64(closeP),
			Volume: int64(volume),
			Amount: float64(amount),
		})
	}

	return records
}

func ReadMinuteFile(tdxPath, code string, period MinutePeriod) ([]MinuteRecord, error) {
	filePath, err := MinuteFilePath(tdxPath, code, period)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("读取分钟线文件失败 %s: %w", filePath, err)
	}

	recSize := 32
	if len(data) < recSize {
		return nil, fmt.Errorf("分钟线文件过短 %s: %d bytes", filePath, len(data))
	}

	var records []MinuteRecord
	if isLc1Format(period) {
		records = readMinuteRecordsLc1(data)
	} else {
		records = readMinuteRecordsLc5(data)
	}

	if len(records) == 0 {
		return nil, fmt.Errorf("分钟线文件无有效记录: %s", filePath)
	}

	return records, nil
}
