// Package main 演示使用内存适配器的发布订阅完整链路。
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/weiduole/wdl-nats/pkg/gateway"
	"github.com/weiduole/wdl-nats/pkg/message"
)

func main() {
	ctx := context.Background()
	g := gateway.New("wdl-nats-demo", nil, 4)
	defer g.Close()

	err := g.Subscribe(ctx, "live.room.*", func(_ context.Context, msg message.Message) error {
		fmt.Printf("received: subject=%s payload=%s\n", msg.Subject, string(msg.Payload))
		return nil
	})
	if err != nil {
		fmt.Println("subscribe error:", err)
		return
	}

	msg := message.Message{
		ID:        "demo-1",
		Subject:   "live.room.begin",
		Payload:   []byte("{\"room\":\"demo\"}"),
		CreatedAt: time.Now(),
	}
	if err := g.Publish(ctx, msg); err != nil {
		fmt.Println("publish error:", err)
		return
	}
	fmt.Printf("metrics: %+v\n", g.Metrics())
}
