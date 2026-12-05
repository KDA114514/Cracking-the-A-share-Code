package protocol

import (
	"fmt"
)

type Price int64

func (p Price) Float64() float64 {
	return float64(p) / 1000
}

func (p Price) Int64() int64 {
	return int64(p)
}

func (p Price) String() string {
	return fmt.Sprintf("%s元", FloatUnitString(p.Float64()))
}

func (p Price) Abs() Price {
	if p < 0 {
		return -p
	}
	return p
}

func Yuan(f float64) Price {
	return Price(f * 1000)
}

type PriceLevel struct {
	Buy    bool
	Price  Price
	Number int
}

type PriceLevels [5]PriceLevel

func (p PriceLevels) String() string {
	s := ""
	if p[0].Buy {
		for i, v := range p {
			s += fmt.Sprintf("买%d  %s  %s\n", i+1, v.Price, IntUnitString(v.Number))
		}

	} else {
		for i := 4; i >= 0; i-- {
			s += fmt.Sprintf("卖%d  %s  %s\n", i+1, p[i].Price, IntUnitString(p[i].Number))
		}
	}
	return s
}

type K struct {
	Last  Price
	Open  Price
	High  Price
	Low   Price
	Close Price
}

func (k K) String() string {
	return fmt.Sprintf("昨收:%s, 今开:%s, 最高:%s, 最低:%s, 今收:%s", k.Last, k.Open, k.High, k.Low, k.Close)
}

func DecodeK(bs []byte) ([]byte, K) {
	k := K{}

	bs, k.Close = GetPrice(bs)

	bs, k.Last = GetPrice(bs)
	k.Last += k.Close

	bs, k.Open = GetPrice(bs)
	k.Open += k.Close

	bs, k.High = GetPrice(bs)
	k.High += k.Close

	bs, k.Low = GetPrice(bs)
	k.Low += k.Close

	k.Last *= 10
	k.Open *= 10
	k.Close *= 10
	k.High *= 10
	k.Low *= 10

	return bs, k
}

func GetPrice(bs []byte) ([]byte, Price) {
	for i := range bs {
		if bs[i]&0x80 == 0 {
			return bs[i+1:], Price(getData(bs[:i+1]))
		}
	}
	return bs, 0
}

func CutInt(bs []byte) ([]byte, int) {
	for i := range bs {
		if bs[i]&0x80 == 0 {
			return bs[i+1:], int(getData(bs[:i+1]))
		}
	}
	return bs, 0
}

func getData(bs []byte) (data int32) {

	for i := range bs {
		switch i {
		case 0:
			data += int32(bs[0] & 0x3F)

		default:
			data += int32(bs[i]&0x7F) << uint8(6+(i-1)*7)

		}

		if bs[i]&0x80 == 0 {
			break
		}
	}

	if len(bs) > 0 && bs[0]&0x40 > 0 {
		data = -data
	}

	return
}


