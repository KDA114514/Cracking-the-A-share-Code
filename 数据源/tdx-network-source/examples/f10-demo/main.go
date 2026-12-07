// F10 公司资料示例：取分类目录 + 某一分类的正文。
package main

import (
	"fmt"
	"os"

	tdx "github.com/stock-analysis/tdxsource"
)

func main() {
	const code = "600000"
	cats, err := tdx.GetCompanyCategories(code, 1) // 1=沪
	if err != nil {
		fmt.Println("GetCompanyCategories 失败:", err)
		os.Exit(1)
	}
	fmt.Printf("分类数: %d\n", len(cats))
	for _, c := range cats {
		fmt.Printf("- %s (file=%s, start=%d, len=%d)\n", c.Name, c.Filename, c.Start, c.Length)
	}
	if len(cats) == 0 {
		return
	}
	// 取第一个分类的完整内容（len 可能很大，这里取前 2000 字节）
	n := cats[0].Length
	if n > 2000 {
		n = 2000
	}
	body, err := tdx.GetCompanyContent(code, 1, cats[0].Filename, cats[0].Start, n)
	if err != nil {
		fmt.Println("GetCompanyContent 失败:", err)
		return
	}
	fmt.Printf("\n=== %s 正文（前 %d 字节）===\n%s\n", cats[0].Name, n, body)
}
