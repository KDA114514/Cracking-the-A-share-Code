package tdx

import (
	"time"

	"github.com/stock-analysis/tdxlib/protocol"
)

func (cl *Client) GetMinute(code string) (*protocol.MinuteResp, error) {
	return cl.GetHistoryMinute(time.Now().Format("20060102"), code)
}

func (cl *Client) GetHistoryMinute(date, code string) (*protocol.MinuteResp, error) {
	f, err := protocol.MHistoryMinute.Frame(date, code)
	if err != nil {
		return nil, err
	}
	result, err := cl.SendFrame(f)
	if err != nil {
		return nil, err
	}
	return result.(*protocol.MinuteResp), nil
}

func (cl *Client) GetTrade(code string, start, count uint16) (*protocol.TradeResp, error) {
	return cl.GetMinuteTrade(code, start, count)
}

func (cl *Client) GetMinuteTrade(code string, start, count uint16) (*protocol.TradeResp, error) {
	code = protocol.AddPrefix(code)
	f, err := protocol.MTrade.Frame(code, start, count)
	if err != nil {
		return nil, err
	}
	result, err := cl.SendFrame(f, protocol.TradeCache{
		Date: time.Now().Format("20060102"),
		Code: code,
	})
	if err != nil {
		return nil, err
	}
	return result.(*protocol.TradeResp), nil
}

func (cl *Client) GetTradeAll(code string) (*protocol.TradeResp, error) {
	return cl.GetMinuteTradeAll(code)
}

func (cl *Client) GetMinuteTradeAll(code string) (*protocol.TradeResp, error) {
	resp := &protocol.TradeResp{}
	size := uint16(1800)
	for start := uint16(0); ; start += size {
		r, err := cl.GetMinuteTrade(code, start, size)
		if err != nil {
			return nil, err
		}
		resp.Count += r.Count
		resp.List = append(r.List, resp.List...)

		if r.Count < size {
			break
		}
	}
	return resp, nil
}

func (cl *Client) GetHistoryTrade(date, code string, start, count uint16) (*protocol.TradeResp, error) {
	return cl.GetHistoryMinuteTrade(date, code, start, count)
}

func (cl *Client) GetHistoryMinuteTrade(date, code string, start, count uint16) (*protocol.TradeResp, error) {
	code = protocol.AddPrefix(code)
	f, err := protocol.MHistoryTrade.Frame(date, code, start, count)
	if err != nil {
		return nil, err
	}
	result, err := cl.SendFrame(f, protocol.TradeCache{
		Date: date,
		Code: code,
	})
	if err != nil {
		return nil, err
	}
	return result.(*protocol.TradeResp), nil
}

func (cl *Client) GetHistoryTradeFull(code string, w *Workday) (protocol.Trades, error) {
	return cl.GetHistoryTradeBefore(code, w, time.Now())
}

func (cl *Client) GetHistoryTradeBefore(code string, w *Workday, before time.Time) (protocol.Trades, error) {
	ls := protocol.Trades(nil)
	resp, err := cl.GetKlineMonthAll(code)
	if err != nil {
		return nil, err
	}
	if len(resp.List) == 0 {
		return nil, nil
	}
	start := time.Date(resp.List[0].Time.Year(), resp.List[0].Time.Month(), 1, 0, 0, 0, 0, resp.List[0].Time.Location())
	var res *protocol.TradeResp
	w.Range(start, before, func(t time.Time) bool {
		for i := 0; i < 3; i++ {
			res, err = cl.GetHistoryTradeDay(t.Format("20060102"), code)
			if err == nil {
				break
			}
		}
		if err != nil {
			return false
		}
		ls = append(ls, res.List...)
		return true
	})
	return ls, err
}

func (cl *Client) GetHistoryTradeDay(date, code string) (*protocol.TradeResp, error) {
	return cl.GetHistoryMinuteTradeDay(date, code)
}

func (cl *Client) GetHistoryMinuteTradeDay(date, code string) (*protocol.TradeResp, error) {
	resp := &protocol.TradeResp{}
	size := uint16(2000)
	for start := uint16(0); ; start += size {
		r, err := cl.GetHistoryMinuteTrade(date, code, start, size)
		if err != nil {
			return nil, err
		}
		resp.Count += r.Count
		resp.List = append(r.List, resp.List...)
		if r.Count < size {
			break
		}
	}
	return resp, nil
}
