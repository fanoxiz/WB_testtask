package topcache

import (
	"fmt"
	"testing"

	"wb_test/internal/aggregator"
	"wb_test/internal/benchdata"
)

func BenchmarkCacheStore(b *testing.B) {
	sizes := benchdata.SnapshotSizes()
	for _, size := range sizes {
		if testing.Short() && size > 1000 {
			continue
		}
		b.Run(fmt.Sprintf("n/%d", size), func(b *testing.B) {
			cache, err := New(size)
			if err != nil {
				b.Fatalf("New() error = %v", err)
			}
			items := makeItems(size)
			stamp := benchdata.BaseTime()

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				cache.Store(items, stamp)
			}
		})
	}
}

func BenchmarkCacheLoad(b *testing.B) {
	sizes := benchdata.SnapshotSizes()
	for _, size := range sizes {
		if testing.Short() && size > 1000 {
			continue
		}
		b.Run(fmt.Sprintf("n/%d", size), func(b *testing.B) {
			cache, err := New(size)
			if err != nil {
				b.Fatalf("New() error = %v", err)
			}
			items := makeItems(size)
			cache.Store(items, benchdata.BaseTime())

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = cache.Load()
			}
		})
	}
}

func makeItems(count int) []aggregator.Item {
	queries := benchdata.GenerateQueries(count)
	items := make([]aggregator.Item, len(queries))
	for i, query := range queries {
		items[i] = aggregator.Item{Query: query, Count: uint64(len(queries) - i)}
	}
	return items
}
