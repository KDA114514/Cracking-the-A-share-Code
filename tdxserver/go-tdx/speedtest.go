package tdxsource

import (
	"sort"
	"time"

	inx "github.com/stock-analysis/tdxlib"
)

type HostSpeed struct {
	Address string `json:"address"`
	Latency int64  `json:"latency_ms"`
	Alive   bool   `json:"alive"`
}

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
