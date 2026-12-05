// 通达信日线 .day 文件解析
//
// 二进制结构（32字节/条，Little Endian）：
//
//	Offset  Size  Field      Notes
//	0       4     Date       uint32 YYYYMMDD
//	4       4     Open       uint32 ×100 (个股/指数) 或 ×1000 (ETF)
//	8       4     High       uint32
//	12      4     Low        uint32
//	16      4     Close      uint32
//	20      4     Amount     float32 成交额(元)
//	24      4     Volume     uint32  成交量，单位 **股**（原样返回、不做换算）
//	28      4     Reserved   uint32
//
// ⚠️ Volume 是**股**，不是手 —— 与 **TDX 网络协议**（`tdx_network`，传的是手）相反。
// 依据：`go-qmt/constants.go` / `sync_qmt/dat_parser.rs` 写「QMT .DAT 原生手、×100 换算成股，
// 与历史数据（TDX .day 源，单位=股）保持一致」；且 `data/stock_daily` 在 QMT 切换前
// （2026-06，TDX 源）实测 `amount/(close*volume)=0.9999`。改这里前先读
// `services/utils/datasource/local_tdx.py::get_volume_unit`（声明同一条口径）。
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

// MarketType 市场类型
type MarketType int

const (
	MarketSH MarketType = iota // 上海
	MarketSZ                   // 深圳
	MarketBJ                   // 北京
)

// DayPriceDivisor 返回日线价格除数
// 参考 mootdx MooTdxDailyBarReader.SECURITY_COEFFICIENT:
//
//	A股: ×0.01 (÷100), B股: ×0.001 (÷1000), 指数: ×0.01
//	基金/债券: ×0.001 (÷1000)
func DayPriceDivisor(code string) float64 {
	clean := tdxsource.CleanCode(code)
	if len(clean) != 6 {
		return 100.0
	}
	// B 股: 900xxx(沪B) 200xxx(深B) → divisor=1000
	if strings.HasPrefix(clean, "900") || strings.HasPrefix(clean, "200") {
		return 1000.0
	}
	// 基金/ETF/LOF → divisor=1000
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

// DayFilePath 构建日线文件路径
// {tdx_path}/vipdoc/{market}/lday/{market}{code}.day
func DayFilePath(tdxPath, code string) string {
	market := detectMarket(code)
	clean := tdxsource.CleanCode(code)
	return filepath.Join(tdxPath, "vipdoc", market, "lday", fmt.Sprintf("%s%s.day", market, clean))
}

// ReadDayFile 读取通达信日线文件
// code: 股票代码（带或不带市场前缀均可）
// tdxPath: 通达信安装目录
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
	// 成交额 /100 只适用于基金（ETF/LOF）：B 股（900xxx/200xxx）与基金共用
	// divisor=1000，不能用它反推品类。修前 B 股 Amount 恒被缩小 100 倍。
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

		// 过滤无效数据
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

// detectMarket 根据证券代码判断通达信 vipdoc 目录名（sh / sz / bj）。
// 显式 .SH/.SZ/.BJ 后缀优先。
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
	// 未识别的前缀按深市兜底（通达信 vipdoc 默认布局）
	return "sz"
}
