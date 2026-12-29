// Package gateway 编排消息发布、订阅、流控与指标。
package gateway

import (
	"context"
	"fmt"

	"github.com/weiduole/wdl-nats/pkg/backpressure"
	"github.com/weiduole/wdl-nats/pkg/broker"
	"github.com/weiduole/wdl-nats/pkg/message"
	"github.com/weiduole/wdl-nats/pkg/observability"
)

// Gateway 是 wdl-nats 的框架入口，组合传输适配器与横切能力。
type Gateway struct {
	name    string
	broker  broker.Broker
	limiter *backpressure.Limiter
	metrics *observability.Counters
}

// New 创建网关实例；b 为空时使用内存适配器，maxConcurrent 控制消费并发上限。
func New(name string, b broker.Broker, maxConcurrent int) *Gateway {
	if b == nil {
		b = broker.NewMemory()
	}
	return &Gateway{
		name:    name,
		broker:  b,
		limiter: backpressure.NewLimiter(maxConcurrent),
		metrics: &observability.Counters{},
	}
}

// Name 返回网关名称。
func (g *Gateway) Name() string { return g.name }

// Publish 校验并发布消息。
func (g *Gateway) Publish(ctx context.Context, msg message.Message) error {
	if msg.ID == "" || msg.Subject == "" {
		return fmt.Errorf("message id and subject are required")
	}
	g.metrics.AddPublished()
	return g.broker.Publish(ctx, msg)
}

// Subscribe 注册带流控与指标统计的消费回调。
func (g *Gateway) Subscribe(ctx context.Context, pattern string, handler message.Handler) error {
	if handler == nil {
		return fmt.Errorf("handler is required")
	}
	wrapped := func(ctx context.Context, msg message.Message) error {
		err := g.limiter.Do(ctx, func(c context.Context) error { return handler(c, msg) })
		if err != nil {
			g.metrics.AddErrors()
			return err
		}
		g.metrics.AddConsumed()
		return nil
	}
	return g.broker.Subscribe(ctx, pattern, wrapped)
}

// Metrics 返回当前指标快照。
func (g *Gateway) Metrics() observability.Counters { return g.metrics.Snapshot() }

// Close 释放底层适配器资源。
func (g *Gateway) Close() error { return g.broker.Close() }
