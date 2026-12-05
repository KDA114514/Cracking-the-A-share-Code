package protocol

import (
	"encoding/binary"
)

const (
	TypeCompanyCat     uint16 = 0x02CF
	TypeCompanyContent uint16 = 0x02D0
)

type CompanyCategory struct {
	Name     string `json:"name"`
	Filename string `json:"filename"`
	Start    uint32 `json:"start"`
	Length   uint32 `json:"length"`
}

type companyCat struct{}
type companyContent struct{}

var (
	MCompanyCat     companyCat
	MCompanyContent companyContent
)

func (companyCat) Frame(market uint8, code string) *Frame {
	data := make([]byte, 12)
	binary.LittleEndian.PutUint16(data[0:2], uint16(market))
	copy(data[2:8], code)
	return &Frame{Control: Control01, Type: TypeCompanyCat, Data: data}
}

func (companyCat) Decode(bs []byte) ([]CompanyCategory, error) {
	if len(bs) < 2 {
		return nil, nil
	}
	num := int(Uint16(bs[0:2]))
	pos := 2
	out := make([]CompanyCategory, 0, num)
	for i := 0; i < num; i++ {
		if pos+152 > len(bs) {
			break
		}
		name := decodeGBKName(bs[pos : pos+64])
		filename := cutAtNull(bs[pos+64 : pos+144])
		start := Uint32(bs[pos+144 : pos+148])
		length := Uint32(bs[pos+148 : pos+152])
		pos += 152
		out = append(out, CompanyCategory{Name: name, Filename: filename, Start: start, Length: length})
	}
	return out, nil
}

func cutAtNull(b []byte) string {
	if i := indexByte(b, 0); i >= 0 {
		b = b[:i]
	}
	return string(b)
}

func decodeGBKName(b []byte) string {
	if i := indexByte(b, 0); i >= 0 {
		b = b[:i]
	}
	return string(GBKToUTF8(b))
}

func indexByte(b []byte, c byte) int {
	for i := range b {
		if b[i] == c {
			return i
		}
	}
	return -1
}

func (companyContent) Frame(market uint8, code, filename string, start, length uint32) *Frame {
	data := make([]byte, 102)
	binary.LittleEndian.PutUint16(data[0:2], uint16(market))
	copy(data[2:8], code)
	copy(data[10:90], filename)
	binary.LittleEndian.PutUint32(data[90:94], start)
	binary.LittleEndian.PutUint32(data[94:98], length)
	return &Frame{Control: Control01, Type: TypeCompanyContent, Data: data}
}

func (companyContent) Decode(bs []byte) (string, error) {
	if len(bs) < 12 {
		return "", nil
	}
	length := int(Uint16(bs[10:12]))
	end := 12 + length
	if end > len(bs) {
		end = len(bs)
	}
	return string(GBKToUTF8(bs[12:end])), nil
}
