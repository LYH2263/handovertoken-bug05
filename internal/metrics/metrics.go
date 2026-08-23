package metrics

import "sync/atomic"

type Counters struct {
	issue   atomic.Int64
	consume atomic.Int64
	renew   atomic.Int64
	revoke  atomic.Int64
	expire  atomic.Int64
	sweep   atomic.Int64
}

func (c *Counters) Issue()   { c.issue.Add(1) }
func (c *Counters) Consume() { c.consume.Add(1) }
func (c *Counters) Renew()   { c.renew.Add(1) }
func (c *Counters) Revoke()  { c.revoke.Add(1) }
func (c *Counters) Expire()  { c.expire.Add(1) }
func (c *Counters) Sweep()   { c.sweep.Add(1) }

func (c *Counters) IssueCount() int64   { return c.issue.Load() }
func (c *Counters) ConsumeCount() int64 { return c.consume.Load() }
func (c *Counters) RenewCount() int64   { return c.renew.Load() }
func (c *Counters) RevokeCount() int64  { return c.revoke.Load() }
func (c *Counters) ExpireCount() int64  { return c.expire.Load() }
func (c *Counters) SweepCount() int64   { return c.sweep.Load() }
