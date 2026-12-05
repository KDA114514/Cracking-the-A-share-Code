package local

import (
	"path/filepath"
)

var dayMarkets = []string{"sh", "sz", "bj"}

type Reader struct {
	TDXPath string
}

func NewReader(tdxPath string) *Reader {
	return &Reader{TDXPath: tdxPath}
}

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

func (r *Reader) TDXPathExists() bool {
	return HasDayFiles(r.DayFileCounts())
}

func HasDayFiles(counts map[string]int) bool {
	for _, n := range counts {
		if n > 0 {
			return true
		}
	}
	return false
}
