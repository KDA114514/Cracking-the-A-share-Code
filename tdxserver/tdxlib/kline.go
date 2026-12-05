// 通达信客户端 — 个股 K 线请求方法（分钟/5分/15分/30分/60分/时/日/周/月/季/年，各周期配 All/Until 变体）。
// 自 client.go 拆出（2026-08-15），纯搬家不改变行为。
package tdx

import (
	"time"

	"github.com/stock-analysis/tdxlib/protocol"
)

// GetKline 获取k线数据,推荐收盘之后获取,否则会获取到当天的数据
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

// GetKlineUntil 获取k线数据，通过多次请求来拼接,直到满足func返回true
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

// GetKlineAll 获取全部k线数据
func (cl *Client) GetKlineAll(Type uint8, code string) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(Type, code, func(k *protocol.Kline) bool { return false })
}

// GetKlineMinute 获取一分钟k线数据,每次最多800条,最多只能获取24000条数据
func (cl *Client) GetKlineMinute(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetKline(protocol.TypeKlineMinute, code, start, count)
}

// GetKlineMinuteAll 获取一分钟k线全部数据,最多只能获取24000条数据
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

// GetKline5Minute 获取五分钟k线数据
func (cl *Client) GetKline5Minute(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetKline(protocol.TypeKline5Minute, code, start, count)
}

// GetKline5MinuteAll 获取5分钟k线全部数据
func (cl *Client) GetKline5MinuteAll(code string) (*protocol.KlineResp, error) {
	return cl.GetKlineAll(protocol.TypeKline5Minute, code)
}

func (cl *Client) GetKline5MinuteUntil(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(protocol.TypeKline5Minute, code, f)
}

// GetKline15Minute 获取十五分钟k线数据
func (cl *Client) GetKline15Minute(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetKline(protocol.TypeKline15Minute, code, start, count)
}

// GetKline15MinuteAll 获取十五分钟k线全部数据
func (cl *Client) GetKline15MinuteAll(code string) (*protocol.KlineResp, error) {
	return cl.GetKlineAll(protocol.TypeKline15Minute, code)
}

func (cl *Client) GetKline15MinuteUntil(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(protocol.TypeKline15Minute, code, f)
}

// GetKline30Minute 获取三十分钟k线数据
func (cl *Client) GetKline30Minute(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetKline(protocol.TypeKline30Minute, code, start, count)
}

// GetKline30MinuteAll 获取三十分钟k线全部数据
func (cl *Client) GetKline30MinuteAll(code string) (*protocol.KlineResp, error) {
	return cl.GetKlineAll(protocol.TypeKline30Minute, code)
}

func (cl *Client) GetKline30MinuteUntil(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(protocol.TypeKline30Minute, code, f)
}

// GetKline60Minute 获取60分钟k线数据
func (cl *Client) GetKline60Minute(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetKline(protocol.TypeKline60Minute, code, start, count)
}

// GetKlineHour 获取小时k线数据
func (cl *Client) GetKlineHour(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetKline(protocol.TypeKline60Minute, code, start, count)
}

// GetKline60MinuteAll 获取60分钟k线全部数据
func (cl *Client) GetKline60MinuteAll(code string) (*protocol.KlineResp, error) {
	return cl.GetKlineAll(protocol.TypeKline60Minute, code)
}

// GetKlineHourAll 获取小时k线全部数据
func (cl *Client) GetKlineHourAll(code string) (*protocol.KlineResp, error) {
	return cl.GetKlineAll(protocol.TypeKline60Minute, code)
}

func (cl *Client) GetKline60MinuteUntil(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(protocol.TypeKline60Minute, code, f)
}

func (cl *Client) GetKlineHourUntil(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(protocol.TypeKline60Minute, code, f)
}

// GetKlineDay 获取日k线数据
func (cl *Client) GetKlineDay(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetKline(protocol.TypeKlineDay, code, start, count)
}

// GetKlineDayAll 获取日k线全部数据
func (cl *Client) GetKlineDayAll(code string) (*protocol.KlineResp, error) {
	return cl.GetKlineAll(protocol.TypeKlineDay, code)
}

func (cl *Client) GetKlineDayUntil(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(protocol.TypeKlineDay, code, f)
}

// GetKlineWeek 获取周k线数据
func (cl *Client) GetKlineWeek(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetKline(protocol.TypeKlineWeek, code, start, count)
}

// GetKlineWeekAll 获取周k线全部数据
func (cl *Client) GetKlineWeekAll(code string) (*protocol.KlineResp, error) {
	return cl.GetKlineAll(protocol.TypeKlineWeek, code)
}

func (cl *Client) GetKlineWeekUntil(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(protocol.TypeKlineWeek, code, f)
}

// GetKlineMonth 获取月k线数据
func (cl *Client) GetKlineMonth(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetKline(protocol.TypeKlineMonth, code, start, count)
}

// GetKlineMonthAll 获取月k线全部数据
func (cl *Client) GetKlineMonthAll(code string) (*protocol.KlineResp, error) {
	return cl.GetKlineAll(protocol.TypeKlineMonth, code)
}

func (cl *Client) GetKlineMonthUntil(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(protocol.TypeKlineMonth, code, f)
}

// GetKlineQuarter 获取季k线数据
func (cl *Client) GetKlineQuarter(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetKline(protocol.TypeKlineQuarter, code, start, count)
}

// GetKlineQuarterAll 获取季k线全部数据
func (cl *Client) GetKlineQuarterAll(code string) (*protocol.KlineResp, error) {
	return cl.GetKlineAll(protocol.TypeKlineQuarter, code)
}

func (cl *Client) GetKlineQuarterUntil(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(protocol.TypeKlineQuarter, code, f)
}

// GetKlineYear 获取年k线数据
func (cl *Client) GetKlineYear(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetKline(protocol.TypeKlineYear, code, start, count)
}

// GetKlineYearAll 获取年k线数据
func (cl *Client) GetKlineYearAll(code string) (*protocol.KlineResp, error) {
	return cl.GetKlineAll(protocol.TypeKlineYear, code)
}

func (cl *Client) GetKlineYearUntil(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	return cl.GetKlineUntil(protocol.TypeKlineYear, code, f)
}
