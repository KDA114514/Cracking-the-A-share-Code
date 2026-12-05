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

var (

	Hosts = func() []string {
		lenSH := len(SHHosts)
		lenBJ := len(BJHosts)
		lenGZ := len(GZHosts)
		lenWH := len(WHHosts)

		ls := make([]string, lenSH+lenBJ+lenGZ+lenWH)
		copy(ls[:lenSH], SHHosts)
		copy(ls[lenSH:lenSH+lenBJ], BJHosts)
		copy(ls[lenSH+lenBJ:lenSH+lenBJ+lenGZ], GZHosts)
		copy(ls[lenSH+lenBJ+lenGZ:lenSH+lenBJ+lenGZ+lenWH], WHHosts)
		return ls
	}()

	SHHosts = []string{
		"124.71.187.122",
		"122.51.120.217",
		"111.229.247.189",
		"122.51.232.182",
		"118.25.98.114",
		"124.70.199.56",
		"121.36.225.169",
		"123.60.70.228",
		"123.60.73.44",
		"124.70.133.119",
		"124.71.187.72",
		"123.60.84.66",
		"124.223.163.242",
		"150.158.160.2",
		"101.35.121.35",
		"111.231.113.208",
	}

	BJHosts = []string{
		"62.234.50.143",
		"81.70.151.186",
		"101.42.240.54",
		"101.43.159.194",
		"120.53.8.251",
		"152.136.191.169",
		"49.232.15.141",
		"82.156.174.84",
		"101.42.164.241",

	}

	GZHosts = []string{
		"124.71.9.153",
		"116.205.163.254",
		"116.205.171.132",
		"116.205.183.150",
		"111.230.186.52",
		"110.41.2.72",
		"110.41.147.114",
		"101.33.225.16",
		"175.178.112.197",
		"175.178.128.227",
		"43.139.95.83",
		"159.75.29.111",
		"43.139.18.171",
		"81.71.32.47",
		"129.204.230.128",
	}

	WHHosts = []string{
		"119.97.185.59",
	}
)

func SortHosts(timeout ...time.Duration) []string {

	_timeout := conv.Default(time.Second, timeout...)

	chMustOne := safe.NewCloser()

	mu := sync.Mutex{}
	ls := []string(nil)
	for _, host := range Hosts {
		go func(host string) {
			addr := host
			if !strings.Contains(addr, ":") {
				addr += ":7709"
			}

			now := time.Now()
			c, err := net.Dial("tcp", addr)
			if err != nil {
				logs.Err(err)
				return
			}
			c.Close()

			logs.Debugf("Host: %-15s  Speed: %s\n", host, time.Since(now))
			mu.Lock()
			ls = append(ls, host)
			mu.Unlock()
			chMustOne.Close()
		}(host)
	}

	<-time.After(_timeout)
	<-chMustOne.Done()

	Hosts = ls

	return ls
}
