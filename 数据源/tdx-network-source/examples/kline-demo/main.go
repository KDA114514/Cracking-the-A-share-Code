// 最小示例：连通达信行情服务器取日线和盘口。
//
// 运行：cd examples/kline-demo && go run .
package main

import (
	"encoding/json"
	"fmt"
	"log"

	tdx "github.com/stock-analysis/tdxsource"
)

func main() {
	// 1) 日线：最近 5 根（start=0 表示从最新往前数）
	klines, err := tdx.GetKline("600000", tdx.KlineDay, 0, 5)
	if err != nil {
		log.Fatalf("GetKline 失败: %v", err)
	}
	fmt.Println("=== 600000 日线（最近 5 根）===")
	for _, k := range klines {
		fmt.Printf("%s  O=%.2f H=%.2f L=%.2f C=%.2f  Vol=%d\n",
			k.Time, k.Open, k.High, k.Low, k.Close, k.Volume)
	}

	// 2) 盘口五档
	quotes, err := tdx.GetQuote("600000", "000001")
	if err != nil {
		log.Fatalf("GetQuote 失败: %v", err)
	}
	b, _ := json.MarshalIndent(quotes, "", "  ")
	fmt.Println("=== 盘口 ===")
	fmt.Println(string(b))
}
