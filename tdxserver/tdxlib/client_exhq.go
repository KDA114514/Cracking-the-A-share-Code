// 扩展行情客户端连接 — DialExHq/DialExHqDefault/DialExHqHosts 轮询 ExHosts 建立扩展行情连接。
// 默认带 WithRedial 自动重连。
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

// DialExHqDefault 连接默认扩展行情服务器(轮询 ExHosts)。
func DialExHqDefault(op ...client.Option) (*Client, error) {
	op = append([]client.Option{WithRedial()}, op...)
	return DialExHqHosts(ExHosts, op...)
}

// DialExHq 连接指定扩展行情服务器。
func DialExHq(addr string, op ...client.Option) (*Client, error) {
	return dialExHqWith(tcp.NewDial(exHqAddr(addr)), true, op...)
}

// DialExHqNoRun 同 DialExHq，但不启动后台读取循环（见 DialWithNoRun）。
func DialExHqNoRun(addr string, op ...client.Option) (*Client, error) {
	return dialExHqWith(tcp.NewDial(exHqAddr(addr)), false, op...)
}

// exHqAddr 未带端口时补默认扩展行情端口。
func exHqAddr(addr string) string {
	if !strings.Contains(addr, ":") {
		addr += ":" + ExPort
	}
	return addr
}

// DialExHqHosts 连接扩展行情服务器,多服务器轮询。
func DialExHqHosts(hosts []string, op ...client.Option) (*Client, error) {
	return dialExHqWith(NewExRangeDial(hosts), true, op...)
}

// dialExHqWith 建立扩展行情连接:握手用 ExSetup,心跳用品种数量请求。
// run=false 时不启动后台读取循环（见 DialWithNoRun）。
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
		// 并发写串行化（2026-11-22 复核补齐）：扩展行情是 2 连接常驻池，被 9 个 ExHq API
		// 与 go-backend/tdx/ex_handler.go 共用，不加锁时两帧字节交错 → 服务端解析错位、
		// 响应按 MsgID 串台。标准行情 dialWith 早已加，这里原来漏了。
		c.SetOption(client.WithWriteSafe())
		c.Event.OnReadFrom = protocol.ReadFrom
		c.Event.OnDealMessage = cli.handlerDealMessage
		c.Event.OnConnected = func(c *client.Client) error {
			// 半开连接看门狗（2026-11-22 复核补齐，根因同标准行情）：扩展行情池没有健康检查，
			// 服务器半开时该 conn 永久失效、每次请求白等 10s（ExHq 池 Wait 超时）。
			atomic.StoreInt64(&cli.lastRecv, 0)
			go cli.watchIdle(c)
			// 握手(响应忽略)
			if _, err := c.Write(protocol.MEx.FrameSetup().Bytes()); err != nil {
				c.Close()
				return err
			}
			// 心跳:30s 发送品种数量请求(响应无等待者,被丢弃)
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

// ---- 扩展行情 API ----

// ExMarkets 市场代码表。
func (cl *Client) ExMarkets() ([]protocol.ExMarket, error) {
	r, err := cl.SendFrame(protocol.MEx.FrameMarkets())
	if err != nil {
		return nil, err
	}
	return r.([]protocol.ExMarket), nil
}

// ExCount 全部品种数量。
func (cl *Client) ExCount() (int, error) {
	r, err := cl.SendFrame(protocol.MEx.FrameCount())
	if err != nil {
		return 0, err
	}
	return r.(int), nil
}

// ExInstruments 品种(代码)列表,分页。
func (cl *Client) ExInstruments(start uint32, count uint16) ([]protocol.ExInstrument, error) {
	r, err := cl.SendFrame(protocol.MEx.FrameInstrument(start, count))
	if err != nil {
		return nil, err
	}
	return r.([]protocol.ExInstrument), nil
}

// ExQuote 单品种五档行情。
func (cl *Client) ExQuote(market uint8, code string) (*protocol.ExQuote, error) {
	r, err := cl.SendFrame(protocol.MEx.FrameQuote(market, code))
	if err != nil {
		return nil, err
	}
	return r.(*protocol.ExQuote), nil
}

// ExQuoteList 批量行情列表(category 2=港股 3=期货)。
func (cl *Client) ExQuoteList(market, category uint8, start, count uint16) ([]protocol.ExQuoteListItem, error) {
	r, err := cl.SendFrame(protocol.MEx.FrameQuoteList(market, start, count), protocol.ExQuoteListCache{Category: category})
	if err != nil {
		return nil, err
	}
	return r.([]protocol.ExQuoteListItem), nil
}

// ExBars K线(category 同标准 KLINE 类型)。
func (cl *Client) ExBars(category, market uint8, code string, start, count uint16) ([]protocol.ExKline, error) {
	r, err := cl.SendFrame(protocol.MEx.FrameBars(category, market, code, start, count), protocol.ExBarsCache{Category: category})
	if err != nil {
		return nil, err
	}
	return r.([]protocol.ExKline), nil
}

// ExMinute 当日分时。
func (cl *Client) ExMinute(market uint8, code string) ([]protocol.ExMinuteTick, error) {
	r, err := cl.SendFrame(protocol.MEx.FrameMinute(market, code))
	if err != nil {
		return nil, err
	}
	return r.([]protocol.ExMinuteTick), nil
}

// ExHistMinute 历史分时(date=YYYYMMDD)。
func (cl *Client) ExHistMinute(market uint8, code string, date uint32) ([]protocol.ExMinuteTick, error) {
	r, err := cl.SendFrame(protocol.MEx.FrameHistMinute(market, code, date))
	if err != nil {
		return nil, err
	}
	return r.([]protocol.ExMinuteTick), nil
}

// ExTrade 当日分笔成交。
func (cl *Client) ExTrade(market uint8, code string, start, count uint16) ([]protocol.ExTradeTick, error) {
	r, err := cl.SendFrame(protocol.MEx.FrameTrade(market, code, start, count), protocol.ExTradeCache{Market: market})
	if err != nil {
		return nil, err
	}
	return r.([]protocol.ExTradeTick), nil
}

// ExHistTrade 历史分笔成交(date=YYYYMMDD)。
func (cl *Client) ExHistTrade(market uint8, code string, date uint32, start, count uint16) ([]protocol.ExTradeTick, error) {
	r, err := cl.SendFrame(protocol.MEx.FrameHistTrade(market, code, date, start, count), protocol.ExTradeCache{Market: market})
	if err != nil {
		return nil, err
	}
	return r.([]protocol.ExTradeTick), nil
}

// ExBarsRange 历史K线区间(date/date2=YYYYMMDD)。
func (cl *Client) ExBarsRange(market uint8, code string, date, date2 uint32) ([]protocol.ExRangeKline, error) {
	r, err := cl.SendFrame(protocol.MEx.FrameBarsRange(market, code, date, date2))
	if err != nil {
		return nil, err
	}
	return r.([]protocol.ExRangeKline), nil
}
