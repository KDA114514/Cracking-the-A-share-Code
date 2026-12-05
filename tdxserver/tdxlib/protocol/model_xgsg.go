package protocol

import "strings"

const FileXgsg = "xgsg.cfg"

type TdxXgsg struct {
	Market     uint8
	Code       string
	Date       string
	IssuePrice float64
	Name       string
	Fields     []string
}

func ParseXgsg(data []byte) []*TdxXgsg {
	lines := strings.Split(string(GBKToUTF8(data)), "\n")
	out := make([]*TdxXgsg, 0, len(lines))
	for _, ln := range lines {
		ln = strings.TrimRight(ln, "\r")
		if ln == "" || strings.HasPrefix(ln, "#") {
			continue
		}
		f := strings.Split(ln, "|")
		if len(f) < 15 || f[1] == "" {
			continue
		}
		out = append(out, &TdxXgsg{
			Market:     uint8(Uint16FromStr(f[0])),
			Code:       f[1],
			Date:       field(f, 2),
			IssuePrice: Float64FromStr(field(f, 3)),
			Name:       field(f, 14),
			Fields:     f,
		})
	}
	return out
}
