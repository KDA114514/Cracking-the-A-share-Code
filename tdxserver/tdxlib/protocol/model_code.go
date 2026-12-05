package protocol

import (
	"errors"
	"fmt"
)

type CodeResp struct {
	Count uint16
	List  []*Code
}

type Code struct {
	Name      string
	Code      string
	Multiple  uint16
	Decimal   int8
	LastPrice float64
}

func (c *Code) String() string {
	return fmt.Sprintf("%s(%s)", c.Code, c.Name)
}

type code struct{}

func (code) Frame(exchange Exchange, start uint16) *Frame {
	return &Frame{
		Control: Control01,
		Type:    TypeCode,
		Data:    []byte{exchange.Uint8(), 0x0, uint8(start), uint8(start >> 8)},
	}
}

func (code) Decode(bs []byte) (*CodeResp, error) {

	if len(bs) < 2 {
		return nil, errors.New("数据长度不足")
	}

	resp := &CodeResp{
		Count: Uint16(bs[:2]),
	}
	bs = bs[2:]

	for i := uint16(0); i < resp.Count; i++ {
		sec := &Code{
			Code:      string(bs[:6]),
			Multiple:  Uint16(bs[6:8]),
			Name:      string(GBKToUTF8(bs[8:16])),
			Decimal:   int8(bs[20]),
			LastPrice: getVolume2(Uint32(bs[21:25])),
		}
		bs = bs[29:]
		resp.List = append(resp.List, sec)
	}

	return resp, nil

}
