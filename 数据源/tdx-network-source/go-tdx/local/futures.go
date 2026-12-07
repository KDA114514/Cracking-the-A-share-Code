// 通达信扩展市场(期货)日线解析
//
// 期货/外汇日线文件存储在：
//   {TDX_PATH}/vipdoc/ds/lday/{market}#{code}.day
//
// 二进制结构（32字节/条，Little Endian）：
//   tdxpy TdxExHqDailyBarReader 格式：<IffffIIf
//   Offset  Size  Field       Type     Notes
//   0       4     Date        uint32   YYYYMMDD
//   4       4     Open        float32  直接量（非×100）
//   8       4     High        float32
//   12      4     Low         float32
//   16      4     Close       float32
//   20      4     Amount      float32  存为 uint32 bits，需 reinterpret
//   24      4     Volume      uint32
//   28      4     Jiesuan     float32  结算价
//
// 市场编码：28#=郑商所 29#=大商所 30#=上期所 47#=中金所 66#=广期所
package local

import (
	"fmt"
	"path/filepath"
)

// FuturesDayRecord 期货日线数据点
type FuturesDayRecord struct {
	Date    string  `json:"date"` // YYYY-MM-DD
	Open    float64 `json:"open"`
	High    float64 `json:"high"`
	Low     float64 `json:"low"`
	Close   float64 `json:"close"`
	Volume  int64   `json:"volume"`  // 成交量(手)
	Amount  float64 `json:"amount"`  // 成交额(元)
	Jiesuan float64 `json:"jiesuan"` // 结算价
}

// FuturesDayFilePath 构建期货日线文件路径
// {tdx_path}/vipdoc/ds/lday/{market}#{code}.day
func FuturesDayFilePath(tdxPath, symbol string) string {
	// symbol 格式: "30#RBL8" (市场#代码)
	return filepath.Join(tdxPath, "vipdoc", "ds", "lday", fmt.Sprintf("%s.day", symbol))
}

// ReadFuturesDayFile 读取扩展市场日线数据（期货/外汇/宏观）
// tdxPath: 通达信安装目录
// symbol: 代码，格式如 "30#RBL8" 或 "10#USDCNY"
func ReadFuturesDayFile(tdxPath, symbol string) ([]FuturesDayRecord, error) {
	return decodeExtDay(FuturesDayFilePath(tdxPath, symbol), "扩展市场文件",
		func(f extDayFields) FuturesDayRecord {
			return FuturesDayRecord{
				Date: f.Date, Open: f.Open, High: f.High, Low: f.Low,
				Close: f.Close, Volume: f.Volume, Amount: f.Amount, Jiesuan: f.Jiesuan,
			}
		})
}
