package kafka

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestMemo(t *testing.T) {
	m := memo[int]{ttl: time.Hour}
	calls := 0
	fetch := func(context.Context) (int, error) { calls++; return calls, nil }
	ctx := context.Background()

	if _, err := m.get(ctx, func(context.Context) (int, error) { return 0, errors.New("down") }); err == nil {
		t.Fatal("want error")
	}
	if v, _ := m.get(ctx, fetch); v != 1 {
		t.Fatalf("error was cached: got %d", v)
	}
	if v, _ := m.get(ctx, fetch); v != 1 || calls != 1 {
		t.Fatalf("not cached: v=%d calls=%d", v, calls)
	}
	m.reset()
	if v, _ := m.get(ctx, fetch); v != 2 {
		t.Fatalf("reset ignored: got %d", v)
	}
}

func TestMemoCoalescesConcurrentCalls(t *testing.T) {
	m := memo[int]{ttl: time.Hour}
	var mu sync.Mutex
	calls := 0
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			m.get(context.Background(), func(context.Context) (int, error) {
				mu.Lock()
				calls++
				mu.Unlock()
				time.Sleep(10 * time.Millisecond)
				return 1, nil
			})
		})
	}
	wg.Wait()
	if calls != 1 {
		t.Fatalf("want 1 fetch, got %d", calls)
	}
}
