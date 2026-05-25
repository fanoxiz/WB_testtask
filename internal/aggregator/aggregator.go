package aggregator

import (
	"container/heap"
	"errors"
	"sort"
	"sync"
	"time"
)

type Item struct {
	Query string `json:"query"`
	Count uint64 `json:"count"`
}

type Aggregator struct {
	window      time.Duration
	bucket      time.Duration
	windowNanos int64
	bucketNanos int64
	buckets     []bucket
	now         func() time.Time
}

type bucket struct {
	mu     sync.Mutex
	start  int64
	counts map[string]uint64
}

func New(window, bucket time.Duration) (*Aggregator, error) {
	return NewWithClock(window, bucket, time.Now)
}

func NewWithClock(window, bucketDuration time.Duration, now func() time.Time) (*Aggregator, error) {
	if now == nil {
		return nil, errors.New("now func is nil")
	}
	if window <= 0 || bucketDuration <= 0 {
		return nil, errors.New("window and bucket must be positive")
	}
	if window < bucketDuration {
		return nil, errors.New("window must be >= bucket")
	}
	if window%bucketDuration != 0 {
		return nil, errors.New("window must be a multiple of bucket")
	}

	count := int(window / bucketDuration)
	if count <= 0 {
		return nil, errors.New("invalid bucket count")
	}

	return &Aggregator{
		window:      window,
		bucket:      bucketDuration,
		windowNanos: int64(window),
		bucketNanos: int64(bucketDuration),
		buckets:     make([]bucket, count),
		now:         now,
	}, nil
}

func (a *Aggregator) Add(query string, eventTime time.Time) bool {
	return a.AddAt(query, eventTime, a.now())
}

func (a *Aggregator) AddAt(query string, eventTime, now time.Time) bool {
	if query == "" || eventTime.IsZero() {
		return false
	}
	if now.IsZero() {
		now = time.Now()
	}
	if eventTime.After(now) {
		eventTime = now
	}
	if now.Sub(eventTime) > a.window {
		return false
	}

	start := bucketStart(eventTime, a.bucketNanos)
	idx := int((start / a.bucketNanos) % int64(len(a.buckets)))
	b := &a.buckets[idx]

	b.mu.Lock()
	if b.start != start {
		b.start = start
		if b.counts == nil {
			b.counts = make(map[string]uint64)
		} else {
			clear(b.counts)
		}
	}
	b.counts[query]++
	b.mu.Unlock()

	return true
}

func (a *Aggregator) ComputeTop(limit int) []Item {
	return a.ComputeTopAt(limit, a.now())
}

func (a *Aggregator) ComputeTopAt(limit int, now time.Time) []Item {
	if limit <= 0 {
		return nil
	}
	if now.IsZero() {
		now = time.Now()
	}

	counts := make(map[string]uint64)
	nowNanos := now.UnixNano()

	for i := range a.buckets {
		b := &a.buckets[i]
		b.mu.Lock()
		start := b.start
		if start == 0 {
			b.mu.Unlock()
			continue
		}
		age := nowNanos - start
		if age < 0 || age >= a.windowNanos {
			b.mu.Unlock()
			continue
		}
		for q, c := range b.counts {
			counts[q] += c
		}
		b.mu.Unlock()
	}

	if len(counts) == 0 {
		return nil
	}

	h := &itemHeap{}
	heap.Init(h)

	for q, c := range counts {
		item := Item{Query: q, Count: c}
		if h.Len() < limit {
			heap.Push(h, item)
			continue
		}
		if better(item, (*h)[0]) {
			heap.Pop(h)
			heap.Push(h, item)
		}
	}

	result := make([]Item, h.Len())
	for i := len(result) - 1; i >= 0; i-- {
		result[i] = heap.Pop(h).(Item)
	}

	sort.Slice(result, func(i, j int) bool {
		return better(result[i], result[j])
	})

	return result
}

func bucketStart(ts time.Time, bucketNanos int64) int64 {
	nanos := ts.UnixNano()
	return nanos - (nanos % bucketNanos)
}

func better(a, b Item) bool {
	if a.Count != b.Count {
		return a.Count > b.Count
	}
	return a.Query < b.Query
}

type itemHeap []Item

func (h itemHeap) Len() int { return len(h) }

func (h itemHeap) Less(i, j int) bool {
	if h[i].Count != h[j].Count {
		return h[i].Count < h[j].Count
	}
	return h[i].Query > h[j].Query
}

func (h itemHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *itemHeap) Push(x interface{}) {
	*h = append(*h, x.(Item))
}

func (h *itemHeap) Pop() interface{} {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}
