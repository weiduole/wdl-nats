// Package backpressure 提供轻量并发流控能力。
package backpressure

import "context"

// Limiter 通过信号量限制同时执行的消费任务数量。
type Limiter struct {
	sem chan struct{}
}

// NewLimiter 创建并发上限为 maxConcurrent 的流控器。
func NewLimiter(maxConcurrent int) *Limiter {
	if maxConcurrent <= 0 {
		maxConcurrent = 1
	}
	return &Limiter{sem: make(chan struct{}, maxConcurrent)}
}

// Do 在流控额度内执行 fn，context 取消时立即返回。
func (l *Limiter) Do(ctx context.Context, fn func(context.Context) error) error {
	select {
	case l.sem <- struct{}{}:
		defer func() { <-l.sem }()
		return fn(ctx)
	case <-ctx.Done():
		return ctx.Err()
	}
}
