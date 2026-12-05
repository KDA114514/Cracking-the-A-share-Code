package protocol

import (
	"encoding/binary"
	"errors"
	"math"
	"sort"
	"time"
)


type gbbq struct{}

func (gbbq) Frame(code string) (*Frame, error) {
	exchange, number, err := DecodeCode(code)
	if err != nil {
		return nil, err
	}

	data := []byte{0x01, 0x00}
	data = append(data, exchange.Uint8())
	data = append(data, number...)
	return &Frame{
		Control: Control01,
		Type:    TypeGbbq,
		Data:    data,
	}, nil
}

func (gbbq) Decode(bs []byte) (*GbbqResp, error) {

	if len(bs) < 11 {
		return nil, errors.New("数据长度不足")
	}

	_count := Uint16(bs[9:11])
	resp := &GbbqResp{
		Count: _count,
		List:  make([]*Gbbq, 0, _count),
	}
	bs = bs[11:]

	for i := uint16(0); i < _count; i++ {
		g := &Gbbq{
			Code:     Exchange(bs[0]).String() + string(bs[1:7]),
			Time:     GetTime([4]byte(bs[8:12]), 100),
			Category: int(bs[12]),
		}
		bs = bs[13:]
		switch g.Category {
		case 1:
			g.C1 = float64(math.Float32frombits(binary.LittleEndian.Uint32(bs[0:4])))
			g.C2 = float64(math.Float32frombits(binary.LittleEndian.Uint32(bs[4:8])))
			g.C3 = float64(math.Float32frombits(binary.LittleEndian.Uint32(bs[8:12])))
			g.C4 = float64(math.Float32frombits(binary.LittleEndian.Uint32(bs[12:16])))

		case 11, 12:
			g.C3 = float64(math.Float32frombits(binary.LittleEndian.Uint32(bs[8:12])))

		case 13, 14:
			g.C1 = float64(math.Float32frombits(binary.LittleEndian.Uint32(bs[0:4])))
			g.C3 = float64(math.Float32frombits(binary.LittleEndian.Uint32(bs[8:12])))

		default:
			g.C1 = getVolume(Uint32(bs[0:4])) * 1e4
			g.C2 = getVolume(Uint32(bs[4:8])) * 1e4
			g.C3 = getVolume(Uint32(bs[8:12])) * 1e4
			g.C4 = getVolume(Uint32(bs[12:16])) * 1e4

		}
		bs = bs[16:]
		resp.List = append(resp.List, g)
	}

	return resp, nil
}

type GbbqResp struct {
	Count uint16
	List  []*Gbbq
}

type Gbbq struct {
	Code     string
	Time     time.Time
	Category int
	C1       float64
	C2       float64
	C3       float64
	C4       float64
}

func (g *Gbbq) TableName() string {
	return "gbbq"
}

func (g *Gbbq) IsEquity() bool {
	switch g.Category {
	case 2, 3, 5, 7, 8, 9, 10:
		return true
	}
	return false
}

func (g *Gbbq) IsXRXD() bool {
	switch g.Category {
	case 1:
		return true
	}
	return false
}

func (g *Gbbq) Equity() *Equity {
	return &Equity{
		Category: g.Category,
		Code:     g.Code,
		Time:     g.Time,
		Float:    int64(g.C3),
		Total:    int64(g.C4),
	}
}

func (g *Gbbq) XRXD() *XRXD {
	base := 100.
	return &XRXD{
		Code:        g.Code,
		Time:        g.Time,
		Fenhong:     math.Round(g.C1*base) / base,
		Peigujia:    math.Round(g.C2*base) / base,
		Songzhuangu: math.Round(g.C3*base) / base,
		Peigu:       math.Round(g.C4*base) / base,
	}
}

type Equity struct {
	Category int
	Code     string
	Time     time.Time
	Float    int64
	Total    int64
}

func (e *Equity) Turnover(volume int64) float64 {
	return (float64(volume) / float64(e.Float)) * 100
}

type XRXD struct {
	Code        string
	Time        time.Time
	Fenhong     float64
	Peigujia    float64
	Songzhuangu float64
	Peigu       float64
}

func (x *XRXD) Pre(p Price) Price {
	if x == nil {
		return p
	}
	numerator := (p.Float64()*10 - x.Fenhong) + (x.Peigu * x.Peigujia)
	denominator := 10 + x.Songzhuangu + x.Peigu
	if denominator == 0 {
		return p
	}
	return Price((numerator / denominator) * 1000)
}

func (x *XRXD) mc() (m, c float64) {
	m = (10 + x.Songzhuangu + x.Peigu) / 10
	c = (x.Fenhong - x.Peigu*x.Peigujia) / 10
	if m == 0 {
		m = 1
	}
	return
}

type XRXDs []*XRXD

func (xr XRXDs) Pre(ks []*Kline) PreKlines {
	if len(ks) == 0 {
		return PreKlines{}
	}

	sort.Slice(xr, func(i, j int) bool {
		return xr[i].Time.Before(xr[j].Time)
	})
	sort.Slice(ks, func(i, j int) bool {
		return ks[i].Time.Before(ks[j].Time)
	})

	ls := make(PreKlines, len(ks))
	for i, k := range ks {
		ls[i] = &PreKline{Kline: k, PreLast: k.Last, events: xr}
	}

	for _, x := range xr {
		for _, k := range ls {
			if !k.Time.Before(x.Time) {
				k.PreLast = x.Pre(k.Last)
				break
			}
		}
	}

	return ls
}

type PreKline struct {
	*Kline
	PreLast Price
	events  XRXDs
}

func (p *PreKline) QFQFactor() float64 {
	if p.Last == p.PreLast || p.Last == 0 || p.PreLast == 0 {
		return 1
	}
	return p.PreLast.Float64() / p.Last.Float64()
}

func (p *PreKline) HFQFactor() float64 {
	if p.Last == p.PreLast || p.Last == 0 || p.PreLast == 0 {
		return 1
	}
	return p.Last.Float64() / p.PreLast.Float64()
}

type PreKlines []*PreKline

func (p PreKlines) Factors() []*Factor {
	if len(p) == 0 {
		return []*Factor(nil)
	}

	sort.Slice(p, func(i, j int) bool { return p[i].Time.Before(p[j].Time) })

	type ev struct {
		t    time.Time
		m, c float64
	}
	var src XRXDs
	if len(p) > 0 {
		src = p[0].events
	}
	latest := p[len(p)-1].Time
	evs := make([]ev, 0, len(src))
	for _, x := range src {
		if x.Time.After(latest) {
			continue
		}
		m, c := x.mc()
		evs = append(evs, ev{t: x.Time, m: m, c: c})
	}
	sort.Slice(evs, func(i, j int) bool { return evs[i].t.Before(evs[j].t) })

	ls := make([]*Factor, len(p))

	a, b := 1.0, 0.0
	ei := len(evs) - 1
	for i := len(p) - 1; i >= 0; i-- {
		k := p[i]
		for ei >= 0 && evs[ei].t.After(k.Time) {
			m, c := evs[ei].m, evs[ei].c
			a = a / m
			b = b - a*c
			ei--
		}
		ls[i] = &Factor{
			Time:    k.Time,
			Last:    k.Last,
			PreLast: k.PreLast,
			QFQMul:  a,
			QFQAdd:  b,
		}
	}

	a0, b0 := ls[0].QFQMul, ls[0].QFQAdd
	for _, f := range ls {
		if a0 != 0 {
			f.HFQMul = f.QFQMul / a0
			f.HFQAdd = (f.QFQAdd - b0) / a0
		} else {
			f.HFQMul, f.HFQAdd = 1, 0
		}
		f.QFQ = f.QFQMul
		f.HFQ = f.HFQMul
	}

	return ls
}

type Factor struct {
	Time    time.Time
	Last    Price
	PreLast Price

	QFQMul float64
	QFQAdd float64
	HFQMul float64
	HFQAdd float64

	QFQ float64
	HFQ float64
}

func (f *Factor) QFQPrice(raw Price) Price {
	return roundHalfUpYuan(f.QFQMul*raw.Float64() + f.QFQAdd)
}

func (f *Factor) HFQPrice(raw Price) Price {
	return roundHalfUpYuan(f.HFQMul*raw.Float64() + f.HFQAdd)
}

func roundHalfUpYuan(yuan float64) Price {
	cents := math.Round(yuan * 100)
	return Price(cents * 10)
}

func ApplyQFQ(ks Klines, fs []*Factor) Klines { return applyFQ(ks, fs, true) }

func ApplyHFQ(ks Klines, fs []*Factor) Klines { return applyFQ(ks, fs, false) }

func applyFQ(ks Klines, fs []*Factor, qfq bool) Klines {
	fm := make(map[int64]*Factor, len(fs))
	for _, f := range fs {
		fm[f.Time.Unix()] = f
	}
	out := make(Klines, len(ks))
	for i, k := range ks {
		nk := *k
		if f := fm[k.Time.Unix()]; f != nil {
			price := f.QFQPrice
			if !qfq {
				price = f.HFQPrice
			}
			nk.Last = price(k.Last)
			nk.Open = price(k.Open)
			nk.High = price(k.High)
			nk.Low = price(k.Low)
			nk.Close = price(k.Close)
		}
		out[i] = &nk
	}
	return out
}
