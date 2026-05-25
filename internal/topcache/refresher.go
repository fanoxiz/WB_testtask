package topcache

import (
	"context"
	"time"

	"wb_test/internal/aggregator"
)

func RunRefresher(ctx context.Context, agg *aggregator.Aggregator, cache *Cache, interval time.Duration) {
	if agg == nil || cache == nil || interval <= 0 {
		return
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	cache.Store(agg.ComputeTop(cache.Max()), time.Now())

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cache.Store(agg.ComputeTop(cache.Max()), time.Now())
		}
	}
}
