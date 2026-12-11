// Package ratelimit — ограничение частоты запросов по ключу (IP-адресу)
// алгоритмом «ведро с токенами». Хранит состояние в памяти процесса,
// чего достаточно для одного экземпляра API.
package ratelimit

import (
	"math"
	"sync"
	"time"
)

type bucket struct {
	tokens float64
	last   time.Time
}

type Limiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	rate    float64 // токенов в секунду
	burst   float64 // ёмкость ведра
	now     func() time.Time
}

// New создаёт ограничитель: не больше burst запросов подряд,
// дальше — по одному каждые per/burst.
func New(burst int, per time.Duration) *Limiter {
	return &Limiter{
		buckets: map[string]*bucket{},
		rate:    float64(burst) / per.Seconds(),
		burst:   float64(burst),
		now:     time.Now,
	}
}

// Allow списывает токен. Если токенов нет, возвращает false и время до следующего.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	b.tokens = math.Min(l.burst, b.tokens+now.Sub(b.last).Seconds()*l.rate)
	b.last = now
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	wait := time.Duration((1 - b.tokens) / l.rate * float64(time.Second))
	return false, wait
}

// Cleanup удаляет полностью восстановившиеся вёдра, чтобы карта не росла бесконечно.
func (l *Limiter) Cleanup() {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	for k, b := range l.buckets {
		if b.tokens+now.Sub(b.last).Seconds()*l.rate >= l.burst {
			delete(l.buckets, k)
		}
	}
}

// SetClock подменяет часы (для тестов).
func (l *Limiter) SetClock(now func() time.Time) { l.now = now }
