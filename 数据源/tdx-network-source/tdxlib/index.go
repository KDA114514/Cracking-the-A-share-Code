// 通达信客户端 — 指数 K 线请求方法（接口与个股 K 线一致，但解析方式不同故单独成组）。
// 自 client.go 拆出（2026-08-15），纯搬家不改变行为。
package tdx

import "github.com/stock-analysis/tdxlib/protocol"

// GetIndex 获取指数,接口是和k线一样的,但是解析不知道怎么区分(解析方式不一致),所以加一个方法
func (cl *Client) GetIndex(Type uint8, code string, start, count uint16) (*protocol.KlineResp, error) {
	code = protocol.AddPrefix(code)
	f, err := protocol.MKline.Frame(Type, code, start, count)
	if err != nil {
		return nil, err
	}
	result, err := cl.SendFrame(f, protocol.KlineCache{Type: Type, Kind: protocol.KindIndex})
	if err != nil {
		return nil, err
	}
	return result.(*protocol.KlineResp), nil
}

// GetIndexUntil 获取指数k线数据，通过多次请求来拼接,直到满足func返回true
func (cl *Client) GetIndexUntil(Type uint8, code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	resp := &protocol.KlineResp{}
	size := uint16(800)
	var last *protocol.Kline
	for start := uint16(0); ; start += size {
		r, err := cl.GetIndex(Type, code, start, size)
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

// GetIndexAll 获取全部k线数据
func (cl *Client) GetIndexAll(Type uint8, code string) (*protocol.KlineResp, error) {
	return cl.GetIndexUntil(Type, code, func(k *protocol.Kline) bool { return false })
}

func (cl *Client) GetIndexMinute(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetIndex(protocol.TypeKlineMinute, code, start, count)
}

func (cl *Client) GetIndex5Minute(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetIndex(protocol.TypeKline5Minute, code, start, count)
}

func (cl *Client) GetIndex15Minute(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetIndex(protocol.TypeKline15Minute, code, start, count)
}

func (cl *Client) GetIndex30Minute(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetIndex(protocol.TypeKline30Minute, code, start, count)
}

func (cl *Client) GetIndex60Minute(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetIndex(protocol.TypeKline60Minute, code, start, count)
}

func (cl *Client) GetIndexDay(code string, start, count uint16) (*protocol.KlineResp, error) {
	return cl.GetIndex(protocol.TypeKlineDay, code, start, count)
}

func (cl *Client) GetIndexDayUntil(code string, f func(k *protocol.Kline) bool) (*protocol.KlineResp, error) {
	return cl.GetIndexUntil(protocol.TypeKlineDay, code, f)
}

func (cl *Client) GetIndexDayAll(code string) (*protocol.KlineResp, error) {
	return cl.GetIndexAll(protocol.TypeKlineDay, code)
}

func (cl *Client) GetIndexWeekAll(code string) (*protocol.KlineResp, error) {
	return cl.GetIndexAll(protocol.TypeKlineWeek, code)
}

func (cl *Client) GetIndexMonthAll(code string) (*protocol.KlineResp, error) {
	return cl.GetIndexAll(protocol.TypeKlineMonth, code)
}

func (cl *Client) GetIndexQuarterAll(code string) (*protocol.KlineResp, error) {
	return cl.GetIndexAll(protocol.TypeKlineQuarter, code)
}

func (cl *Client) GetIndexYearAll(code string) (*protocol.KlineResp, error) {
	return cl.GetIndexAll(protocol.TypeKlineYear, code)
}
