package protocol

import (
	"encoding/binary"
	"errors"
	"strconv"
	"strings"
)

func Uint16FromStr(s string) uint16 {
	n, _ := strconv.ParseUint(strings.TrimSpace(s), 10, 16)
	return uint16(n)
}

func Float64FromStr(s string) float64 {
	f, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return f
}

func IntFromStr(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

const (
	TypeBlockMeta uint16 = 0x02C5
	TypeBlockInfo uint16 = 0x06B9

	BlockFileZS = "block_zs.dat"
	BlockFileGN = "block_gn.dat"
	BlockFileFG = "block_fg.dat"
	BlockFileHY = "block_hy.dat"
	BlockFile   = "block.dat"

	FileTdxHy = "tdxhy.cfg"

	BlockChunk = 0x7530
)

const (
	ReportZHB = "zhb.zip"

	FileTdxZs   = "tdxzs.cfg"
	FileTdxZs3  = "tdxzs3.cfg"
	FileTdxDsZs = "tdxdszs.cfg"
	FileTdxBk   = "tdxbk.cfg"
	FileIncon   = "incon.dat"
	FileHsPy    = "hspy.dat"
)

type TdxZs struct {
	Name    string
	Code    string
	Type    uint16
	SubType uint16
	Ref     string
}

func ParseTdxZs(data []byte) []*TdxZs {
	lines := strings.Split(string(GBKToUTF8(data)), "\n")
	out := make([]*TdxZs, 0, len(lines))
	for _, ln := range lines {
		ln = strings.TrimRight(ln, "\r")
		if ln == "" || strings.HasPrefix(ln, "#") {
			continue
		}
		f := strings.Split(ln, "|")
		if len(f) < 2 || f[0] == "" || f[1] == "" {
			continue
		}
		zs := &TdxZs{Name: f[0], Code: f[1]}
		if len(f) >= 3 {
			zs.Type = Uint16FromStr(f[2])
		}
		if len(f) >= 4 {
			zs.SubType = Uint16FromStr(f[3])
		}
		if len(f) >= 6 {
			zs.Ref = f[5]
		}
		out = append(out, zs)
	}
	return out
}

func FillBlockIndex(blocks []*Block, zs []*TdxZs) int {
	m := make(map[string]string, len(zs))
	for _, z := range zs {
		m[z.Name] = z.Code
	}
	n := 0
	for _, b := range blocks {
		if code, ok := m[b.Name]; ok {
			b.Index = code
			n++
		}
	}
	return n
}

type BlockMetaResp struct{ Size uint32 }

type BlockInfoResp struct{ Data []byte }

type Block struct {
	Name  string
	Index string
	Type  uint16
	Codes []string
}

type block struct{}

var MBlock block

func (block) FrameMeta(file string) *Frame {
	data := make([]byte, 0x2a-2)
	copy(data, file)
	return &Frame{Control: Control01, Type: TypeBlockMeta, Data: data}
}

func (block) FrameInfo(start, size uint32, file string) *Frame {
	data := make([]byte, 8+0x6e-10)
	binary.LittleEndian.PutUint32(data[0:4], start)
	binary.LittleEndian.PutUint32(data[4:8], size)
	copy(data[8:], file)
	return &Frame{Control: Control01, Type: TypeBlockInfo, Data: data}
}

func (block) DecodeMeta(bs []byte) (*BlockMetaResp, error) {
	if len(bs) < 4 {
		return nil, errors.New("block meta 数据不足")
	}
	return &BlockMetaResp{Size: Uint32(bs[:4])}, nil
}

func (block) DecodeInfo(bs []byte) (*BlockInfoResp, error) {
	if len(bs) < 4 {
		return &BlockInfoResp{Data: nil}, nil
	}
	return &BlockInfoResp{Data: bs[4:]}, nil
}

type TdxHy struct {
	Market uint8
	Code   string
	TdxHy  string
	SwHy   string
}

func ParseTdxHy(data []byte) []*TdxHy {
	lines := strings.Split(string(data), "\n")
	out := make([]*TdxHy, 0, len(lines))
	for _, ln := range lines {
		ln = strings.TrimRight(ln, "\r")
		if ln == "" {
			continue
		}
		f := strings.Split(ln, "|")
		if len(f) < 3 || len(f[0]) == 0 {
			continue
		}
		hy := &TdxHy{Market: uint8(f[0][0] - '0'), Code: f[1], TdxHy: f[2]}
		if len(f) >= 6 {
			hy.SwHy = f[5]
		} else {
			hy.SwHy = f[len(f)-1]
		}
		out = append(out, hy)
	}
	return out
}

func ParseBlockFile(data []byte) []*Block {
	if len(data) < 386 {
		return nil
	}
	pos := 384
	num := int(Uint16(data[pos : pos+2]))
	pos += 2
	out := make([]*Block, 0, num)
	for i := 0; i < num; i++ {
		if pos+13 > len(data) {
			break
		}
		name := strings.TrimRight(string(GBKToUTF8(data[pos:pos+9])), "\x00")
		pos += 9
		stockCount := int(Uint16(data[pos : pos+2]))
		blockType := Uint16(data[pos+2 : pos+4])
		pos += 4
		begin := pos
		codes := make([]string, 0, stockCount)
		for j := 0; j < stockCount; j++ {
			if pos+7 > len(data) {
				break
			}
			c := strings.TrimRight(string(data[pos:pos+7]), "\x00")
			if c != "" {
				codes = append(codes, c)
			}
			pos += 7
		}
		pos = begin + 400*7
		out = append(out, &Block{Name: name, Type: blockType, Codes: codes})
	}
	return out
}
