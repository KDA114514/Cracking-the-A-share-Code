package protocol

import (
	"errors"
	"fmt"
	"time"

	"github.com/injoyai/base/types"
	"github.com/injoyai/conv"
)

type TradeResp struct {
	Count uint16
	List  Trades
}

type Trade struct {
	Time   time.Time
	Price  Price
	Volume int
	Status int
	Number int
}

func (t *Trade) String() string {
	return fmt.Sprintf("%s \t%-6s \t%-6s \t%-6d(手) \t%-4d(单) \t%-4s",
		t.Time, t.Price, t.Amount(), t.Volume, t.Number, t.StatusString())
}

func (t *Trade) Amount() Price {
	return t.Price * Price(t.Volume*100)
}

func (t *Trade) StatusString() string {
	switch t.Status {
	case 0:
		return "买入"
	case 1:
		return "卖出"
	default:
		return ""
	}
}

func (t *Trade) AvgVolume() float64 {
	return float64(t.Volume) / float64(t.Number)
}

func (t *Trade) AvgPrice() Price {
	return Price(t.AvgVolume() * float64(t.Price) * 100)
}

func (t *Trade) IsBuy() bool {
	return t.Status == 0
}

func (t *Trade) IsSell() bool {
	return t.Status == 1
}

type trade struct{}

func (trade) Frame(code string, start, count uint16) (*Frame, error) {
	exchange, number, err := DecodeCode(code)
	if err != nil {
		return nil, err
	}

	codeBs := []byte(number)
	codeBs = append(codeBs, Bytes(start)...)
	codeBs = append(codeBs, Bytes(count)...)
	return &Frame{
		Control: Control01,
		Type:    TypeMinuteTrade,
		Data:    append([]byte{exchange.Uint8(), 0x0}, codeBs...),
	}, nil
}

func (trade) Decode(bs []byte, c TradeCache) (*TradeResp, error) {

	if len(bs) < 2 {
		return nil, errors.New("数据长度不足")
	}

	resp := &TradeResp{
		Count: Uint16(bs[:2]),
	}

	bs = bs[2:]

	lastPrice := Price(0)
	for i := uint16(0); i < resp.Count; i++ {
		timeStr := GetHourMinute([2]byte(bs[:2]))
		t, err := time.Parse("2006010215:04", c.Date+timeStr)
		if err != nil {
			return nil, err
		}
		mt := &Trade{Time: t}
		var sub Price
		bs, sub = GetPrice(bs[2:])
		lastPrice += sub * 10
		mt.Price = lastPrice / basePrice(c.Code)
		bs, mt.Volume = CutInt(bs)
		bs, mt.Number = CutInt(bs)
		bs, mt.Status = CutInt(bs)
		bs, _ = CutInt(bs)
		resp.List = append(resp.List, mt)
	}

	return resp, nil
}

type Trades []*Trade

func (tr Trades) Volume2() (sell int64, buy int64) {
	for _, v := range tr {
		switch v.Status {
		case 0:
			buy += int64(v.Volume) * 100
		case 1:
			sell += int64(v.Volume) * 100
		}
	}
	return
}

func (tr Trades) Klines() Klines {
	m := make(types.SortMap[int64, Trades])
	for _, v := range tr {
		unix := time.Date(v.Time.Year(), v.Time.Month(), v.Time.Day(), 0, 0, 0, 0, v.Time.Location()).Unix()
		m[unix] = append(m[unix], v)
	}

	mKline := types.SortMap[int64, Klines]{}
	for date, v := range m {
		t := time.Unix(date, 0)
		mKline[date] = v.klinesForDay(t)
	}
	lss := mKline.Sort()
	ls := Klines{}
	for _, v := range lss {
		ls = append(ls, v...)
	}
	return ls
}

func (tr Trades) Kline(t time.Time, last Price) *Kline {
	k := &Kline{
		Time:  t,
		Last:  last,
		Open:  last,
		High:  last,
		Low:   last,
		Close: last,
	}
	first := 0
	for _, v := range tr {
		if v.Price <= 0 {
			continue
		}
		switch first {
		case 0:
			k.Open = v.Price
			k.High = v.Price
			k.Low = v.Price
			k.Close = v.Price
		default:
			k.High = conv.Select(k.High < v.Price, v.Price, k.High)
			k.Low = conv.Select(k.Low > v.Price, v.Price, k.Low)
		}
		k.Close = v.Price
		k.Volume += int64(v.Volume)
		k.Order += v.Number
		k.Amount += v.Price * Price(v.Volume) * 100
		first++
	}
	return k
}

func (tr Trades) klinesForDay(date time.Time) Klines {
	_929 := 569
	_930 := 570
	_1130 := 690
	_1300 := 780
	_1500 := 900
	keys := []int(nil)
	m := map[int]Trades{}
	for i := 0; i <= 120; i++ {
		keys = append(keys, _930+i)
		m[_930+i] = []*Trade{}
	}
	for i := 1; i <= 120; i++ {
		keys = append(keys, _1300+i)
		m[_1300+i] = []*Trade{}
	}
	var open Price
	for _, v := range tr {
		if v.Price > 0 {
			open = v.Price
			break
		}
	}
	for _, v := range tr {
		ms := minutes(v.Time)
		t := conv.Select(ms < _929, _929, ms)
		t++
		t = conv.Select(t > _1130 && t <= _1300, _1130, t)
		t = conv.Select(t > _1500, _1500, t)
		m[t] = append(m[t], v)
	}
	ls := []*Kline(nil)
	for _, v := range keys {
		k := m[v].Kline(time.Date(date.Year(), date.Month(), date.Day(), v/60, v%60, 0, 0, date.Location()), open)
		open = k.Close
		ls = append(ls, k)
	}
	return ls
}


type TradeCache struct {
	Date string
	Code string
}
