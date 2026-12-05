// 股票数量查询模型 — 按市场查询股票数量（CountResp，TypeCount 0x044E）。
package protocol

import "errors"

type CountResp struct {
	Count uint16
}

type count struct{}

// Frame 0c0200000001080008004e04000075c73301
func (c *count) Frame(exchange Exchange) *Frame {
	return &Frame{
		Control: Control01,
		Type:    TypeCount,
		Data:    []byte{exchange.Uint8(), 0x0, 0x75, 0xc7, 0x33, 0x01}, //后面的4字节不知道啥意思
	}
}

func (c *count) Decode(bs []byte) (*CountResp, error) {
	if len(bs) < 2 {
		return nil, errors.New("数据长度不足")
	}
	return &CountResp{Count: Uint16(bs)}, nil
}
