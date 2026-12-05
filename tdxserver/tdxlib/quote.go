// 通达信客户端 — 报价/集合竞价/复权/F10/财务 请求方法。
// 自 client.go 拆出（2026-08-15），纯搬家不改变行为。
package tdx

import (
	"errors"
	"fmt"

	"github.com/stock-analysis/tdxlib/protocol"
)

// GetQuote 获取盘口五档报价
func (cl *Client) GetQuote(codes ...string) (protocol.QuotesResp, error) {
	for i := range codes {
		//如果是股票代码,则加上前缀
		codes[i] = protocol.AddPrefix(codes[i])
		if !protocol.IsStock(codes[i]) {
			if DefaultCodes == nil {
				return nil, errors.New("DefaultCodes未初始化")
			}
			//不是股票代码的话，根据codes的信息加上前缀
			//codes[i] = DefaultCodes.AddExchange(codes[i])
			codes[i] = protocol.AddPrefix(codes[i])
		}
	}

	f, err := protocol.MQuote.Frame(codes...)
	if err != nil {
		return nil, err
	}
	result, err := cl.SendFrame(f)
	if err != nil {
		return nil, err
	}
	quotes := result.(protocol.QuotesResp)

	{ //todo 临时处理下先,后续优化,感觉有问题
		//判断长度和预期是否一致
		if len(quotes) != len(codes) {
			return nil, fmt.Errorf("预期%d个，实际%d个", len(codes), len(quotes))
		}
		for i, code := range codes {
			if !protocol.IsStock(code) {
				m := DefaultCodes.Get(code)
				if m == nil {
					return nil, fmt.Errorf("未查询到代码[%s]相关信息", code)
				}
				for ii, v := range quotes[i].SellLevel {
					quotes[i].SellLevel[ii].Price = m.Price(v.Price)
				}
				for ii, v := range quotes[i].BuyLevel {
					quotes[i].BuyLevel[ii].Price = m.Price(v.Price)
				}
				quotes[i].K = protocol.K{
					Last:  m.Price(quotes[i].K.Last),
					Open:  m.Price(quotes[i].K.Open),
					High:  m.Price(quotes[i].K.High),
					Low:   m.Price(quotes[i].K.Low),
					Close: m.Price(quotes[i].K.Close),
				}
			}
		}
	}

	return quotes, nil
}

func (cl *Client) GetCallAuction(code string) (*protocol.CallAuctionResp, error) {
	f, err := protocol.MCallAuction.Frame(code)
	if err != nil {
		return nil, err
	}
	result, err := cl.SendFrame(f)
	if err != nil {
		return nil, err
	}
	return result.(*protocol.CallAuctionResp), nil
}

func (cl *Client) GetGbbq(code string) (*protocol.GbbqResp, error) {
	code = protocol.AddPrefix(code)
	f, err := protocol.MGbbq.Frame(code)
	if err != nil {
		return nil, err
	}
	result, err := cl.SendFrame(f)
	if err != nil {
		return nil, err
	}
	return result.(*protocol.GbbqResp), nil
}

func (cl *Client) GetGbbqAll() (map[string][]*protocol.Gbbq, error) {
	codes, err := cl.GetStockCodeAll()
	if err != nil {
		return nil, err
	}
	gbbqs := map[string][]*protocol.Gbbq{}
	var resp *protocol.GbbqResp
	for _, code := range codes {
		for i := 0; i == 0 || i < DefaultRetry; i++ {
			resp, err = cl.GetGbbq(code)
			if err == nil {
				gbbqs[code] = resp.List
				break
			}
		}
		if err != nil {
			return nil, err
		}
	}
	return gbbqs, nil
}

// GetCompanyCategory 获取 F10 公司信息分类目录。
func (cl *Client) GetCompanyCategory(exchange protocol.Exchange, code string) ([]protocol.CompanyCategory, error) {
	r, err := cl.SendFrame(protocol.MCompanyCat.Frame(exchange.Uint8(), code))
	if err != nil {
		return nil, err
	}
	return r.([]protocol.CompanyCategory), nil
}

// GetCompanyContent 获取 F10 某分类的文本内容。
func (cl *Client) GetCompanyContent(exchange protocol.Exchange, code, filename string, start, length uint32) (string, error) {
	r, err := cl.SendFrame(protocol.MCompanyContent.Frame(exchange.Uint8(), code, filename, start, length))
	if err != nil {
		return "", err
	}
	return r.(string), nil
}

// GetFinanceInfo 获取标的财务/基本面信息（流通股本/总股本/行业/地域/股东户数/财务）。
func (cl *Client) GetFinanceInfo(exchange protocol.Exchange, code string) (*protocol.FinanceInfo, error) {
	f := protocol.MFinance.Frame(exchange.Uint8(), code)
	result, err := cl.SendFrame(f)
	if err != nil {
		return nil, err
	}
	return result.(*protocol.FinanceInfo), nil
}
