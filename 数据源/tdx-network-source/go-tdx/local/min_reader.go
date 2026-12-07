// 通达信分钟线 .lc1/.lc5/.15/.30/.60 文件解析
//
// 二进制结构（32字节/条，Little Endian）：
//
// 1分钟线 (minline/*.lc1) — tdxpy TdxMinBarReader:
//   Offset  Size  Field      Type          Notes
//   0       2     Date       uint16        编码: year=val/2048+2004, month_day=val%2048
//   2       2     Time       uint16        分钟数(从午夜算起)
//   4       4     Open       uint32        price*100
//   8       4     High       uint32
//   12      4     Low        uint32
//   16      4     Close      uint32
//   20      4     Amount     float32       成交额(元)
//   24      4     Volume     uint32        成交量
//   28      4     Reserved   uint32        (未使用)
//
// 5分钟线及fzline系列 (fzline/*.lc5/.15/.30/.60) — tdxpy TdxLCMinBarReader:
//   Offset  Size  Field      Type          Notes
//   0       2     Date       uint16        同上
//   2       2     Time       uint16
//   4       4     Open       float32       直接量
//   8       4     High       float32
//   12      4     Low        float32
//   16      4     Close      float32
//   20      4     Amount     float32
//   24      4     Volume     uint32
//   28      4     Reserved   uint32
package local

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/stock-analysis/tdxsource"
)

// MinutePeriod 分钟线周期
type MinutePeriod string

const (
	Period1Min  MinutePeriod = "1min"  // 1分钟
	Period5Min  MinutePeriod = "5min"  // 5分钟
	Period15Min MinutePeriod = "15min" // 15分钟
	Period30Min MinutePeriod = "30min" // 30分钟
	Period60Min MinutePeriod = "60min" // 60分钟
)

// minuteFileInfo 分钟线文件路径信息
type minuteFileInfo struct {
	dir string // 子目录名 (minline / fzline)
	ext string // 扩展名 (lc1 / lc5 / 15 / 30 / 60)
}

var minutePeriodMap = map[MinutePeriod]minuteFileInfo{
	Period1Min:  {dir: "minline", ext: "lc1"},
	Period5Min:  {dir: "fzline", ext: "lc5"},
	Period15Min: {dir: "fzline", ext: "15"},
	Period30Min: {dir: "fzline", ext: "30"},
	Period60Min: {dir: "fzline", ext: "60"},
}

// isLc1Format 判断是否为 lc1（1分钟线）格式
// lc1: OHLC 存储为 uint32 (price*100)
// lc5/15/30/60: OHLC 存储为 float32
func isLc1Format(period MinutePeriod) bool {
	return period == Period1Min
}

// MinuteFilePath 构建分钟线文件路径
// {tdx_path}/vipdoc/{market}/{dir}/{market}{code}.{ext}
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

// readDateAndTime 解码分钟线公用时间字段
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

// readMinuteRecordsLc1 读取 1分钟线 (lc1) 格式：OHLC 为 uint32*100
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

// readMinuteRecordsLc5 读取 5分钟线级 fzline 系列格式：OHLC 为 float32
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

// ReadMinuteFile 读取通达信分钟线数据
// code: 股票代码
// tdxPath: 通达信安装目录
// period: 分钟线周期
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
