package xsync

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestForEachRespectsLimit(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var cur, max int
	items := make([]int, 200)
	err := ForEach(context.Background(), items, 8, func(_ context.Context, _ int) error {
		mu.Lock()
		cur++
		if cur > max {
			max = cur
		}
		mu.Unlock()
		time.Sleep(time.Millisecond)
		mu.Lock()
		cur--
		mu.Unlock()
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if max > 8 {
		t.Fatalf("observed concurrency %d exceeded limit 8", max)
	}
}

func TestForEachReturnsFirstError(t *testing.T) {
	t.Parallel()
	boom := errors.New("boom")
	err := ForEach(context.Background(), []int{1, 2, 3, 4}, 2, func(_ context.Context, i int) error {
		if i == 3 {
			return boom
		}
		return nil
	})
	if !errors.Is(err, boom) {
		t.Fatalf("want boom, got %v", err)
	}
}
