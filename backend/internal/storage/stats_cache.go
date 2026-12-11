package storage

import (
	"context"
	"sync"
	"time"
)

// StatsTTL — сколько секунд готовая статистика отдаётся из памяти без запроса к БД.
const StatsTTL = 10 * time.Second

// statsCache хранит последнюю статистику по каждому периоду (days).
// Любая запись в заявки увеличивает поколение gen, и старые значения перестают
// считаться актуальными, поэтому администратор сразу видит новую заявку.
// Одновременные запросы одного периода ждут один запрос к БД (single flight):
// при 20 одновременных клиентах агрегация по таблице выполняется один раз, а не 20.
type statsCache struct {
	mu    sync.Mutex
	gen   uint64
	items map[int]*statsEntry
}

type statsEntry struct {
	gen     uint64
	at      time.Time
	loading bool
	ready   chan struct{}
	st      Stats
	err     error
}

func (s *Store) invalidateStats() {
	s.cache.mu.Lock()
	s.cache.gen++
	s.cache.mu.Unlock()
}

// Stats возвращает статистику за days дней, по возможности из кэша.
func (s *Store) Stats(ctx context.Context, days int) (Stats, error) {
	c := &s.cache
	c.mu.Lock()
	if c.items == nil {
		c.items = map[int]*statsEntry{}
	}
	if e := c.items[days]; e != nil && e.gen == c.gen && (e.loading || time.Since(e.at) < StatsTTL) {
		ready := e.ready
		c.mu.Unlock()
		select {
		case <-ready:
		case <-ctx.Done():
			return Stats{}, ctx.Err()
		}
		if e.err == nil {
			return e.st, nil
		}
		return s.statsQuery(ctx, days) // загрузка у соседа не удалась — считаем сами
	}
	e := &statsEntry{gen: c.gen, loading: true, ready: make(chan struct{})}
	c.items[days] = e
	c.mu.Unlock()

	st, err := s.statsQuery(ctx, days)

	c.mu.Lock()
	e.st, e.err, e.at, e.loading = st, err, time.Now(), false
	if err != nil && c.items[days] == e {
		delete(c.items, days)
	}
	c.mu.Unlock()
	close(e.ready)
	return st, err
}
