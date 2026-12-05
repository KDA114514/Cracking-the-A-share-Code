package tdx

import (
	"net"
	"strings"
	"sync"
	"time"

	"github.com/injoyai/base/safe"
	"github.com/injoyai/conv"
	"github.com/injoyai/logs"
)

const ExPort = "7727"

var (

	ExHosts = func() []string {
		lenGZ := len(ExGZHosts)
		lenSH := len(ExSHHosts)
		lenBJ := len(ExBJHosts)

		ls := make([]string, lenGZ+lenSH+lenBJ)
		copy(ls[:lenGZ], ExGZHosts)
		copy(ls[lenGZ:lenGZ+lenSH], ExSHHosts)
		copy(ls[lenGZ+lenSH:lenGZ+lenSH+lenBJ], ExBJHosts)
		return ls
	}()

	ExSHHosts = []string{
		"175.24.47.69",
		"150.158.9.199",
		"150.158.20.127",
		"49.235.119.116",
		"49.234.13.160",
		"123.60.173.210",
		"118.89.69.202",
	}

	ExBJHosts = []string{
		"112.74.214.43",
		"120.25.218.6",
		"43.139.173.246",
		"159.75.90.107",
		"106.52.170.195",
		"139.9.191.175",
	}

	ExGZHosts = []string{
		"116.205.143.214",
		"124.71.223.19",
		"113.45.175.47",
	}
)

func SortExHosts(timeout ...time.Duration) []string {

	_timeout := conv.Default(time.Second, timeout...)

	chMustOne := safe.NewCloser()

	mu := sync.Mutex{}
	ls := []string(nil)
	for _, host := range ExHosts {
		go func(host string) {
			addr := host
			if !strings.Contains(addr, ":") {
				addr += ":" + ExPort
			}

			now := time.Now()
			c, err := net.Dial("tcp", addr)
			if err != nil {
				logs.Err(err)
				return
			}
			c.Close()

			logs.Debugf("ExHost: %-15s  Speed: %s\n", host, time.Since(now))
			mu.Lock()
			ls = append(ls, host)
			mu.Unlock()
			chMustOne.Close()
		}(host)
	}

	<-time.After(_timeout)
	<-chMustOne.Done()

	ExHosts = ls

	return ls
}
