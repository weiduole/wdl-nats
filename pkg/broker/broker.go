// Package broker 定义消息传输适配器契约。
package broker

import (
	"context"

	"github.com/weiduole/wdl-nats/pkg/message"
)

// Broker 是底层消息系统的最小抽象。
// 生产接入时可实现 NATS JetStream 等适配器，开源框架只依赖此接口。
type Broker interface {
	Publish(ctx context.Context, msg message.Message) error
	Subscribe(ctx context.Context, pattern string, handler message.Handler) error
	Close() error
}
