package task01

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"example.com/limiter-practice/internal/testclock"
)

func TestInitialBurst(t *testing.T) {
	clock := new(testclock.Clock)
	l := NewLimiter(3, 2, clock.Now)
	for i, want := range []bool{true, true, true, false} {
		if got := l.Allow(); got != want {
			t.Fatalf("попытка %d: Allow() = %v, ожидалось %v", i+1, got, want)
		}
	}
}

func TestCapacityAfterIdle(t *testing.T) {
	clock := new(testclock.Clock)
	l := NewLimiter(3, 2, clock.Now)
	for range 3 {
		l.Allow()
	}
	clock.Advance(time.Hour)
	for i, want := range []bool{true, true, true, false} {
		if got := l.Allow(); got != want {
			t.Fatalf("после простоя, попытка %d: Allow() = %v, ожидалось %v", i+1, got, want)
		}
	}
}

func TestOneTokenForConcurrentCalls(t *testing.T) {
	clock := new(testclock.Clock)
	l := NewLimiter(1, 2, clock.Now)
	start := make(chan struct{})
	var allowed atomic.Int32
	var wg sync.WaitGroup
	for range 32 {
		wg.Go(func() {
			<-start
			if l.Allow() {
				allowed.Add(1)
			}
		})
	}
	close(start)
	wg.Wait()
	if got := allowed.Load(); got != 1 {
		t.Fatalf("с одним токеном прошло %d вызовов, ожидался один", got)
	}
}
