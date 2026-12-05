package tdx

import (
	"strings"
	"sync/atomic"
	"time"

	"github.com/injoyai/base/maps"
	"github.com/injoyai/base/maps/wait"
	"github.com/injoyai/ios"
	"github.com/injoyai/ios/client"
	"github.com/injoyai/ios/module/tcp"
	"github.com/stock-analysis/tdxlib/protocol"
)

func DialExHqDefault(op ...client.Option) (*Client, error) {
	op = append([]client.Option{WithRedial()}, op...)
	return DialExHqHosts(ExHosts, op...)
}

func DialExHq(addr string, op ...client.Option) (*Client, error) {
	return dialExHqWith(tcp.NewDial(exHqAddr(addr)), true, op...)
}

func DialExHqNoRun(addr string, op ...client.Option) (*Client, error) {
	return dialExHqWith(tcp.NewDial(exHqAddr(addr)), false, op...)
}

func exHqAddr(addr string) string {
	if !strings.Contains(addr, ":") {
		addr += ":" + ExPort
	}
	return addr
}

func DialExHqHosts(hosts []string, op ...client.Option) (*Client, error) {
	return dialExHqWith(NewExRangeDial(hosts), true, op...)
}

func dialExHqWith(dial ios.DialFunc, run bool, op ...client.Option) (cli *Client, err error) {
	cli = &Client{
		Wait: wait.New(time.Second * 10),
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
			if _, err := c.Write(protocol.MEx.FrameSetup().Bytes()); err != nil {
				c.Close()
				return err
			}
			c.GoTimerWriter(30*time.Second, func(w ios.MoreWriter) error {
				_, err := w.Write(protocol.MEx.FrameCount().Bytes())
				return err
			})
			return nil
		}
	})
	if err != nil {
		return nil, err
	}
	if run {
		go cli.Client.Run()
	}
	return cli, nil
}


func (cl *Client) ExMarkets() ([]protocol.ExMarket, error) {
	r, err := cl.SendFrame(protocol.MEx.FrameMarkets())
	if err != nil {
		return nil, err
	}
	return r.([]protocol.ExMarket), nil
}

func (cl *Client) ExCount() (int, error) {
	r, err := cl.SendFrame(protocol.MEx.FrameCount())
	if err != nil {
		return 0, err
	}
	return r.(int), nil
}

func (cl *Client) ExInstruments(start uint32, count uint16) ([]protocol.ExInstrument, error) {
	r, err := cl.SendFrame(protocol.MEx.FrameInstrument(start, count))
	if err != nil {
		return nil, err
	}
	return r.([]protocol.ExInstrument), nil
}

func (cl *Client) ExQuote(market uint8, code string) (*protocol.ExQuote, error) {
	r, err := cl.SendFrame(protocol.MEx.FrameQuote(market, code))
	if err != nil {
		return nil, err
	}
	return r.(*protocol.ExQuote), nil
}

func (cl *Client) ExQuoteList(market, category uint8, start, count uint16) ([]protocol.ExQuoteListItem, error) {
	r, err := cl.SendFrame(protocol.MEx.FrameQuoteList(market, start, count), protocol.ExQuoteListCache{Category: category})
	if err != nil {
		return nil, err
	}
	return r.([]protocol.ExQuoteListItem), nil
}

func (cl *Client) ExBars(category, market uint8, code string, start, count uint16) ([]protocol.ExKline, error) {
	r, err := cl.SendFrame(protocol.MEx.FrameBars(category, market, code, start, count), protocol.ExBarsCache{Category: category})
	if err != nil {
		return nil, err
	}
	return r.([]protocol.ExKline), nil
}

func (cl *Client) ExMinute(market uint8, code string) ([]protocol.ExMinuteTick, error) {
	r, err := cl.SendFrame(protocol.MEx.FrameMinute(market, code))
	if err != nil {
		return nil, err
	}
	return r.([]protocol.ExMinuteTick), nil
}

func (cl *Client) ExHistMinute(market uint8, code string, date uint32) ([]protocol.ExMinuteTick, error) {
	r, err := cl.SendFrame(protocol.MEx.FrameHistMinute(market, code, date))
	if err != nil {
		return nil, err
	}
	return r.([]protocol.ExMinuteTick), nil
}

func (cl *Client) ExTrade(market uint8, code string, start, count uint16) ([]protocol.ExTradeTick, error) {
	r, err := cl.SendFrame(protocol.MEx.FrameTrade(market, code, start, count), protocol.ExTradeCache{Market: market})
	if err != nil {
		return nil, err
	}
	return r.([]protocol.ExTradeTick), nil
}

func (cl *Client) ExHistTrade(market uint8, code string, date uint32, start, count uint16) ([]protocol.ExTradeTick, error) {
	r, err := cl.SendFrame(protocol.MEx.FrameHistTrade(market, code, date, start, count), protocol.ExTradeCache{Market: market})
	if err != nil {
		return nil, err
	}
	return r.([]protocol.ExTradeTick), nil
}

func (cl *Client) ExBarsRange(market uint8, code string, date, date2 uint32) ([]protocol.ExRangeKline, error) {
	r, err := cl.SendFrame(protocol.MEx.FrameBarsRange(market, code, date, date2))
	if err != nil {
		return nil, err
	}
	return r.([]protocol.ExRangeKline), nil
}
