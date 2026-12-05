// 通达信扩展市场日线解析（宏观数据专用）
//
// 扩展市场文件存储在：
//
//	{TDX_PATH}/vipdoc/ext/lday/{symbol}.day
//
// 二进制结构（32字节/条，Little Endian）：
//
//	tdxpy TdxExHqDailyBarReader 格式：<IffffIIf
//	Offset  Size  Field       Type     Notes
//	0       4     Date        uint32   YYYYMMDD
//	4       4     Open        float32  直接量（非×100）
//	8       4     High        float32
//	12      4     Low         float32
//	16      4     Close       float32
//	20      4     Amount      float32  存为 uint32 bits，需 reinterpret
//	24      4     Volume      uint32
//	28      4     Jiesuan     float32  结算价
package local

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

// ExtDayRecord 扩展市场日线数据点
type ExtDayRecord struct {
	Date    string  `json:"date"` // YYYY-MM-DD
	Open    float64 `json:"open"`
	High    float64 `json:"high"`
	Low     float64 `json:"low"`
	Close   float64 `json:"close"`
	Volume  int64   `json:"volume"`  // 成交量
	Amount  float64 `json:"amount"`  // 成交额
	Jiesuan float64 `json:"jiesuan"` // 结算价
}

// ExtDayFilePath 构建扩展市场日线文件路径
// 新通达信(v7+)宏观数据实测位置: {tdx_path}/vipdoc/ds/lday/{symbol}.day
func ExtDayFilePath(tdxPath, symbol string) string {
	return filepath.Join(tdxPath, "vipdoc", "ds", "lday", fmt.Sprintf("%s.day", symbol))
}

// extDayFields 是 vipdoc/ds/lday/*.day 的 32 字节定长记录（扩展日线与期货/外汇/宏观共用）。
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

// decodeExtDay 解析 32 字节 LE 定长记录：价格非正、日期越界的记录跳过；一条有效记录都没有则报错。
//
// 扩展日线（ReadExtDayFile）与期货/外汇/宏观（ReadFuturesDayFile）是**同一种文件格式**，
// 原实现逐行相同。两个导出入口按红线原样保留（兜底数据源与对账口径），只合并内部解码。
// label 决定错误文案（"扩展日线文件"/"扩展市场文件"），必须由调用方传。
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

		// 过滤无效数据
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

// ReadExtDayFile 读取扩展市场日线数据（宏观指标）
// tdxPath: 通达信安装目录
// symbol: 代码，格式如 "38#8_APCEX"（市场#品种）
func ReadExtDayFile(tdxPath, symbol string) ([]ExtDayRecord, error) {
	return decodeExtDay(ExtDayFilePath(tdxPath, symbol), "扩展日线文件",
		func(f extDayFields) ExtDayRecord {
			return ExtDayRecord{
				Date: f.Date, Open: f.Open, High: f.High, Low: f.Low,
				Close: f.Close, Volume: f.Volume, Amount: f.Amount, Jiesuan: f.Jiesuan,
			}
		})
}
