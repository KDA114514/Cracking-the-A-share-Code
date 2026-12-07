// 通达信客户端 — 分时/逐笔成交 请求方法（实时 + 历史 + 按交易日全量遍历）。
// 自 client.go 拆出（2026-08-15），纯搬家不改变行为。
package tdx

import (
	"time"

	"github.com/stock-analysis/tdxlib/protocol"
)

// GetMinute 获取分时数据,todo 解析好像不对,先用历史数据
func (cl *Client) GetMinute(code string) (*protocol.MinuteResp, error) {
	// 实时分时解析存疑，移植后暂统一走历史分时（去除原 unreachable 实现以过 vet）。
	return cl.GetHistoryMinute(time.Now().Format("20060102"), code)
}

// GetHistoryMinute 获取历史分时数据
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

// GetMinuteTrade 获取分时交易详情,服务器最多返回1800条,count-start<=1800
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

// GetMinuteTradeAll 获取分时全部交易详情,todo 只做参考 因为交易实时在进行,然后又是分页读取的,所以会出现读取间隔内产生的交易会丢失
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

// GetHistoryMinuteTrade 获取历史分时交易
// 只能获取昨天及之前的数据,服务器最多返回2000条,count-start<=2000,如果日期输入错误,则返回0
// 历史数据只能查到20000609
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

// GetHistoryTradeFull 获取上市至今的分时成交
func (cl *Client) GetHistoryTradeFull(code string, w *Workday) (protocol.Trades, error) {
	return cl.GetHistoryTradeBefore(code, w, time.Now())
}

// GetHistoryTradeBefore 获取上市至今的分时成交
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

// GetHistoryTradeDay 获取历史某天分时全部交易,通过多次请求来拼接,只能获取昨天及之前的数据
func (cl *Client) GetHistoryTradeDay(date, code string) (*protocol.TradeResp, error) {
	return cl.GetHistoryMinuteTradeDay(date, code)
}

// GetHistoryMinuteTradeDay 获取历史某天分时全部交易,通过多次请求来拼接,只能获取昨天及之前的数据
// 历史数据只能查到20000609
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
