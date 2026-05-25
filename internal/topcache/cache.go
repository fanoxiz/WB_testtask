package topcache

import (
	"errors"
	"sync/atomic"
	"time"

	"wb_test/internal/aggregator"
)

type Snapshot struct {
	Items       []aggregator.Item `json:"items"`
	GeneratedAt time.Time         `json:"generated_at"`
}

type Cache struct {
	max   int
	value atomic.Value
}

func New(max int) (*Cache, error) {
	if max <= 0 {
		return nil, errors.New("max must be positive")
	}

	c := &Cache{max: max}
	c.value.Store(&Snapshot{Items: []aggregator.Item{}})
	return c, nil
}

func (c *Cache) Max() int {
	return c.max
}

func (c *Cache) Store(items []aggregator.Item, generatedAt time.Time) {
	if len(items) > c.max {
		items = items[:c.max]
	}

	cloned := make([]aggregator.Item, len(items))
	copy(cloned, items)

	c.value.Store(&Snapshot{Items: cloned, GeneratedAt: generatedAt})
}

func (c *Cache) Load() *Snapshot {
	snap, _ := c.value.Load().(*Snapshot)
	if snap == nil {
		return &Snapshot{}
	}
	return snap
}
