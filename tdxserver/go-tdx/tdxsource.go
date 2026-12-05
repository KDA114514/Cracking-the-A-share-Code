// Package tdxsource 提供通达信数据源统一接口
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
	// poolErr 提升为**包级**：poolOnce.Do 只保证「至多执行一次」，第二次调用时闭包
	// 不再执行，若错误存在局部变量里就会保持零值 nil ⇒ 首次初始化失败被永久掩盖，
	// 且返回 (nil, nil) 让调用方在 p.Do(...) 上空指针 panic。2026-09-28 审计修复。
	poolErr error

	// 连接时使用的最快服务器数量
	topHostsCount = 5
)

// GetPoolSizeByTime 根据当前时间返回合理的连接池大小
// 交易时间用2个连接避免给服务器压力，非交易时间适当放宽
func GetPoolSizeByTime() int {
	now := time.Now()
	h := now.Hour()
	w := now.Weekday()

	// 周末
	if w == time.Saturday || w == time.Sunday {
		return 4
	}
	// 凌晨（最清闲时段）
	if h >= 0 && h < 6 {
		return 6
	}
	// 交易时间 9:30-15:00
	if (h >= 9 && h < 15) || (h == 9 && now.Minute() >= 30) {
		return 2
	}
	// 盘后/非交易时间
	return 3
}

// Pool 封装 tdx-master 连接池
type Pool struct {
	pool     *inx.Pool
	poolSize int // 连接池大小
}

// GetPool 获取/创建全局单例连接池
// 不传size时根据当前时段自动选择大小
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
	// ⚠️ 必须读**包级** poolErr：poolOnce 只保证「至多执行一次」，第二次调用时闭包
	// 不再执行，原先的局部 err 会保持零值 nil ⇒ 首次初始化失败被掩盖，并返回
	// (nil, nil)，而 20+ 处调用点只判 err != nil 就继续 p.Do(...) ⇒ 空指针 panic。
	// 2026-09-28 审计修复。
	if poolErr != nil {
		return nil, poolErr
	}
	if defaultPool == nil {
		// 兜底：即便 poolErr 意外为空，也绝不返回 (nil, nil)
		return nil, fmt.Errorf("TDX 连接池未初始化")
	}
	return defaultPool, nil
}

func initPool(size int) error {
	// 1. 自动测速，选出最快服务器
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

	// 取前 N 个最快服务器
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

// Do 从池中获取连接执行操作
func (p *Pool) Do(fn func(c *inx.Client) error) error {
	return p.pool.Do(fn)
}

// Size 返回连接池大小
func (p *Pool) Size() int {
	return p.poolSize
}

// ========== ExHq 扩展行情连接池 ==========

var (
	defaultExPool *Pool
	exPoolMu      sync.Mutex
)

// GetExPool 获取/创建全局 ExHq 连接池单例
func GetExPool() (*Pool, error) {
	exPoolMu.Lock()
	defer exPoolMu.Unlock()

	if defaultExPool != nil {
		return defaultExPool, nil
	}

	hosts := inx.ExHosts
	aliveHosts := []string{}
	for _, host := range hosts {
		// 用 DialExHqNoRun：这里只探测「能否连上」，紧接着就 Close。
		// 用 DialExHq 会启动后台读循环，其 initAllReader 读 Client.buf 与本行 Close
		// 写 Client.buf 无同步（-race 实测的数据竞争，见 tdxlib.DialWithNoRun 注释）。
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
