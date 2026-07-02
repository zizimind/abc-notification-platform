// Package xsync holds small, generic, race-safe concurrency helpers.
package xsync

import (
	"context"
	"sync"
)

// ForEach applies fn to every item using at most `limit` concurrent goroutines.
// It returns the first non-nil error (cancelling the rest) and honors ctx.
// limit <= 0 means "one goroutine per item". It is generic over the element type,
// so callers get type safety without per-type pool code.
func ForEach[T any](ctx context.Context, items []T, limit int, fn func(context.Context, T) error) error {
	if len(items) == 0 {
		return nil
	}
	if limit <= 0 || limit > len(items) {
		limit = len(items)
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	sem := make(chan struct{}, limit)
	var (
		wg       sync.WaitGroup
		once     sync.Once
		firstErr error
	)
	for _, it := range items {
		if ctx.Err() != nil {
			break
		}
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			wg.Wait()
			return firstErr
		}
		wg.Add(1)
		go func(item T) {
			defer wg.Done()
			defer func() { <-sem }()
			if err := fn(ctx, item); err != nil {
				once.Do(func() {
					firstErr = err
					cancel()
				})
			}
		}(it)
	}
	wg.Wait()
	return firstErr
}
