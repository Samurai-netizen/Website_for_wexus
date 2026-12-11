package ratelimit

import (
	"testing"
	"time"
)

func TestLimiter(t *testing.T) {
	now := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	l := New(5, time.Minute)
	l.SetClock(func() time.Time { return now })

	for i := 0; i < 5; i++ {
		if ok, _ := l.Allow("1.1.1.1"); !ok {
			t.Fatalf("запрос %d должен пройти", i+1)
		}
	}
	ok, wait := l.Allow("1.1.1.1")
	if ok || wait <= 0 {
		t.Fatalf("6-й запрос должен быть отклонён с ожиданием > 0, получено ok=%v wait=%v", ok, wait)
	}
	if ok, _ := l.Allow("2.2.2.2"); !ok {
		t.Fatal("другой IP не должен быть ограничен")
	}

	now = now.Add(12 * time.Second) // 5 токенов в минуту → 1 токен за 12 с
	if ok, _ := l.Allow("1.1.1.1"); !ok {
		t.Fatal("через 12 с должен восстановиться один токен")
	}

	now = now.Add(time.Hour)
	l.Cleanup()
	if len(l.buckets) != 0 {
		t.Fatalf("после очистки вёдра должны удалиться, осталось %d", len(l.buckets))
	}
}
