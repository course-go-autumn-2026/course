// Package testclock provides a clock advanced explicitly by the experiment or test.
package testclock

import (
	"sync/atomic"
	"time"
)

type Clock struct{ nanos atomic.Int64 }

func (c *Clock) Now() time.Time { return time.Unix(0, c.nanos.Load()) }

func (c *Clock) Advance(d time.Duration) { c.nanos.Add(int64(d)) }
