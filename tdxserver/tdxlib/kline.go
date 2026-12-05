package tdx

import (
	"time"

	"github.com/stock-analysis/tdxlib/protocol"
)

func (cl *Client) GetKline(Type uint8, code string, start, count uint16) (*protocol.KlineResp, error) {
	code = protocol.AddPrefix(code)
	f, err := protocol.MKline.Frame(Type, code, start, count)
	if err != nil {
		return nil, err
	}
	result, err := cl.SendFrame(f, protocol.KlineCache{Type: Type, Kind: protocol.KindStock})
	if err != nil {
		return nil, err
	}
	return result.(*protocol.KlineResp), nil
}

func (cl *Client) GetKlineUntil(Type uint8, code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	resp := &protocol.KlineResp{}
	size := uint16(800)
	var last *protocol.Kline
	for start := uint16(0); ; start += size {
		r, err := cl.GetKline(Type, code, start, size)
		if err != nil {
			return nil, err
		}
		if last != nil && len(r.List) > 0 {
			last.Last = r.List[len(r.List)-1].Close
		}
		if len(r.List) > 0 {
			last = r.List[0]
		}
		for i := len(r.List) - 1; i >= 0; i-- {
			if f(r.List[i]) {
				resp.Count += r.Count - uint16(i)
				resp.List = append(r.List[i:], resp.List...)
				return resp, nil
			}
		}
		resp.Count += r.Count
		resp.List = append(r.List, resp.List...)
		if r.Count < size {
			break
		}
	}
	return resp, nil
}

func (cl *Client) GetKlineAll(Type uint8, code string) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(Type, code, func(k *protocol.Kline) bool { return false })
}

func (cl *Client) GetKlineMinute(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetKline(protocol.TypeKlineMinute, code, start, count)
}

func (cl *Client) GetKlineMinuteAll(code string) (*protocol.KlineResp, error) {
	return cl.GetKlineAll(protocol.TypeKlineMinute, code)
}

func (cl *Client) GetKlineMinuteUntil(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(protocol.TypeKlineMinute, code, f)
}

func (cl *Client) GetKlineMinute241Until(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	resp, err := cl.GetKlineMinuteUntil(code, f)
	if err != nil {
		return nil, err
	}
	if len(resp.List) == 0 {
		return resp, nil
	}
	ks := protocol.Klines{}
	for _, v := range resp.List {
		if v.Time.Format(time.TimeOnly) == "09:31:00" {
			var tr *protocol.TradeResp
			if v.Time.Format(time.DateOnly) == time.Now().Format(time.DateOnly) {
				tr, err = cl.GetTradeAll(code)
			} else {
				tr, err = cl.GetHistoryTradeDay(v.Time.Format("20060102"), code)
			}
			if err != nil {
				return nil, err
			}
			_925 := new(protocol.Trade)
			if len(tr.List) > 0 && tr.List[0].Time.Format(time.TimeOnly) < "09:30:00" {
				_925 = tr.List[0]
			}
			ks = append(ks, &protocol.Kline{
				Last:   v.Last,
				Open:   _925.Price,
				High:   _925.Price,
				Low:    _925.Price,
				Close:  _925.Price,
				Order:  _925.Number,
				Volume: int64(_925.Volume),
				Amount: _925.Amount(),
				Time:   time.Date(v.Time.Year(), v.Time.Month(), v.Time.Day(), 9, 30, 0, 0, v.Time.Location()),
			})
			v.Last = _925.Price
			v.Volume -= int64(_925.Volume)
			if v.Volume < 0 {
				v.Volume = 0
			}
			v.Amount -= _925.Amount()
			if v.Amount < 0 {
				v.Amount = 0
			}
			v.Order -= _925.Number
			if v.Order < 0 {
				v.Order = 0
			}
		}
		ks = append(ks, v)
	}
	resp.List = ks
	resp.Count = uint16(len(ks))
	return resp, nil
}

func (cl *Client) GetKline5Minute(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetKline(protocol.TypeKline5Minute, code, start, count)
}

func (cl *Client) GetKline5MinuteAll(code string) (*protocol.KlineResp, error) {
	return cl.GetKlineAll(protocol.TypeKline5Minute, code)
}

func (cl *Client) GetKline5MinuteUntil(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(protocol.TypeKline5Minute, code, f)
}

func (cl *Client) GetKline15Minute(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetKline(protocol.TypeKline15Minute, code, start, count)
}

func (cl *Client) GetKline15MinuteAll(code string) (*protocol.KlineResp, error) {
	return cl.GetKlineAll(protocol.TypeKline15Minute, code)
}

func (cl *Client) GetKline15MinuteUntil(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(protocol.TypeKline15Minute, code, f)
}

func (cl *Client) GetKline30Minute(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetKline(protocol.TypeKline30Minute, code, start, count)
}

func (cl *Client) GetKline30MinuteAll(code string) (*protocol.KlineResp, error) {
	return cl.GetKlineAll(protocol.TypeKline30Minute, code)
}

func (cl *Client) GetKline30MinuteUntil(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(protocol.TypeKline30Minute, code, f)
}

func (cl *Client) GetKline60Minute(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetKline(protocol.TypeKline60Minute, code, start, count)
}

func (cl *Client) GetKlineHour(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetKline(protocol.TypeKline60Minute, code, start, count)
}

func (cl *Client) GetKline60MinuteAll(code string) (*protocol.KlineResp, error) {
	return cl.GetKlineAll(protocol.TypeKline60Minute, code)
}

func (cl *Client) GetKlineHourAll(code string) (*protocol.KlineResp, error) {
	return cl.GetKlineAll(protocol.TypeKline60Minute, code)
}

func (cl *Client) GetKline60MinuteUntil(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(protocol.TypeKline60Minute, code, f)
}

func (cl *Client) GetKlineHourUntil(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(protocol.TypeKline60Minute, code, f)
}

func (cl *Client) GetKlineDay(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetKline(protocol.TypeKlineDay, code, start, count)
}

func (cl *Client) GetKlineDayAll(code string) (*protocol.KlineResp, error) {
	return cl.GetKlineAll(protocol.TypeKlineDay, code)
}

func (cl *Client) GetKlineDayUntil(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(protocol.TypeKlineDay, code, f)
}

func (cl *Client) GetKlineWeek(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetKline(protocol.TypeKlineWeek, code, start, count)
}

func (cl *Client) GetKlineWeekAll(code string) (*protocol.KlineResp, error) {
	return cl.GetKlineAll(protocol.TypeKlineWeek, code)
}

func (cl *Client) GetKlineWeekUntil(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(protocol.TypeKlineWeek, code, f)
}

func (cl *Client) GetKlineMonth(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetKline(protocol.TypeKlineMonth, code, start, count)
}

func (cl *Client) GetKlineMonthAll(code string) (*protocol.KlineResp, error) {
	return cl.GetKlineAll(protocol.TypeKlineMonth, code)
}

func (cl *Client) GetKlineMonthUntil(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(protocol.TypeKlineMonth, code, f)
}

func (cl *Client) GetKlineQuarter(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetKline(protocol.TypeKlineQuarter, code, start, count)
}

func (cl *Client) GetKlineQuarterAll(code string) (*protocol.KlineResp, error) {
	return cl.GetKlineAll(protocol.TypeKlineQuarter, code)
}

func (cl *Client) GetKlineQuarterUntil(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(protocol.TypeKlineQuarter, code, f)
}

func (cl *Client) GetKlineYear(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetKline(protocol.TypeKlineYear, code, start, count)
}

func (cl *Client) GetKlineYearAll(code string) (*protocol.KlineResp, error) {
	return cl.GetKlineAll(protocol.TypeKlineYear, code)
}

func (cl *Client) GetKlineYearUntil(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(protocol.TypeKlineYear, code, f)
}
