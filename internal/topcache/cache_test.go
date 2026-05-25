package topcache

import (
	"testing"
	"time"

	"wb_test/internal/aggregator"
)

func TestNewCacheInvalidMax(t *testing.T) {
	if _, err := New(0); err == nil {
		t.Fatalf("New(0) error = nil, want error")
	}
}

func TestCacheStoreTruncate(t *testing.T) {
	cache, err := New(2)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	items := []aggregator.Item{{Query: "a", Count: 3}, {Query: "b", Count: 2}, {Query: "c", Count: 1}}
	stamp := time.Unix(10, 0)
	cache.Store(items, stamp)

	snap := cache.Load()
	if len(snap.Items) != 2 {
		t.Fatalf("Load() len = %d, want 2", len(snap.Items))
	}
	if snap.Items[0].Query != "a" || snap.Items[1].Query != "b" {
		t.Fatalf("Load() items = %+v, want [a b]", snap.Items)
	}
	if !snap.GeneratedAt.Equal(stamp) {
		t.Fatalf("GeneratedAt = %v, want %v", snap.GeneratedAt, stamp)
	}

	items[0].Query = "z"
	if snap.Items[0].Query != "a" {
		t.Fatalf("snapshot mutated: %q", snap.Items[0].Query)
	}
}
