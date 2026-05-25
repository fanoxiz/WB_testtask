package aggregator

import (
	"fmt"
	"testing"
	"time"
)

func BenchmarkAdd(b *testing.B) {
	agg, err := New(5*time.Minute, 10*time.Second)
	if err != nil {
		b.Fatalf("New() error = %v", err)
	}

	now := time.Now()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		agg.AddAt("iphone", now, now)
	}
}

func BenchmarkComputeTop(b *testing.B) {
	agg, err := New(5*time.Minute, 10*time.Second)
	if err != nil {
		b.Fatalf("New() error = %v", err)
	}

	now := time.Now()
	queries := make([]string, 1000)
	for i := range queries {
		queries[i] = fmt.Sprintf("q%d", i)
	}
	for i := 0; i < 10000; i++ {
		agg.AddAt(queries[i%len(queries)], now, now)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = agg.ComputeTopAt(10, now)
	}
}
