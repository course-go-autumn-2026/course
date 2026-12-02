package task01

import (
	"sync"
	"time"
)

type Limiter struct {
	mu     sync.Mutex
	tokens float64
	burst  float64 // максимальный запас
	rate   float64 // токенов в секунду
	last   time.Time
	now    func() time.Time
}

func NewLimiter(burst int, rate float64, now func() time.Time) *Limiter {
	return &Limiter{tokens: float64(burst), burst: float64(burst), rate: rate, last: now(), now: now}
}

// Allow проверяет запас и тратит один токен при допуске. Освобождения токена не ждёт.
func (l *Limiter) Allow() bool {
	// TODO: реализуйте потокобезопасный token bucket.
	return false
}
