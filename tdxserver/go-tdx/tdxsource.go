package tdxsource

import (
	"fmt"
	"log"
	"sync"
	"time"

	inx "github.com/stock-analysis/tdxlib"
)

var (
	defaultPool *Pool
	poolOnce    sync.Once
	poolErr error

	topHostsCount = 5
)

func GetPoolSizeByTime() int {
	now := time.Now()
	h := now.Hour()
	w := now.Weekday()

	if w == time.Saturday || w == time.Sunday {
		return 4
	}
	if h >= 0 && h < 6 {
		return 6
	}
	if (h >= 9 && h < 15) || (h == 9 && now.Minute() >= 30) {
		return 2
	}
	return 3
}

type Pool struct {
	pool     *inx.Pool
	poolSize int
}

func GetPool(size ...int) (*Pool, error) {
	poolOnce.Do(func() {
		var n int
		if len(size) > 0 && size[0] > 0 {
			n = size[0]
		} else {
			n = GetPoolSizeByTime()
		}
		log.Printf("[TDX] 连接池大小: %d (当前时段)", n)
		poolErr = initPool(n)
	})
	if poolErr != nil {
		return nil, poolErr
	}
	if defaultPool == nil {
		return nil, fmt.Errorf("TDX 连接池未初始化")
	}
	return defaultPool, nil
}

func initPool(size int) error {
	log.Println("[TDX] 正在对服务器进行自动测速...")
	all := SpeedTest()
	var alive []HostSpeed
	for _, h := range all {
		if h.Alive {
			alive = append(alive, h)
		}
	}
	if len(alive) == 0 {
		return fmt.Errorf("TDX 测速失败: 所有服务器均不可用")
	}

	if len(alive) > topHostsCount {
		alive = alive[:topHostsCount]
	}

	hosts := make([]string, len(alive))
	for i, h := range alive {
		hosts[i] = h.Address
		log.Printf("[TDX]   #%d %s 延迟=%dms ✓", i+1, h.Address, h.Latency)
	}

	dial := func() (*inx.Client, error) {
		return inx.DialHostsRange(hosts, inx.WithRedial())
	}
	p, err := inx.NewPool(dial, size)
	if err != nil {
		return fmt.Errorf("TDX 连接池初始化失败: %w", err)
	}
	defaultPool = &Pool{pool: p, poolSize: size}
	log.Printf("[TDX] 连接池就绪: %d 个连接, %d 个备用服务器", size, len(hosts))
	return nil
}

func (p *Pool) Do(fn func(c *inx.Client) error) error {
	return p.pool.Do(fn)
}

func (p *Pool) Size() int {
	return p.poolSize
}


var (
	defaultExPool *Pool
	exPoolMu      sync.Mutex
)

func GetExPool() (*Pool, error) {
	exPoolMu.Lock()
	defer exPoolMu.Unlock()

	if defaultExPool != nil {
		return defaultExPool, nil
	}

	hosts := inx.ExHosts
	aliveHosts := []string{}
	for _, host := range hosts {
		c, dialErr := inx.DialExHqNoRun(host)
		if dialErr == nil {
			c.Close()
			aliveHosts = append(aliveHosts, host)
		}
	}
	if len(aliveHosts) == 0 {
		aliveHosts = inx.ExHosts
	}

	dial := func() (*inx.Client, error) {
		return inx.DialExHqHosts(aliveHosts, inx.WithRedial())
	}
	p, err := inx.NewPool(dial, 2)
	if err != nil {
		return nil, err
	}
	defaultExPool = &Pool{pool: p, poolSize: 2}
	return defaultExPool, nil
}
