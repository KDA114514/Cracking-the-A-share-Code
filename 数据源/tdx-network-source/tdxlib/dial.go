// TCP 拨号连接 — NewTCPDial（默认端口 7709）与 NewHostDial（多主机轮询）构造连接函数。
package tdx

import (
	"context"
	"math/rand"
	"net"
	"strings"
	"time"

	"github.com/injoyai/ios"
	"github.com/injoyai/ios/module/tcp"
	"github.com/injoyai/logs"
	"github.com/stock-analysis/tdxlib/lib/db"
)

// DialDBFunc / DialClientFunc 是「延迟建立数据库 / 客户端连接」的函数类型。
//
// 原先声明在 manage.go（客户端管理器）里；2026-11-27 删除 Manage 整层时，
// codes/workday/gbbq 三个数据源仍在用这两个类型，故移到 dial.go 与其余拨号函数同处。
type (
	DialDBFunc     func() (*db.DB, error)
	DialClientFunc func() (*Client, error)
)

func NewTCPDial(addr string) ios.DialFunc {
	if !strings.Contains(addr, ":") {
		addr += ":7709"
	}
	return tcp.NewDial(addr)
}

func NewHostDial(hosts []string) ios.DialFunc {
	if len(hosts) == 0 {
		hosts = Hosts
	}
	index := 0

	return func(ctx context.Context) (ios.ReadWriteCloser, string, error) {
		defer func() { index++ }()
		if index >= len(hosts) {
			index = 0
		}
		addr := hosts[index]
		if !strings.Contains(addr, ":") {
			addr += ":7709"
		}
		c, err := net.Dial("tcp", addr)
		return c, addr, err
	}
}

func NewRandomDial(hosts []string) ios.DialFunc {
	if len(hosts) == 0 {
		hosts = Hosts
	}
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return func(ctx context.Context) (ios.ReadWriteCloser, string, error) {
		addr := hosts[r.Intn(len(hosts))]
		if !strings.Contains(addr, ":") {
			addr += ":7709"
		}
		c, err := net.Dial("tcp", addr)
		return c, addr, err
	}
}

func NewRangeDial(hosts []string) ios.DialFunc {
	if len(hosts) == 0 {
		hosts = Hosts
	}
	return func(ctx context.Context) (c ios.ReadWriteCloser, _ string, err error) {
		for i, addr := range hosts {
			select {
			case <-ctx.Done():
				return nil, "", ctx.Err()
			default:
			}
			if !strings.Contains(addr, ":") {
				addr += ":7709"
			}
			c, err = net.Dial("tcp", addr)
			if err == nil {
				return c, addr, nil
			}
			if i < len(hosts)-1 {
				//最后一个错误返回出去
				logs.Err(err, "等待2秒后尝试下一个服务地址...")
				<-time.After(time.Second * 2)
			}
		}
		return
	}
}

// NewExRangeDial 遍历扩展行情(TdxExHq)服务地址进行连接,成功则结束遍历(端口 7727)
func NewExRangeDial(hosts []string) ios.DialFunc {
	if len(hosts) == 0 {
		hosts = ExHosts
	}
	return func(ctx context.Context) (c ios.ReadWriteCloser, _ string, err error) {
		for i, addr := range hosts {
			select {
			case <-ctx.Done():
				return nil, "", ctx.Err()
			default:
			}
			if !strings.Contains(addr, ":") {
				addr += ":" + ExPort
			}
			c, err = net.Dial("tcp", addr)
			if err == nil {
				return c, addr, nil
			}
			if i < len(hosts)-1 {
				//最后一个错误返回出去
				logs.Err(err, "等待2秒后尝试下一个扩展行情服务地址...")
				<-time.After(time.Second * 2)
			}
		}
		return
	}
}
