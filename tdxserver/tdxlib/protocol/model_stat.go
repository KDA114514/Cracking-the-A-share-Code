package protocol

import "strings"

const (
	FileTdxStat  = "tdxstat.cfg"
	FileTdxStat2 = "tdxstat2.cfg"
)

type TdxStat struct {
	Market uint8
	Code   string
	Date   string

	PETTM     float64
	TrendDays int
	ChangePct float64
	PEStatic  float64
	DivYield  float64

	Chg5   float64
	Chg10  float64
	Chg20  float64
	Chg60  float64
	ChgYTD float64

	Fields []string
}

type TdxStat2 struct {
	Market     uint8
	Code       string
	Date       string
	BlockIndex string

	Amount     float64
	AmountPrev float64
	IPOPrice   float64
	High52W    float64
	Low52W     float64

	Fields []string
}

func splitStatLines(data []byte) []string {
	return strings.Split(string(GBKToUTF8(data)), "\n")
}

func field(f []string, i int) string {
	if i < len(f) {
		return f[i]
	}
	return ""
}

func ParseTdxStat(data []byte) []*TdxStat {
	lines := splitStatLines(data)
	out := make([]*TdxStat, 0, len(lines))
	for _, ln := range lines {
		ln = strings.TrimRight(ln, "\r")
		if ln == "" || strings.HasPrefix(ln, "#") {
			continue
		}
		f := strings.Split(ln, "|")
		if len(f) < 5 || f[1] == "" {
			continue
		}
		out = append(out, &TdxStat{
			Market:    uint8(Uint16FromStr(f[0])),
			Code:      f[1],
			Date:      field(f, 4),
			PETTM:     Float64FromStr(field(f, 3)),
			TrendDays: IntFromStr(field(f, 5)),
			ChangePct: Float64FromStr(field(f, 6)),
			PEStatic:  Float64FromStr(field(f, 9)),
			DivYield:  Float64FromStr(field(f, 10)),
			Chg5:      Float64FromStr(field(f, 28)),
			Chg10:     Float64FromStr(field(f, 30)),
			Chg20:     Float64FromStr(field(f, 18)),
			Chg60:     Float64FromStr(field(f, 20)),
			ChgYTD:    Float64FromStr(field(f, 21)),
			Fields:    f,
		})
	}
	return out
}

func ParseTdxStat2(data []byte) []*TdxStat2 {
	lines := splitStatLines(data)
	out := make([]*TdxStat2, 0, len(lines))
	for _, ln := range lines {
		ln = strings.TrimRight(ln, "\r")
		if ln == "" || strings.HasPrefix(ln, "#") {
			continue
		}
		f := strings.Split(ln, "|")
		if len(f) < 14 || f[1] == "" {
			continue
		}
		out = append(out, &TdxStat2{
			Market:     uint8(Uint16FromStr(f[0])),
			Code:       f[1],
			Date:       field(f, 2),
			BlockIndex: field(f, 13),
			Amount:     Float64FromStr(field(f, 3)),
			AmountPrev: Float64FromStr(field(f, 5)),
			IPOPrice:   Float64FromStr(field(f, 16)),
			High52W:    Float64FromStr(field(f, 17)),
			Low52W:     Float64FromStr(field(f, 18)),
			Fields:     f,
		})
	}
	return out
}

func StockBlockIndex(stats []*TdxStat2) map[string]string {
	m := make(map[string]string, len(stats))
	for _, s := range stats {
		if s.BlockIndex != "" {
			m[s.Code] = s.BlockIndex
		}
	}
	return m
}
