package kafka

import (
	"context"
	"sync"
	"time"
)

type memo[T any] struct {
	ttl time.Duration
	mu  sync.Mutex
	at  time.Time
	val T
}

func (m *memo[T]) get(ctx context.Context, fetch func(context.Context) (T, error)) (T, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.at.IsZero() && time.Since(m.at) < m.ttl {
		return m.val, nil
	}
	v, err := fetch(ctx)
	if err != nil {
		return v, err
	}
	m.val, m.at = v, time.Now()
	return v, nil
}

func (m *memo[T]) reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.at = time.Time{}
}
