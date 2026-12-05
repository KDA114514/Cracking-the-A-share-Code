// 通达信本地数据统一入口
//
// 提供与 mootdx.reader.Reader 类似的一站式接口，
// 根据数据类型自动选择对应的解析器。
package local

import (
	"path/filepath"
)

// dayMarkets 日线数据所在市场目录（vipdoc/<market>/lday/*.day）
var dayMarkets = []string{"sh", "sz", "bj"}

// Reader 通达信本地数据读取器（定位通达信安装目录、校验其 vipdoc 数据可用性）
// 用法：
//
//	reader := local.NewReader("/path/to/tdx")
//	ok := reader.TDXPathExists()
type Reader struct {
	TDXPath string // 通达信安装根目录
}

// NewReader 创建通达信本地数据读取器
// tdxPath: 通达信安装目录（例如：D:/new_tdx64）
func NewReader(tdxPath string) *Reader {
	return &Reader{TDXPath: tdxPath}
}

// DayFileCounts 统计各市场 vipdoc/<market>/lday 下的 .day 文件数
//
// 回答的是「这个路径里到底有没有日线数据」：目录存在但一个 .day 都没有
// 说明是装了通达信却没下载盘后数据，读出来是空序列，不该报告为可用。
// 返回的 map 恒定包含 sh/sz/bj 三个键（无数据时为 0），调用方不必再判 key 是否存在。
func (r *Reader) DayFileCounts() map[string]int {
	counts := make(map[string]int, len(dayMarkets))
	for _, market := range dayMarkets {
		counts[market] = 0
		if r.TDXPath == "" {
			continue
		}
		files, err := filepath.Glob(filepath.Join(r.TDXPath, "vipdoc", market, "lday", "*.day"))
		if err != nil {
			continue
		}
		counts[market] = len(files)
	}
	return counts
}

// TDXPathExists 检查通达信路径是否有效
//
// 判据是「任一市场的 lday 目录下至少有一个 .day 文件」，而不是目录是否存在：
// 只有空目录时读出来是空序列，算不可用。原先只看 sh，只下载了深市数据的
// 机器会被误判为无效，故改为遍历 sh/sz/bj。
func (r *Reader) TDXPathExists() bool {
	return HasDayFiles(r.DayFileCounts())
}

// HasDayFiles 由**已经算好**的计数判断有没有日线数据
//
// 给调用方用：/tdx/local/check 既要返回各市场计数、又要判 valid，若直接调
// TDXPathExists() 会把 DayFileCounts() 的目录扫描做两遍（每次 3 个 Glob）。
func HasDayFiles(counts map[string]int) bool {
	for _, n := range counts {
		if n > 0 {
			return true
		}
	}
	return false
}
