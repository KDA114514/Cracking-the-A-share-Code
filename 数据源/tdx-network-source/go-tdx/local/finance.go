// 通达信财务数据 gpcw.dat 解析
//
// gpcw.dat 文件格式（通达信财务数据）：
//
//	参考 mootdx 源码: <1hI1H3L header, <6s1c1L index entry
//
//	文件名: gpcwYYYYMMDD.dat
//	格式:
//	  Header (20 bytes):
//	    [0:2]  uint16 LE: flag (通常为1)
//	    [2:6]  uint32 LE: report_date (YYYYMMDD)
//	    [6:8]  uint16 LE: total_index_count (索引条目总数，如5512)
//	    [8:10] uint16 LE: 保留/未使用
//	    [10:12] uint16 LE: index_rec_size (=11)
//	    [12:16] uint32 LE: rec_count (旧格式，已废弃)
//	    [16:20] uint32 LE: report_sz (每只股票数据字节数，常为0需要推算)
//	  Index Section (total_index_count * index_rec_size bytes):
//	    [0:6]  ASCII: 股票代码 (6位)
//	    [6:7]  byte: 分隔符
//	    [7:11] uint32 LE: 数据偏移 (绝对文件偏移!)
//	  Data Section:
//	    按股票存储的财务数据，由索引中的绝对偏移指向
package local

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/stock-analysis/tdxsource"
)

// GpcwIndexEntry gpcw.dat 索引条目
type GpcwIndexEntry struct {
	Code   string // 股票代码
	Offset uint32 // 数据偏移
}

// GpcwHeader gpcw.dat 文件头 (20 bytes)
type GpcwHeader struct {
	Flag            uint16  // [0:2] 标志位(1)
	RawDate         [8]byte // [2:10] raw bytes
	TotalIndexCount uint16  // [6:8] 索引条目总数（实际股票数）
	IndexRecSz      uint16  // [10:12] 索引记录大小(=11)
	RecCount        uint32  // [12:16] 旧版rec_count（已废弃）
	ReportSz        uint32  // [16:20] 每只股票数据字节数(常为0)
	ReportPeriod    string  // 从文件名提取 YYYYMMDD
	ReportDate      uint32  // 从文件头提取的报告日期 YYYYMMDD
}

// GpcwData gpcw.dat 解析结果
type GpcwData struct {
	Header  GpcwHeader
	Index   []GpcwIndexEntry
	Records map[string][]float64 // code -> float32 values array
}

// readGpcwHeader 读取 20 字节文件头
func readGpcwHeader(data []byte) (GpcwHeader, error) {
	if len(data) < 20 {
		return GpcwHeader{}, fmt.Errorf("gpcw 文件头过短: %d bytes", len(data))
	}
	h := GpcwHeader{
		Flag:            binary.LittleEndian.Uint16(data[0:2]),
		ReportDate:      binary.LittleEndian.Uint32(data[2:6]),
		TotalIndexCount: binary.LittleEndian.Uint16(data[6:8]),
		IndexRecSz:      binary.LittleEndian.Uint16(data[10:12]),
		RecCount:        binary.LittleEndian.Uint32(data[12:16]),
		ReportSz:        binary.LittleEndian.Uint32(data[16:20]),
	}
	copy(h.RawDate[:], data[2:10])
	return h, nil
}

// readGpcwIndex 读取 GPCW 索引区
//
// 索引条目格式: 6字节代码 + 1字节分隔 + 4字节绝对offset
// 总数由 header.TotalIndexCount 决定
// offset 是绝对文件偏移，不需要加 data_start
func readGpcwIndex(data []byte, header GpcwHeader) ([]GpcwIndexEntry, error) {
	totalCount := int(header.TotalIndexCount)
	if totalCount <= 0 || totalCount > 100000 {
		return nil, fmt.Errorf("gpcw 索引总数无效: %d", totalCount)
	}

	recSize := 11 // 固定 11 字节: 6(code) + 1(sep) + 4(offset)
	idxOffset := 20

	entries := make([]GpcwIndexEntry, 0, totalCount)

	for i := 0; i < totalCount; i++ {
		start := idxOffset + i*recSize
		if start+recSize > len(data) {
			break
		}
		rec := data[start : start+recSize]
		// 6字节股票代码
		code := strings.TrimRight(string(rec[:6]), "\x00")
		code = strings.TrimSpace(code)
		if code == "" || len(code) != 6 {
			continue
		}
		// 4字节绝对文件偏移 (相对于文件开头，不用加 data_start)
		offset := binary.LittleEndian.Uint32(rec[7:11])
		entries = append(entries, GpcwIndexEntry{Code: code, Offset: offset})
	}

	return entries, nil
}

// calcPerStockFloats 从索引条目计算每只股票的 float32 数量
// 方法：取所有相邻条目 offset 差值的最小值 / 4
// offset 是绝对文件偏移，差值计算正确
// fallback: 用数据区总字节 / 条目数 / 4
func calcPerStockFloats(entries []GpcwIndexEntry) int {
	if len(entries) < 2 {
		// 只有一条或空，无法计算
		return 0
	}

	minDiff := uint32(0xFFFFFFFF)
	for i := 1; i < len(entries); i++ {
		diff := entries[i].Offset - entries[i-1].Offset
		if diff > 0 && diff < minDiff {
			minDiff = diff
		}
	}

	if minDiff > 0 && minDiff < 0xFFFFFFFF {
		return int(minDiff) / 4
	}

	// fallback
	first := entries[0].Offset
	last := entries[len(entries)-1].Offset
	totalDataLen := int(last - first)
	if totalDataLen > 0 {
		return totalDataLen / 4 / len(entries)
	}

	return 0
}

// readStockData 读取单只股票的财务数据
// offset 是绝对文件偏移（从文件开头算起）
func readStockData(data []byte, offset uint32, numFloatFields int) []float64 {
	absOffset := int(offset)
	if absOffset+4 > len(data) {
		return nil
	}

	maxRead := len(data) - absOffset
	maxFloats := maxRead / 4
	if numFloatFields > 0 && numFloatFields < maxFloats {
		maxFloats = numFloatFields
	}

	values := make([]float64, 0, maxFloats)
	for i := 0; i < maxFloats; i++ {
		pos := absOffset + i*4
		if pos+4 > len(data) {
			break
		}
		f := math.Float32frombits(binary.LittleEndian.Uint32(data[pos : pos+4]))
		values = append(values, float64(f))
	}

	return values
}

// ReadGpcwFile 读取 gpcw.dat 文件
// numFloatFields: 每个股票读取的 float32 数量（0=读取全部）
func ReadGpcwFile(filePath string, numFloatFields int) (*GpcwData, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("读取 gpcw 文件失败 %s: %w", filePath, err)
	}

	if len(data) < 20 {
		return nil, fmt.Errorf("gpcw 文件过短: %d bytes", len(data))
	}

	header, err := readGpcwHeader(data)
	if err != nil {
		return nil, fmt.Errorf("解析 gpcw 文件头失败: %w", err)
	}

	// 提取报告期从文件名
	header.ReportPeriod = GetGpcwReportPeriod(filePath)

	// 读取索引（使用 TotalIndexCount 获取全部条目）
	entries, err := readGpcwIndex(data, header)
	if err != nil {
		return nil, fmt.Errorf("解析 gpcw 索引失败: %w", err)
	}

	// 每只股票正确的字段数：从索引 offset 差值计算
	perStockFloats := calcPerStockFloats(entries)

	if perStockFloats <= 0 && len(entries) >= 1 {
		// 单条目等极端情况（如 gpcw19891231.dat 仅含 1 只股票），
		// 差值法失效；用「文件尾 - 首个 offset」推算
		tail := len(data) - int(entries[0].Offset)
		if tail > 0 && tail%4 == 0 {
			perStockFloats = tail / 4
		}
	}

	if perStockFloats <= 0 {
		return nil, fmt.Errorf("gpcw 每只股票的字段数无效: %d", perStockFloats)
	}
	fieldsPerStock := numFloatFields
	if fieldsPerStock <= 0 || fieldsPerStock > perStockFloats {
		fieldsPerStock = perStockFloats
	}

	// 读取每只股票的数据
	reports := make(map[string][]float64, len(entries))
	for _, entry := range entries {
		values := readStockData(data, entry.Offset, fieldsPerStock)
		if len(values) > 0 {
			reports[entry.Code] = values
		} else {
			reports[entry.Code] = []float64{}
		}
	}

	return &GpcwData{
		Header:  header,
		Index:   entries,
		Records: reports,
	}, nil
}

// GpcwFilePaths 获取所有 gpcw 文件路径（按日期降序）
func GpcwFilePaths(tdxPath string) ([]string, error) {
	cwDir := filepath.Join(tdxPath, "vipdoc", "cw")
	matches, err := filepath.Glob(filepath.Join(cwDir, "gpcw*.dat"))
	if err != nil {
		return nil, err
	}
	sort.Sort(sort.Reverse(sort.StringSlice(matches)))
	return matches, nil
}

// ReadFinanceWithFields 读取单只股票财务数据，返回带字段名的 map
// tdxPath: 通达信安装目录
// code: 6位股票代码
// positions: 可选，只返回指定位置的字段（nil=返回全部）
func ReadFinanceWithFields(tdxPath, code string, positions ...int) (map[string]float64, error) {
	vals, err := ReadFinanceFile(tdxPath, code)
	if err != nil {
		return nil, err
	}
	return ValuesToMap(vals, positions...), nil
}

// ReadFinanceFile 读取指定股票的财务数据
// 返回 raw float32 值数组
func ReadFinanceFile(tdxPath, code string) ([]float64, error) {
	files, err := GpcwFilePaths(tdxPath)
	if err != nil {
		return nil, fmt.Errorf("查找 gpcw 文件失败: %w", err)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("未找到 gpcw 文件: %s/vipdoc/cw/gpcw*.dat", tdxPath)
	}

	cleanCode := tdxsource.CleanCode(code)

	// 尝试最新的非空文件
	for _, f := range files {
		info, err := os.Stat(f)
		if err != nil || info.Size() < 100 {
			continue
		}
		vals, err := readOneStockFinance(f, cleanCode)
		if err != nil {
			continue
		}
		return vals, nil
	}

	return nil, fmt.Errorf("未找到股票 %s 的财务数据", code)
}

// readOneStockFinance 从 gpcw 文件中读取单只股票的财务数据（轻量版）
// 只读取索引和目标股票的数据，避免加载全部股票到内存
func readOneStockFinance(filePath, code string) ([]float64, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	if len(data) < 20 {
		return nil, fmt.Errorf("文件过短")
	}

	header, err := readGpcwHeader(data)
	if err != nil {
		return nil, err
	}

	entries, err := readGpcwIndex(data, header)
	if err != nil {
		return nil, err
	}

	// 每只股票的字段数：从索引 offset 差值计算
	perStockFloats := calcPerStockFloats(entries)
	if perStockFloats <= 0 && len(entries) >= 1 {
		// 单条目 fallback：用「文件尾 - 首个 offset」推算（同 ReadGpcwFile）
		tail := len(data) - int(entries[0].Offset)
		if tail > 0 && tail%4 == 0 {
			perStockFloats = tail / 4
		}
	}
	if perStockFloats <= 0 {
		return nil, fmt.Errorf("无法计算每只股票的字段数: %d", perStockFloats)
	}

	for _, entry := range entries {
		if entry.Code == code {
			vals := readStockData(data, entry.Offset, perStockFloats)
			if len(vals) == 0 {
				return nil, fmt.Errorf("股票 %s 数据为空", code)
			}
			return vals, nil
		}
	}

	return nil, fmt.Errorf("未找到股票 %s", code)
}

// ReadAllFinance 读取所有股票的财务数据（优先使用最新有数据的年报文件）
// 年报 ROE 是全年数据可直接使用；季报/半年报 ROE 是单季值，不能直接比较
func ReadAllFinance(tdxPath string) (map[string][]float64, error) {
	files, err := GpcwFilePaths(tdxPath)
	if err != nil {
		return nil, fmt.Errorf("查找 gpcw 文件失败: %w", err)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("未找到 gpcw 文件")
	}

	// 优先找有数据的年报(1231)文件，年报 ROE 是全年数据无需年化
	// files 已按文件名降序排列（最新在前）
	for _, f := range files {
		if !strings.Contains(f, "1231") {
			continue
		}
		info, err := os.Stat(f)
		if err != nil || info.Size() < 100 {
			continue
		}
		gpcw, err := ReadGpcwFile(f, 0)
		if err != nil {
			continue
		}
		return gpcw.Records, nil
	}

	// 兜底：无有效年报时用最新有数据的文件
	for _, f := range files {
		info, err := os.Stat(f)
		if err != nil || info.Size() < 100 {
			continue
		}
		gpcw, err := ReadGpcwFile(f, 0)
		if err != nil {
			continue
		}
		return gpcw.Records, nil
	}

	return nil, fmt.Errorf("未找到有效的 gpcw 文件")
}

// LatestGpcwFile 获取最新的 gpcw 文件路径
func LatestGpcwFile(tdxPath string) (string, error) {
	files, err := GpcwFilePaths(tdxPath)
	if err != nil {
		return "", err
	}
	if len(files) == 0 {
		return "", fmt.Errorf("未找到 gpcw 文件")
	}
	return files[0], nil
}

// GetGpcwReportPeriod 从文件名提取报告期
// gpcw20240930.dat -> 20240930
func GetGpcwReportPeriod(filename string) string {
	base := filepath.Base(filename)
	base = strings.TrimPrefix(base, "gpcw")
	base = strings.TrimSuffix(base, ".dat")
	return base
}

// MultiPeriodField 多期财务数据的单个字段（指定指标在多期报告中的值）
// 用于判断 ROE 连续3年等条件
type MultiPeriodField struct {
	ReportDate string  // 报告期 YYYYMMDD
	Value      float64 // 指标值
}
