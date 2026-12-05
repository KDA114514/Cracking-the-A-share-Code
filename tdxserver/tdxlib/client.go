package tdx

import (
	"fmt"
	"runtime/debug"
	"sync/atomic"
	"time"

	"github.com/injoyai/base/maps"
	"github.com/injoyai/base/maps/wait"
	"github.com/injoyai/conv"
	"github.com/injoyai/ios"
	"github.com/injoyai/ios/client"
	"github.com/injoyai/ios/module/common"
	"github.com/injoyai/logs"
	"github.com/stock-analysis/tdxlib/lib/bse"
	"github.com/stock-analysis/tdxlib/protocol"
)

const (
	LevelNone  = common.LevelNone
	LevelDebug = common.LevelDebug
	LevelWrite = common.LevelWrite
	LevelRead  = common.LevelRead
	LevelInfo  = common.LevelInfo
	LevelError = common.LevelError
	LevelAll   = common.LevelAll
)

const (
	DefaultRetry       = 3
	DefaultDatabaseDir = "./data/database"
)

func WithDebug(b ...bool) client.Option {
	return func(c *client.Client) {
		c.Logger.Debug(b...)
	}
}

func WithLevel(level int) client.Option {
	return func(c *client.Client) {
		c.Logger.SetLevel(level)
	}
}

func WithRedial(b ...bool) client.Option {
	return func(c *client.Client) {
		c.SetRedial(b...)
	}
}

func DialDefault(op ...client.Option) (cli *Client, err error) {
	op = append([]client.Option{WithRedial()}, op...)
	return DialHostsRange(Hosts, op...)
}

func Dial(addr string, op ...client.Option) (cli *Client, err error) {
	return DialWith(NewTCPDial(addr), op...)
}

func DialNoRun(addr string, op ...client.Option) (cli *Client, err error) {
	return DialWithNoRun(NewTCPDial(addr), op...)
}

func DialHosts(hosts []string, op ...client.Option) (cli *Client, err error) {
	return DialWith(NewHostDial(hosts), op...)
}

func DialHostsRandom(hosts []string, op ...client.Option) (cli *Client, err error) {
	return DialWith(NewRandomDial(hosts), op...)
}

func DialHostsRange(hosts []string, op ...client.Option) (cli *Client, err error) {
	return DialWith(NewRangeDial(hosts), op...)
}

func DialWith(dial ios.DialFunc, op ...client.Option) (cli *Client, err error) {
	return dialWith(dial, true, op...)
}

func DialWithNoRun(dial ios.DialFunc, op ...client.Option) (cli *Client, err error) {
	return dialWith(dial, false, op...)
}

func dialWith(dial ios.DialFunc, run bool, op ...client.Option) (cli *Client, err error) {

	cli = &Client{
		Wait: wait.New(time.Second * 2),
		m:    maps.NewSafe(),
	}

	cli.Client, err = client.Dial(dial, func(c *client.Client) {
		c.Logger.Debug(true)
		c.Logger.SetLevel(LevelInfo)
		c.Logger.WithHEX()
		c.SetOption(op...)
		c.SetOption(client.WithWriteSafe())
		c.Event.OnReadFrom = protocol.ReadFrom
		c.Event.OnDealMessage = cli.handlerDealMessage
		c.Event.OnConnected = func(c *client.Client) error {
			atomic.StoreInt64(&cli.lastRecv, 0)
			go cli.watchIdle(c)
			c.GoTimerWriter(30*time.Second, func(w ios.MoreWriter) error {
				bs := protocol.MHeart.Frame().Bytes()
				_, err := w.Write(bs)
				return err
			})
			f := protocol.MConnect.Frame()
			if _, err = c.Write(f.Bytes()); err != nil {
				c.Close()
			}
			return nil
		}
	})
	if err != nil {
		return nil, err
	}

	if run {
		go cli.Client.Run()
	}

	return cli, err
}

type Client struct {
	*client.Client
	Wait           *wait.Entity
	m              *maps.Safe
	msgID          uint32
	lastRecv       int64
}

const (
	idleCheckInterval = 15 * time.Second
	idleTimeout       = 90 * time.Second
)

func (cl *Client) watchIdle(c *client.Client) {
	start := time.Now()
	done := c.Closer.Done()
	ticker := time.NewTicker(idleCheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			last := atomic.LoadInt64(&cl.lastRecv)
			if last == 0 {
				last = start.UnixNano()
			}
			idle := time.Since(time.Unix(0, last))
			if idle < idleTimeout {
				continue
			}
			logs.Err(fmt.Errorf("tdx: 连接已 %.0fs 未收到数据(>%s)，判定半开，关闭以触发重拨",
				idle.Seconds(), idleTimeout))
			c.CloseWithErr(ios.ErrReadTimeout)
			return
		}
	}
}

func (cl *Client) handlerDealMessage(c *client.Client, msg ios.Acker) {

	atomic.StoreInt64(&cl.lastRecv, time.Now().UnixNano())

	defer func() {
		if e := recover(); e != nil {
			logs.Err(e)
			debug.PrintStack()
		}
	}()

	f, err := protocol.Decode(msg.Payload())
	if err != nil {
		logs.Err(err)
		return
	}

	val, _ := cl.m.GetAndDel(conv.String(f.MsgID))

	var resp any
	switch f.Type {

	case protocol.TypeConnect:

	case protocol.TypeHeart:

	case protocol.TypeCount:
		resp, err = protocol.MCount.Decode(f.Data)

	case protocol.TypeCode:
		resp, err = protocol.MCode.Decode(f.Data)

	case protocol.TypeQuote:
		resp = protocol.MQuote.Decode(f.Data)

	case protocol.TypeMinute:
		resp, err = protocol.MMinute.Decode(f.Data)

	case protocol.TypeHistoryMinute:
		resp, err = protocol.MHistoryMinute.Decode(f.Data)

	case protocol.TypeCallAuction:
		resp, err = protocol.MCallAuction.Decode(f.Data)

	case protocol.TypeMinuteTrade:
		resp, err = protocol.MTrade.Decode(f.Data, val.(protocol.TradeCache))

	case protocol.TypeHistoryMinuteTrade:
		resp, err = protocol.MHistoryTrade.Decode(f.Data, val.(protocol.TradeCache))

	case protocol.TypeKline:
		resp, err = protocol.MKline.Decode(f.Data, val.(protocol.KlineCache))

	case protocol.TypeGbbq:
		resp, err = protocol.MGbbq.Decode(f.Data)

	case protocol.TypeBlockMeta:
		resp, err = protocol.MBlock.DecodeMeta(f.Data)

	case protocol.TypeBlockInfo:
		resp, err = protocol.MBlock.DecodeInfo(f.Data)

	case protocol.TypeFinance:
		resp, err = protocol.MFinance.Decode(f.Data)

	case protocol.TypeCompanyCat:
		resp, err = protocol.MCompanyCat.Decode(f.Data)

	case protocol.TypeCompanyContent:
		resp, err = protocol.MCompanyContent.Decode(f.Data)

	case protocol.TypeExSetup:

	case protocol.TypeExMarkets:
		resp, err = protocol.MEx.DecodeMarkets(f.Data)

	case protocol.TypeExCount:
		resp, err = protocol.MEx.DecodeCount(f.Data)

	case protocol.TypeExInstrument:
		resp, err = protocol.MEx.DecodeInstrument(f.Data)

	case protocol.TypeExQuote:
		resp, err = protocol.MEx.DecodeQuote(f.Data)

	case protocol.TypeExQuoteList:
		resp, err = protocol.MEx.DecodeQuoteList(f.Data, val.(protocol.ExQuoteListCache))

	case protocol.TypeExBars:
		resp, err = protocol.MEx.DecodeBars(f.Data, val.(protocol.ExBarsCache))

	case protocol.TypeExMinute:
		resp, err = protocol.MEx.DecodeMinute(f.Data)

	case protocol.TypeExHistMinute:
		resp, err = protocol.MEx.DecodeHistMinute(f.Data)

	case protocol.TypeExTrade:
		resp, err = protocol.MEx.DecodeTrade(f.Data, val.(protocol.ExTradeCache))

	case protocol.TypeExHistTrade:
		resp, err = protocol.MEx.DecodeHistTrade(f.Data, val.(protocol.ExTradeCache))

	case protocol.TypeExBarsRange:
		resp, err = protocol.MEx.DecodeBarsRange(f.Data)

	default:
		err = fmt.Errorf("通讯类型未解析:0x%X", f.Type)

	}

	if err != nil {
		logs.Err(err)
		return
	}

	cl.Wait.Done(conv.String(f.MsgID), resp)

}

func (cl *Client) SetTimeout(t time.Duration) {
	cl.Wait.SetTimeout(t)
}

func (cl *Client) SendFrame(f *protocol.Frame, cache ...any) (any, error) {
	f.MsgID = atomic.AddUint32(&cl.msgID, 1)
	if len(cache) > 0 {
		cl.m.Set(conv.String(f.MsgID), cache[0])
	}
	if _, err := cl.Client.Write(f.Bytes()); err != nil {
		return nil, err
	}
	return cl.Wait.Wait(conv.String(f.MsgID))
}

func (cl *Client) GetCount(exchange protocol.Exchange) (*protocol.CountResp, error) {
	f := protocol.MCount.Frame(exchange)
	result, err := cl.SendFrame(f)
	if err != nil {
		return nil, err
	}
	return result.(*protocol.CountResp), nil
}

func (cl *Client) GetCode(exchange protocol.Exchange, start uint16) (*protocol.CodeResp, error) {
	f := protocol.MCode.Frame(exchange, start)
	result, err := cl.SendFrame(f)
	if err != nil {
		return nil, err
	}
	return result.(*protocol.CodeResp), nil
}

func (cl *Client) GetCodeAll(exchange protocol.Exchange) (*protocol.CodeResp, error) {
	resp := &protocol.CodeResp{}

	if exchange == protocol.ExchangeBJ {
		codes, err := bse.GetCodes()
		if err != nil {
			return nil, err
		}
		resp.Count = uint16(len(codes))
		for _, v := range codes {
			resp.List = append(resp.List, &protocol.Code{
				Code:      v.Code,
				Name:      v.Name,
				LastPrice: v.Last,
			})
		}
		return resp, nil
	}

	size := uint16(1000)
	for start := uint16(0); ; start += size {
		r, err := cl.GetCode(exchange, start)
		if err != nil {
			return nil, err
		}
		resp.Count += r.Count
		resp.List = append(resp.List, r.List...)
		if r.Count < size {
			break
		}
	}
	return resp, nil
}

func (cl *Client) GetStockCodeAll() ([]string, error) {
	ls := []string(nil)
	for _, ex := range []protocol.Exchange{protocol.ExchangeSH, protocol.ExchangeSZ, protocol.ExchangeBJ} {
		resp, err := cl.GetCodeAll(ex)
		if err != nil {
			return nil, err
		}
		for _, v := range resp.List {
			if protocol.IsStock(ex.String() + v.Code) {
				ls = append(ls, ex.String()+v.Code)
			}
		}
	}
	return ls, nil
}

func (cl *Client) GetETFCodeAll() ([]string, error) {
	ls := []string(nil)
	for _, ex := range []protocol.Exchange{protocol.ExchangeSH, protocol.ExchangeSZ} {
		resp, err := cl.GetCodeAll(ex)
		if err != nil {
			return nil, err
		}
		for _, v := range resp.List {
			if protocol.IsETF(ex.String() + v.Code) {
				ls = append(ls, ex.String()+v.Code)
			}
		}
	}
	return ls, nil
}

func (cl *Client) GetIndexCodeAll() ([]string, error) {
	ls := []string{"bj899050"}
	for _, ex := range []protocol.Exchange{protocol.ExchangeSH, protocol.ExchangeSZ} {
		resp, err := cl.GetCodeAll(ex)
		if err != nil {
			return nil, err
		}
		for _, v := range resp.List {
			if protocol.IsIndex(ex.String() + v.Code) {
				ls = append(ls, ex.String()+v.Code)
			}
		}
	}
	return ls, nil
}
