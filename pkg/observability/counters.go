// Package observability 提供框架级轻量指标采集。
package observability

import "sync/atomic"

// Counters 记录消息网关的关键计数。
type Counters struct {
	Published uint64
	Consumed  uint64
	Errors    uint64
}

// AddPublished 累加发布计数。
func (c *Counters) AddPublished() { atomic.AddUint64(&c.Published, 1) }

// AddConsumed 累加成功消费计数。
func (c *Counters) AddConsumed() { atomic.AddUint64(&c.Consumed, 1) }

// AddErrors 累加消费错误计数。
func (c *Counters) AddErrors() { atomic.AddUint64(&c.Errors, 1) }

// Snapshot 返回当前计数快照。
func (c *Counters) Snapshot() Counters {
	return Counters{
		Published: atomic.LoadUint64(&c.Published),
		Consumed:  atomic.LoadUint64(&c.Consumed),
		Errors:    atomic.LoadUint64(&c.Errors),
	}
}
