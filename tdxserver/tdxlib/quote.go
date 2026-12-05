package tdx

import (
	"errors"
	"fmt"

	"github.com/stock-analysis/tdxlib/protocol"
)

func (cl *Client) GetQuote(codes ...string) (protocol.QuotesResp, error) {
	for i := range codes {
		codes[i] = protocol.AddPrefix(codes[i])
		if !protocol.IsStock(codes[i]) {
			if DefaultCodes == nil {
				return nil, errors.New("DefaultCodes未初始化")
			}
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

	{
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

func (cl *Client) GetCompanyCategory(exchange protocol.Exchange, code string) ([]protocol.CompanyCategory, error) {
	r, err := cl.SendFrame(protocol.MCompanyCat.Frame(exchange.Uint8(), code))
	if err != nil {
		return nil, err
	}
	return r.([]protocol.CompanyCategory), nil
}

func (cl *Client) GetCompanyContent(exchange protocol.Exchange, code, filename string, start, length uint32) (string, error) {
	r, err := cl.SendFrame(protocol.MCompanyContent.Frame(exchange.Uint8(), code, filename, start, length))
	if err != nil {
		return "", err
	}
	return r.(string), nil
}

func (cl *Client) GetFinanceInfo(exchange protocol.Exchange, code string) (*protocol.FinanceInfo, error) {
	f := protocol.MFinance.Frame(exchange.Uint8(), code)
	result, err := cl.SendFrame(f)
	if err != nil {
		return nil, err
	}
	return result.(*protocol.FinanceInfo), nil
}
