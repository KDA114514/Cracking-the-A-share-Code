// 通达信服务器测速工具
package tdxsource

import (
	"sort"
	"time"

	inx "github.com/stock-analysis/tdxlib"
)

// HostSpeed 服务器测速结果
type HostSpeed struct {
	Address string `json:"address"`
	Latency int64  `json:"latency_ms"`
	Alive   bool   `json:"alive"`
}

// SpeedTest 对所有 TDX 服务器进行测速，返回按延迟排序的结果
//
// 用 DialNoRun（不启动后台读取循环）：测速只验证「能连上并握手」，拨号后立刻 Close。
// 若用 Dial，其内部 `go Client.Run()` 的后台 goroutine 会在 Close 写 Client.buf 的同时
// 读同一字段（-race 实测的数据竞争，见 tdxlib.DialWithNoRun 注释）。
func SpeedTest() []HostSpeed {
	var results []HostSpeed
	for _, addr := range inx.Hosts {
		start := time.Now()
		c, err := inx.DialNoRun(addr, inx.WithDebug(false))
		elapsed := time.Since(start).Milliseconds()
		if err != nil {
			results = append(results, HostSpeed{
				Address: addr,
				Latency: elapsed,
				Alive:   false,
			})
			continue
		}
		c.Close()
		results = append(results, HostSpeed{
			Address: addr,
			Latency: elapsed,
			Alive:   true,
		})
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].Alive != results[j].Alive {
			return results[i].Alive
		}
		return results[i].Latency < results[j].Latency
	})
	return results
}

// ExSpeedTest 对所有 ExHq 扩展行情服务器进行测速
//
// 同 SpeedTest，用 DialExHqNoRun 避开拨号后立刻 Close 与后台读循环的数据竞争。
func ExSpeedTest() []HostSpeed {
	var results []HostSpeed
	for _, addr := range inx.ExHosts {
		start := time.Now()
		c, err := inx.DialExHqNoRun(addr)
		elapsed := time.Since(start).Milliseconds()
		if err != nil {
			results = append(results, HostSpeed{
				Address: addr,
				Latency: elapsed,
				Alive:   false,
			})
			continue
		}
		c.Close()
		results = append(results, HostSpeed{
			Address: addr,
			Latency: elapsed,
			Alive:   true,
		})
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].Alive != results[j].Alive {
			return results[i].Alive
		}
		return results[i].Latency < results[j].Latency
	})
	return results
}
