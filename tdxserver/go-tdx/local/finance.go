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

type GpcwIndexEntry struct {
	Code   string
	Offset uint32
}

type GpcwHeader struct {
	Flag            uint16
	RawDate         [8]byte
	TotalIndexCount uint16
	IndexRecSz      uint16
	RecCount        uint32
	ReportSz        uint32
	ReportPeriod    string
	ReportDate      uint32
}

type GpcwData struct {
	Header  GpcwHeader
	Index   []GpcwIndexEntry
	Records map[string][]float64
}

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

func readGpcwIndex(data []byte, header GpcwHeader) ([]GpcwIndexEntry, error) {
	totalCount := int(header.TotalIndexCount)
	if totalCount <= 0 || totalCount > 100000 {
		return nil, fmt.Errorf("gpcw 索引总数无效: %d", totalCount)
	}

	recSize := 11
	idxOffset := 20

	entries := make([]GpcwIndexEntry, 0, totalCount)

	for i := 0; i < totalCount; i++ {
		start := idxOffset + i*recSize
		if start+recSize > len(data) {
			break
		}
		rec := data[start : start+recSize]
		code := strings.TrimRight(string(rec[:6]), "\x00")
		code = strings.TrimSpace(code)
		if code == "" || len(code) != 6 {
			continue
		}
		offset := binary.LittleEndian.Uint32(rec[7:11])
		entries = append(entries, GpcwIndexEntry{Code: code, Offset: offset})
	}

	return entries, nil
}

func calcPerStockFloats(entries []GpcwIndexEntry) int {
	if len(entries) < 2 {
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

	first := entries[0].Offset
	last := entries[len(entries)-1].Offset
	totalDataLen := int(last - first)
	if totalDataLen > 0 {
		return totalDataLen / 4 / len(entries)
	}

	return 0
}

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

	header.ReportPeriod = GetGpcwReportPeriod(filePath)

	entries, err := readGpcwIndex(data, header)
	if err != nil {
		return nil, fmt.Errorf("解析 gpcw 索引失败: %w", err)
	}

	perStockFloats := calcPerStockFloats(entries)

	if perStockFloats <= 0 && len(entries) >= 1 {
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

func GpcwFilePaths(tdxPath string) ([]string, error) {
	cwDir := filepath.Join(tdxPath, "vipdoc", "cw")
	matches, err := filepath.Glob(filepath.Join(cwDir, "gpcw*.dat"))
	if err != nil {
		return nil, err
	}
	sort.Sort(sort.Reverse(sort.StringSlice(matches)))
	return matches, nil
}

func ReadFinanceWithFields(tdxPath, code string, positions ...int) (map[string]float64, error) {
	vals, err := ReadFinanceFile(tdxPath, code)
	if err != nil {
		return nil, err
	}
	return ValuesToMap(vals, positions...), nil
}

func ReadFinanceFile(tdxPath, code string) ([]float64, error) {
	files, err := GpcwFilePaths(tdxPath)
	if err != nil {
		return nil, fmt.Errorf("查找 gpcw 文件失败: %w", err)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("未找到 gpcw 文件: %s/vipdoc/cw/gpcw*.dat", tdxPath)
	}

	cleanCode := tdxsource.CleanCode(code)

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

	perStockFloats := calcPerStockFloats(entries)
	if perStockFloats <= 0 && len(entries) >= 1 {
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

func ReadAllFinance(tdxPath string) (map[string][]float64, error) {
	files, err := GpcwFilePaths(tdxPath)
	if err != nil {
		return nil, fmt.Errorf("查找 gpcw 文件失败: %w", err)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("未找到 gpcw 文件")
	}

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

func GetGpcwReportPeriod(filename string) string {
	base := filepath.Base(filename)
	base = strings.TrimPrefix(base, "gpcw")
	base = strings.TrimSuffix(base, ".dat")
	return base
}

type MultiPeriodField struct {
	ReportDate string
	Value      float64
}
