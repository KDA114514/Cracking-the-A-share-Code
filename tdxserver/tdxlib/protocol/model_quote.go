package protocol

import (
	"fmt"
	"strings"
)

type QuotesResp []*Quote

func (q QuotesResp) String() string {
	ls := []string(nil)
	for _, v := range q {
		ls = append(ls, v.String())
	}
	return strings.Join(ls, "\n")
}

type Quote struct {
	Exchange       Exchange
	Code           string
	Active1        uint16
	K              K
	ServerTime     string
	ReversedBytes0 int
	ReversedBytes1 int
	TotalHand      int
	Intuition      int
	Amount         float64
	InsideDish     int
	OuterDisc      int

	ReversedBytes2 int
	ReversedBytes3 int
	BuyLevel       PriceLevels
	SellLevel      PriceLevels

	ReversedBytes4 uint16
	ReversedBytes5 int
	ReversedBytes6 int
	ReversedBytes7 int
	ReversedBytes8 int
	ReversedBytes9 uint16
	Rate           float64
	Active2        uint16
}

func (q *Quote) String() string {
	return fmt.Sprintf(`%s%s
%s
总手：%s, 现量：%s, 总金额：%s, 内盘：%s, 外盘：%s
%s%s
`,
		q.Exchange.String(), q.Code, q.K,
		IntUnitString(q.TotalHand), IntUnitString(q.Intuition),
		FloatUnitString(q.Amount), IntUnitString(q.InsideDish), IntUnitString(q.OuterDisc),
		q.SellLevel.String(), q.BuyLevel.String(),
	)
}

type quote struct{}

func (q quote) Frame(codes ...string) (*Frame, error) {
	f := &Frame{
		Control: Control01,
		Type:    TypeQuote,
		Data:    []byte{0x05, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
	}

	payload := Bytes(uint16(len(codes)))
	for _, v := range codes {
		exchange, code, err := DecodeCode(v)
		if err != nil {
			return nil, err
		}

		payload = append(payload, exchange.Uint8())
		payload = append(payload, code...)
	}
	f.Data = append(f.Data, payload...)

	return f, nil
}

func (q quote) Decode(bs []byte) QuotesResp {


	resp := QuotesResp{}

	bs = bs[2:]

	number := Uint16(bs[:2])
	bs = bs[2:]

	for i := uint16(0); i < number; i++ {
		sec := &Quote{
			Exchange: Exchange(bs[0]),
			Code:     string(GBKToUTF8(bs[1:7])),
			Active1:  Uint16(bs[7:9]),
		}
		bs, sec.K = DecodeK(bs[9:])
		bs, sec.ReversedBytes0 = CutInt(bs)
		sec.ServerTime = fmt.Sprintf("%d", sec.ReversedBytes0)
		bs, sec.ReversedBytes1 = CutInt(bs)
		bs, sec.TotalHand = CutInt(bs)
		bs, sec.Intuition = CutInt(bs)
		sec.Amount = getVolume(Uint32(bs[:4]))
		bs, sec.InsideDish = CutInt(bs[4:])
		bs, sec.OuterDisc = CutInt(bs)
		bs, sec.ReversedBytes2 = CutInt(bs)
		bs, sec.ReversedBytes3 = CutInt(bs)

		var p Price
		for i := 0; i < 5; i++ {
			buyLevel := PriceLevel{Buy: true}
			sellLevel := PriceLevel{}

			bs, p = GetPrice(bs)
			buyLevel.Price = p*10 + sec.K.Close
			bs, p = GetPrice(bs)
			sellLevel.Price = p*10 + sec.K.Close

			bs, buyLevel.Number = CutInt(bs)
			bs, sellLevel.Number = CutInt(bs)

			sec.BuyLevel[i] = buyLevel
			sec.SellLevel[i] = sellLevel
		}

		sec.ReversedBytes4 = Uint16(bs[:2])
		bs, sec.ReversedBytes5 = CutInt(bs[2:])
		bs, sec.ReversedBytes6 = CutInt(bs)
		bs, sec.ReversedBytes7 = CutInt(bs)
		bs, sec.ReversedBytes8 = CutInt(bs)
		sec.ReversedBytes9 = Uint16(bs[:2])

		sec.Rate = float64(sec.ReversedBytes9) / 100
		sec.Active2 = Uint16(bs[2:4])

		bs = bs[4:]

		resp = append(resp, sec)
	}

	return resp
}
