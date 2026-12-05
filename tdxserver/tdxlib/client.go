// 通达信客户端核心 — 封装连接、日志级别（LevelDebug/LevelRead 等）与选项（WithDebug）。
// 基于 injoyai/ios 通信层，整合 protocol 协议模型与 bse 北交所代码。
// 行情/板块/成交/K 线等请求方法已按主题拆出（quote.go/block.go/trade.go/index.go/kline.go，2026-08-15）。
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

// 数据源默认值（原在 manage.go；2026-11-27 删除 Manage 整层后仍被 codes/gbbq/workday/quote 使用）
const (
	DefaultRetry       = 3
	DefaultDatabaseDir = "./data/database"
)

// WithDebug 是否打印通讯数据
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

// WithRedial 断线重连
func WithRedial(b ...bool) client.Option {
	return func(c *client.Client) {
		c.SetRedial(b...)
	}
}

// DialDefault 默认连接方式
func DialDefault(op ...client.Option) (cli *Client, err error) {
	op = append([]client.Option{WithRedial()}, op...)
	return DialHostsRange(Hosts, op...)
}

// Dial 与服务器建立连接
func Dial(addr string, op ...client.Option) (cli *Client, err error) {
	return DialWith(NewTCPDial(addr), op...)
}

// DialNoRun 同 Dial，但不启动后台读取循环（见 DialWithNoRun）。
func DialNoRun(addr string, op ...client.Option) (cli *Client, err error) {
	return DialWithNoRun(NewTCPDial(addr), op...)
}

// DialHosts 与服务器建立连接,多个服务器轮询,开启重试生效
func DialHosts(hosts []string, op ...client.Option) (cli *Client, err error) {
	return DialWith(NewHostDial(hosts), op...)
}

// DialHostsRandom 与服务器建立连接,多个服务器随机连接
func DialHostsRandom(hosts []string, op ...client.Option) (cli *Client, err error) {
	return DialWith(NewRandomDial(hosts), op...)
}

// DialHostsRange 遍历设置的服务地址进行连接,成功则结束遍历
func DialHostsRange(hosts []string, op ...client.Option) (cli *Client, err error) {
	return DialWith(NewRangeDial(hosts), op...)
}

// DialWith 与服务器建立连接
func DialWith(dial ios.DialFunc, op ...client.Option) (cli *Client, err error) {
	return dialWith(dial, true, op...)
}

// DialWithNoRun 同 DialWith，但**不启动后台读取循环**。
//
// 用途：只需验证「能连上并握手」的场景（如测速）。DialWith 的 `go Client.Run()`
// 会让后台 goroutine 执行 initAllReader 读取 Client.buf，而紧随其后的 Close 会把
// Client.buf 置 nil —— injoyai/ios v1.2.6 client.go:169（读）与 :249（写）之间没有
// 同步，是数据竞争（-race 实测：SetReadWriteCloser.func3 vs initAllReader）；
// 且该 buf 取自全局 sync.Pool，归还池的同时被读会造成跨连接脏读。
// 不启动读取循环即不存在竞争方。ios v1.2.6 已是上游最新版，无修复版可升级。
//
// 代价：该连接不会读取响应，只适合「拨号 + 握手」用途。
func DialWithNoRun(dial ios.DialFunc, op ...client.Option) (cli *Client, err error) {
	return dialWith(dial, false, op...)
}

func dialWith(dial ios.DialFunc, run bool, op ...client.Option) (cli *Client, err error) {

	cli = &Client{
		Wait: wait.New(time.Second * 2),
		m:    maps.NewSafe(),
	}

	cli.Client, err = client.Dial(dial, func(c *client.Client) {
		c.Logger.Debug(true)                //关闭日志打印
		c.Logger.SetLevel(LevelInfo)        //设置日志级别
		c.Logger.WithHEX()                  //以HEX显示
		c.SetOption(op...)                  //自定义选项
		c.SetOption(client.WithWriteSafe()) //并发写串行化（2026-11-22 审查 P0）：
		// 使用 io 的 OnWrite 钩子串行化 Write。go-tdx 的 Gbbq 包级单例会与 HTTP 并发请求、
		// cron 更新共用同一个 conn；不加锁时两帧字节交错，服务端解析错位、响应按 MsgID 串台。
		c.Event.OnReadFrom = protocol.ReadFrom         //分包
		c.Event.OnDealMessage = cli.handlerDealMessage //解析数据并处理
		c.Event.OnConnected = func(c *client.Client) error {
			// 半开连接自愈（2026-11-22 审查 P0；同日复核修正上一版）：
			//   服务器半开（TCP 不断、不再回包）会永久卡在 ReadAck，连接池没有健康检查/重连
			//   ⇒ 该 conn 永久失效，表现为「所有 TDX 请求超时、重启才好」。
			//   ⚠️ 不能用 ios 的 SetReadTimeout：它的实现只等一次 timer 就 CloseWithErr，
			//   **从不读 Info.ReadTime**（注释声称的"距上次读数据超时"与实现不符），
			//   实际效果是「连接固定寿命 N 秒」—— 实测服务器每 200ms 持续发数据也准点断开，
			//   盘后批量补数/Gbbq.Update 会周期性撞断连窗口。
			//   改为自建看门狗：handlerDealMessage 每收到一条响应就刷新 lastRecv，
			//   这里每 15s 检查一次，90s 没有任何数据才关连接、让重拨逻辑接管。
			atomic.StoreInt64(&cli.lastRecv, 0) //新连接从"零收包"起算，避免沿用上条连接的旧时间
			go cli.watchIdle(c)
			//30秒发送一个心跳包(主动写，服务器正常时会回 TypeHeart)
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
	*client.Client              //客户端实例
	Wait           *wait.Entity //异步回调,设置超时时间,超时则返回错误
	m              *maps.Safe   //有部分解析需要用到代码,返回数据获取不到,固请求的时候缓存下
	msgID          uint32       //消息id,使用SendFrame自动累加
	lastRecv       int64        //最近一次收到服务器数据的时间(UnixNano,0=本次连接还没收到),atomic 读写(供半开看门狗)
}

// 半开连接看门狗参数：15s 检查一次，连续 90s 一个字节都没收到就判定半开。
// 90s = 心跳 30s 的三倍余量，正常行情/补数期间不会误杀。
const (
	idleCheckInterval = 15 * time.Second
	idleTimeout       = 90 * time.Second
)

// watchIdle 半开连接看门狗：连接存活期间每 idleCheckInterval 检查一次
// 「距最后一次收到服务器数据已经多久」，超过 idleTimeout 就关连接、让重拨逻辑接管。
//
// 与 ios 自带 SetReadTimeout 的区别（2026-11-22 复核实测）：后者只等一次 timer 就
// CloseWithErr、**不随读流量重置**（Info.ReadTime 写了但 timeout 不读）⇒ 实际是
// 「连接固定寿命 N 秒」，持续有数据的连接也会被准点掐断；本函数按「空闲」判定，
// 忙连接不受影响。
func (cl *Client) watchIdle(c *client.Client) {
	start := time.Now()
	// 在循环外取一次关闭信号：Closer 管的是「单次连接」生命周期，每次重连 ios 都会
	// Closer.Reset()（内部 done = make(chan struct{})，见 base/safe/safe_closer.go），
	// 若在 select 里内联调用 c.Done() ——
	//   · c.Done() 是 Runner 的**全局**生命周期，重拨时不会关，goroutine 永不退出；
	//   · 内联 c.Closer.Done() 会在重连后读到新 channel，旧 goroutine 同样永远等不到。
	// 两种写法都会「每次重连泄漏一个 goroutine」⇒ 必须在建连时固定这一条连接的 done。
	done := c.Closer.Done()
	ticker := time.NewTicker(idleCheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return //本条连接已关闭（正常关闭 / 被判定半开 / 已重拨），看门狗退出
		case <-ticker.C:
			last := atomic.LoadInt64(&cl.lastRecv)
			if last == 0 {
				last = start.UnixNano() //本次连接还没收到过任何响应：从建连时刻起算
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

// handlerDealMessage 处理服务器响应的数据
func (cl *Client) handlerDealMessage(c *client.Client, msg ios.Acker) {

	//任何一条响应(含心跳回包)都刷新"最近收到数据"的时间，供半开看门狗判定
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

	//从缓存中获取数据,响应数据中不同类型有不同的处理方式,但是响应无返回该类型,固根据消息id进行缓存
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

	// ---- 扩展行情(TdxExHq) ----
	case protocol.TypeExSetup:
		// 握手响应忽略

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

// SetTimeout 设置超时时间
func (cl *Client) SetTimeout(t time.Duration) {
	cl.Wait.SetTimeout(t)
}

// SendFrame 发送数据,并等待响应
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

// GetCount 获取市场内的股票数量
func (cl *Client) GetCount(exchange protocol.Exchange) (*protocol.CountResp, error) {
	f := protocol.MCount.Frame(exchange)
	result, err := cl.SendFrame(f)
	if err != nil {
		return nil, err
	}
	return result.(*protocol.CountResp), nil
}

// GetCode 获取市场内指定范围内的所有证券代码,一次固定返回1000只,上证股票有效范围370-1480
// 上证前370只是395/399开头的(中证500/总交易等辅助类),在后面的话是一些100开头的国债
// 600开头的股票是上证A股，属于大盘股，其中6006开头的股票是最早上市的股票， 6016开头的股票为大盘蓝筹股；900开头的股票是上证B股；
// 000开头的股票是深证A股，001、002开头的股票也都属于深证A股， 其中002开头的股票是深证A股中小企业股票；200开头的股票是深证B股；
// 300开头的股票是创业板股票；400开头的股票是三板市场股票。
func (cl *Client) GetCode(exchange protocol.Exchange, start uint16) (*protocol.CodeResp, error) {
	f := protocol.MCode.Frame(exchange, start)
	result, err := cl.SendFrame(f)
	if err != nil {
		return nil, err
	}
	return result.(*protocol.CodeResp), nil
}

// GetCodeAll 通过多次请求的方式获取全部证券代码
func (cl *Client) GetCodeAll(exchange protocol.Exchange) (*protocol.CodeResp, error) {
	resp := &protocol.CodeResp{}

	//通达信没有北交所代码列表,通过爬虫的方式从北交所官网获取,放在这里是为了方便业务逻辑
	//不放在extend包时防止循环引用
	//todo 这是临时方案,等通达信有北交所代码列表时再改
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

// GetStockCodeAll 获取所有股票代码,带前缀例sz000001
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

// GetETFCodeAll 获取所有ETF代码,带前缀例sz159399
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

// GetIndexCodeAll 获取所有指数代码,带前缀例sz399001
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
