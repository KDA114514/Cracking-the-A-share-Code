package local

import (
	"fmt"
	"path/filepath"
)

type FuturesDayRecord struct {
	Date    string  `json:"date"`
	Open    float64 `json:"open"`
	High    float64 `json:"high"`
	Low     float64 `json:"low"`
	Close   float64 `json:"close"`
	Volume  int64   `json:"volume"`
	Amount  float64 `json:"amount"`
	Jiesuan float64 `json:"jiesuan"`
}

func FuturesDayFilePath(tdxPath, symbol string) string {
	return filepath.Join(tdxPath, "vipdoc", "ds", "lday", fmt.Sprintf("%s.day", symbol))
}

func ReadFuturesDayFile(tdxPath, symbol string) ([]FuturesDayRecord, error) {
	return decodeExtDay(FuturesDayFilePath(tdxPath, symbol), "扩展市场文件",
		func(f extDayFields) FuturesDayRecord {
			return FuturesDayRecord{
				Date: f.Date, Open: f.Open, High: f.High, Low: f.Low,
				Close: f.Close, Volume: f.Volume, Amount: f.Amount, Jiesuan: f.Jiesuan,
			}
		})
}
