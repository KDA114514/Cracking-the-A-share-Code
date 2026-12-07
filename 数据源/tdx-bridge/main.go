// tdx-bridge：把 Go 版通达信数据源（TCP 7709 二进制协议）包装成本机 JSON 服务。
//
// Python（app.py）与手机 app 只访问 http://127.0.0.1:9010，不直接碰行情服务器，
// 也不再用新浪/东财/腾讯的公网 HTTP 接口（避免反爬限流）。
package main

import (
	"context"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

var (
	startAt = time.Now()
	dataDir = "data"
)

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// lanIPs 列出本机非回环 IPv4，方便手机填地址。
func lanIPs() []string {
	var out []string
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return out
	}
	for _, a := range addrs {
		ipnet, ok := a.(*net.IPNet)
		if !ok || ipnet.IP.IsLoopback() {
			continue
		}
		if v4 := ipnet.IP.To4(); v4 != nil {
			out = append(out, v4.String())
		}
	}
	return out
}

func main() {
	addr := flag.String("addr", envOr("TDX_BRIDGE_ADDR", "0.0.0.0:9010"), "监听地址，如 0.0.0.0:9010（手机同一局域网可访问）或 127.0.0.1:9010（仅本机）")
	dd := flag.String("data", "data", "缓存目录")
	warm := flag.Bool("warm", true, "启动时后台预热代码表/板块/统计缓存")
	flag.Parse()

	dataDir = *dd
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		log.Fatalf("创建缓存目录失败: %v", err)
	}

	mux := http.NewServeMux()
	routes(mux)

	srv := &http.Server{
		Addr:              *addr,
		Handler:           withLogging(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	if *warm {
		go warmUp()
	}
	go func() {
		abs, _ := filepath.Abs(dataDir)
		log.Printf("[bridge] 玩转A股 · 通达信数据桥已启动: http://%s （缓存 %s）", *addr, abs)
		if strings.HasPrefix(*addr, "0.0.0.0") {
			for _, ip := range lanIPs() {
				log.Printf("[bridge] 局域网访问: http://%s%s", ip, strings.TrimPrefix(*addr, "0.0.0.0"))
			}
		}
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[bridge] 监听失败: %v", err)
		}
	}()

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	<-ch
	log.Println("[bridge] 正在退出…")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
