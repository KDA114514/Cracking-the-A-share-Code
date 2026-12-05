package protocol

import "strings"


type TdxBk struct {
	Short string
	Full  string
}

func ParseTdxBk(data []byte) []*TdxBk {
	lines := strings.Split(string(GBKToUTF8(data)), "\n")
	out := make([]*TdxBk, 0, len(lines))
	for _, ln := range lines {
		ln = strings.TrimRight(ln, "\r")
		if ln == "" || strings.HasPrefix(ln, "#") {
			continue
		}
		f := strings.Split(ln, "|")
		if len(f) < 3 || f[1] == "" || f[2] == "" {
			continue
		}
		out = append(out, &TdxBk{Short: f[1], Full: f[2]})
	}
	return out
}

func FillBlockIndexAlias(blocks []*Block, zs []*TdxZs, bk []*TdxBk) int {
	nameToCode := make(map[string]string, len(zs))
	for _, z := range zs {
		nameToCode[z.Name] = z.Code
	}
	shortToFull := make(map[string]string, len(bk))
	for _, b := range bk {
		shortToFull[b.Short] = b.Full
	}
	n := 0
	for _, blk := range blocks {
		code, ok := nameToCode[blk.Name]
		if !ok {
			if full, has := shortToFull[blk.Name]; has {
				code, ok = nameToCode[full]
			}
		}
		if ok {
			blk.Index = code
			n++
		}
	}
	return n
}
