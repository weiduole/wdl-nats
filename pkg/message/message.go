// Package message 定义 wdl-nats 的统一消息信封与处理契约。
package message

import (
	"context"
	"time"
)

// Message 表示框架内流转的一条消息。
// 字段保持最小化，业务载荷由 Payload 承载，避免框架耦合具体业务结构。
type Message struct {
	ID        string
	Subject   string
	Payload   []byte
	Headers   map[string]string
	CreatedAt time.Time
}

// Handler 处理一条消息并返回错误。
// 返回 error 表示消费失败，由调用方决定重试或丢弃策略。
type Handler func(ctx context.Context, msg Message) error
