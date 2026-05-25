package aggregator

import (
	"testing"
	"time"
)

func TestAggregatorComputeTop(t *testing.T) {
	agg, err := New(10*time.Second, 2*time.Second)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	now := time.Date(2026, time.May, 25, 12, 0, 0, 0, time.UTC)

	agg.AddAt("apple", now, now)
	agg.AddAt("banana", now, now)
	agg.AddAt("apple", now.Add(-1*time.Second), now)

	got := agg.ComputeTopAt(2, now)
	if len(got) != 2 {
		t.Fatalf("ComputeTopAt() len = %d, want 2", len(got))
	}

	if got[0].Query != "apple" || got[0].Count != 2 {
		t.Fatalf("top[0] = %+v, want apple:2", got[0])
	}

	if got[1].Query != "banana" || got[1].Count != 1 {
		t.Fatalf("top[1] = %+v, want banana:1", got[1])
	}
}

func TestAggregatorWindowExpiry(t *testing.T) {
	agg, err := New(5*time.Second, time.Second)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	start := time.Date(2026, time.May, 25, 12, 0, 0, 0, time.UTC)
	agg.AddAt("old", start, start)

	now := start.Add(6 * time.Second)
	agg.AddAt("new", now, now)

	got := agg.ComputeTopAt(10, now)
	if len(got) != 1 {
		t.Fatalf("ComputeTopAt() len = %d, want 1", len(got))
	}
	if got[0].Query != "new" {
		t.Fatalf("top[0].Query = %q, want new", got[0].Query)
	}
}
