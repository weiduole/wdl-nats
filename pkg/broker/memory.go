package broker

import (
	"context"
	"fmt"
	"sync"

	"github.com/weiduole/wdl-nats/pkg/message"
	"github.com/weiduole/wdl-nats/pkg/router"
)

// Memory 是进程内消息适配器，用于框架体验与单元测试，不提供持久化。
type Memory struct {
	mu   sync.RWMutex
	subs map[string]message.Handler
}

// NewMemory 创建空的内存适配器。
func NewMemory() *Memory {
	return &Memory{subs: make(map[string]message.Handler)}
}

// Publish 将消息按 Subject 分发给匹配的订阅者。
func (m *Memory) Publish(ctx context.Context, msg message.Message) error {
	m.mu.RLock()
	handlers := make([]message.Handler, 0, len(m.subs))
	for pattern, h := range m.subs {
		if router.Match(pattern, msg.Subject) {
			handlers = append(handlers, h)
		}
	}
	m.mu.RUnlock()
	for _, h := range handlers {
		if err := h(ctx, msg); err != nil {
			return err
		}
	}
	return nil
}

// Subscribe 按模式注册消费回调。
func (m *Memory) Subscribe(_ context.Context, pattern string, handler message.Handler) error {
	if pattern == "" || handler == nil {
		return fmt.Errorf("pattern and handler are required")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.subs[pattern] = handler
	return nil
}

// Close 清空订阅表。
func (m *Memory) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.subs = make(map[string]message.Handler)
	return nil
}
