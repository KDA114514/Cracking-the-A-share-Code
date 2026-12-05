package local

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

type ExtDayRecord struct {
	Date    string  `json:"date"`
	Open    float64 `json:"open"`
	High    float64 `json:"high"`
	Low     float64 `json:"low"`
	Close   float64 `json:"close"`
	Volume  int64   `json:"volume"`
	Amount  float64 `json:"amount"`
	Jiesuan float64 `json:"jiesuan"`
}

func ExtDayFilePath(tdxPath, symbol string) string {
	return filepath.Join(tdxPath, "vipdoc", "ds", "lday", fmt.Sprintf("%s.day", symbol))
}

type extDayFields struct {
	Date    string
	Open    float64
	High    float64
	Low     float64
	Close   float64
	Volume  int64
	Amount  float64
	Jiesuan float64
}

func decodeExtDay[T any](filePath, label string, toRecord func(extDayFields) T) ([]T, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("读取%s失败 %s: %w", label, filePath, err)
	}

	const recSize = 32
	if len(data) < recSize {
		return nil, fmt.Errorf("%s过短 %s: %d bytes", label, filePath, len(data))
	}

	records := make([]T, 0, len(data)/recSize)
	for i := 0; i+recSize <= len(data); i += recSize {
		dateVal := binary.LittleEndian.Uint32(data[i : i+4])
		openP := math.Float32frombits(binary.LittleEndian.Uint32(data[i+4 : i+8]))
		highP := math.Float32frombits(binary.LittleEndian.Uint32(data[i+8 : i+12]))
		lowP := math.Float32frombits(binary.LittleEndian.Uint32(data[i+12 : i+16]))
		closeP := math.Float32frombits(binary.LittleEndian.Uint32(data[i+16 : i+20]))
		amountRaw := math.Float32frombits(binary.LittleEndian.Uint32(data[i+20 : i+24]))
		volume := binary.LittleEndian.Uint32(data[i+24 : i+28])
		jiesuan := math.Float32frombits(binary.LittleEndian.Uint32(data[i+28 : i+32]))

		if openP <= 0 || highP <= 0 || lowP <= 0 || closeP <= 0 {
			continue
		}

		year := dateVal / 10000
		month := (dateVal % 10000) / 100
		day := dateVal % 100
		if year < 1990 || year > 2100 || month < 1 || month > 12 || day < 1 || day > 31 {
			continue
		}

		records = append(records, toRecord(extDayFields{
			Date:    fmt.Sprintf("%04d-%02d-%02d", year, month, day),
			Open:    float64(openP),
			High:    float64(highP),
			Low:     float64(lowP),
			Close:   float64(closeP),
			Volume:  int64(volume),
			Amount:  float64(amountRaw),
			Jiesuan: float64(jiesuan),
		}))
	}

	if len(records) == 0 {
		return nil, fmt.Errorf("%s无有效记录: %s", label, filePath)
	}
	return records, nil
}

func ReadExtDayFile(tdxPath, symbol string) ([]ExtDayRecord, error) {
	return decodeExtDay(ExtDayFilePath(tdxPath, symbol), "扩展日线文件",
		func(f extDayFields) ExtDayRecord {
			return ExtDayRecord{
				Date: f.Date, Open: f.Open, High: f.High, Low: f.Low,
				Close: f.Close, Volume: f.Volume, Amount: f.Amount, Jiesuan: f.Jiesuan,
			}
		})
}
