package protocol

import (
	"errors"
	"time"
)

type callAuction struct{}

func (callAuction) Frame(code string) (*Frame, error) {
	exchange, number, err := DecodeCode(code)
	if err != nil {
		return nil, err
	}

	codeBs := []byte(number)
	codeBs = append(codeBs, []byte{
		0x00, 0x00, 0x00, 0x00,
		0x03, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
		0xf4, 0x01, 0x00, 0x00}...)
	return &Frame{
		Control: Control01,
		Type:    TypeCallAuction,
		Data:    append([]byte{exchange.Uint8(), 0x0}, codeBs...),
	}, nil
}

func (callAuction) Decode(bs []byte) (*CallAuctionResp, error) {

	if len(bs) < 2 {
		return nil, errors.New("数据长度不足")
	}

	_count := Uint16(bs[:2])
	resp := &CallAuctionResp{
		Count: _count,
		List:  make([]*CallAuction, 0, _count),
	}

	bs = bs[2:]

	now := time.Now()
	for i := uint16(0); i < resp.Count; i++ {

		n := Uint16(bs[:2])

		_hour := int(n / 60)
		_minute := int(n % 60)

		a := &CallAuction{
			Price:     Price(Float32(bs[2:6]) * 1000),
			Match:     int64(Uint32(bs[6:8])),
			Unmatched: int64(int16(Uint16(bs[10:12]))),
			Flag:      1,
		}

		if a.Unmatched < 0 {
			a.Flag = -1
			a.Unmatched = -a.Unmatched
		}

		_second := int(bs[15])

		a.Time = time.Date(now.Year(), now.Month(), now.Day(), _hour, _minute, _second, 0, now.Location())
		resp.List = append(resp.List, a)

		bs = bs[16:]
	}

	return resp, nil
}

type CallAuctionResp struct {
	Count uint16
	List  []*CallAuction
}

type CallAuction struct {
	Time      time.Time
	Price     Price
	Match     int64
	Unmatched int64
	Flag      int8
}
