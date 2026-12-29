// Package main 提供 wdl-nats 框架的最小启动入口。
package main

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"

	"github.com/weiduole/wdl-nats/pkg/gateway"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	g := gateway.New("wdl-nats", nil, 16)
	defer g.Close()

	fmt.Println("wdl-nats framework skeleton started; press Ctrl+C to exit")
	<-ctx.Done()
	fmt.Println("wdl-nats stopped")
}
