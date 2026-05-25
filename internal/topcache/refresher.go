package topcache

import (
	"context"
	"time"

	"wb_test/internal/aggregator"
)

type Filter interface {
	Contains(query string) bool
}

func RunRefresher(ctx context.Context, agg *aggregator.Aggregator, cache *Cache, interval time.Duration, filter Filter) {
	if agg == nil || cache == nil || interval <= 0 {
		return
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	storeSnapshot(agg, cache, filter)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			storeSnapshot(agg, cache, filter)
		}
	}
}

func storeSnapshot(agg *aggregator.Aggregator, cache *Cache, filter Filter) {
	items := agg.ComputeTop(cache.Max())
	if filter != nil {
		filtered := make([]aggregator.Item, 0, len(items))
		for _, item := range items {
			if filter.Contains(item.Query) {
				continue
			}
			filtered = append(filtered, item)
		}
		items = filtered
	}
	cache.Store(items, time.Now())
}
