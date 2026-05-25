package antifraud

import (
	"errors"
	"hash/fnv"
	"sync"
	"time"
)

type Deduper struct {
	window      time.Duration
	bucket      time.Duration
	windowNanos int64
	bucketNanos int64
	buckets     []dedupBucket
}

type dedupBucket struct {
	mu    sync.Mutex
	start int64
	seen  map[uint64]struct{}
}

func New(window, bucket time.Duration) (*Deduper, error) {
	if window <= 0 || bucket <= 0 {
		return nil, errors.New("window and bucket must be positive")
	}
	if window < bucket {
		return nil, errors.New("window must be >= bucket")
	}
	if window%bucket != 0 {
		return nil, errors.New("window must be a multiple of bucket")
	}

	count := int(window / bucket)
	if count <= 0 {
		return nil, errors.New("invalid bucket count")
	}

	return &Deduper{
		window:      window,
		bucket:      bucket,
		windowNanos: int64(window),
		bucketNanos: int64(bucket),
		buckets:     make([]dedupBucket, count),
	}, nil
}

func (d *Deduper) Allow(userID, query string, eventTime time.Time) bool {
	return d.AllowAt(userID, query, eventTime, time.Now())
}

func (d *Deduper) AllowAt(userID, query string, eventTime, now time.Time) bool {
	if d == nil || query == "" || eventTime.IsZero() {
		return false
	}
	if now.IsZero() {
		now = time.Now()
	}
	if eventTime.After(now) {
		eventTime = now
	}
	if now.Sub(eventTime) > d.window {
		return false
	}

	start := bucketStart(eventTime, d.bucketNanos)
	idx := int((start / d.bucketNanos) % int64(len(d.buckets)))
	b := &d.buckets[idx]

	key := hashKey(userID, query)

	b.mu.Lock()
	if b.start != start {
		b.start = start
		if b.seen == nil {
			b.seen = make(map[uint64]struct{})
		} else {
			clear(b.seen)
		}
	}
	if _, exists := b.seen[key]; exists {
		b.mu.Unlock()
		return false
	}
	b.seen[key] = struct{}{}
	b.mu.Unlock()

	return true
}

func bucketStart(ts time.Time, bucketNanos int64) int64 {
	nanos := ts.UnixNano()
	return nanos - (nanos % bucketNanos)
}

func hashKey(userID, query string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(userID))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(query))
	return h.Sum64()
}
