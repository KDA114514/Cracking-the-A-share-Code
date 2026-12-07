package main

import (
	"encoding/json"
	"fmt"

	tdx "github.com/stock-analysis/tdxsource"
)

func dump(title string, v any, err error) {
	fmt.Println("=== " + title + " ===")
	if err != nil {
		fmt.Println("ERR:", err)
		return
	}
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(b))
}

func main() {
	for _, code := range []string{"00700", "700", "00941", "0941", "00005", "9988"} {
		q, err := tdx.GetExQuote(31, code)
		dump("GetExQuote market=31 code="+code, q, err)
	}

	k, err := tdx.GetExBars(4, 31, "00700", 0, 3)
	dump("GetExBars cat=4(日) market=31 code=00700", k, err)

	k2, err := tdx.GetExBars(4, 31, "700", 0, 3)
	dump("GetExBars cat=4 market=31 code=700", k2, err)

	inst, err := tdx.GetExInstruments(0, 5)
	dump("GetExInstruments(0,5)", inst, err)

	// 找港股 market=31 的前几只，看代码格式
	list, err := tdx.GetExQuoteList(31, 2, 0, 5)
	dump("GetExQuoteList market=31 cat=2", list, err)
}
