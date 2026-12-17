// Package abuse manages bounded in-process request budgets.
package abuse

import (
	"sync"
	"time"
)

const maxEntries = 4096

type window struct {
	used  int
	until time.Time
}

// Limiter tracks one independent per-key budget.
type Limiter struct {
	mu          sync.Mutex
	entries     map[string]*window
	now         func() time.Time
	limit       int
	period      time.Duration
	capacity    int
	nextCleanup time.Time
}

func New(limit int, period time.Duration) *Limiter {
	return &Limiter{
		entries: make(map[string]*window), now: time.Now,
		limit: limit, period: period, capacity: maxEntries,
	}
}

// Reserve charges an attempt immediately. The returned function can release the
// charge if the request did not count toward the budget.
func (l *Limiter) Reserve(key string) (func(), time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if !now.Before(l.nextCleanup) {
		for key, entry := range l.entries {
			if !now.Before(entry.until) {
				delete(l.entries, key)
			}
		}
		l.nextCleanup = now.Add(time.Minute)
	}

	entry := l.entries[key]
	if entry == nil || !now.Before(entry.until) {
		if entry == nil && len(l.entries) >= l.capacity {
			return nil, l.nextCleanup.Sub(now)
		}
		entry = &window{until: now.Add(l.period)}
		l.entries[key] = entry
	}
	if entry.used >= l.limit {
		return nil, entry.until.Sub(now)
	}
	entry.used++

	return func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.entries[key] == entry {
			entry.used--
			if entry.used == 0 {
				delete(l.entries, key)
			}
		}
	}, 0
}

// Delay reports the active wait without charging or creating a key.
func (l *Limiter) Delay(key string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	entry := l.entries[key]
	if entry != nil && entry.used >= l.limit {
		return max(0, entry.until.Sub(l.now()))
	}
	return 0
}
