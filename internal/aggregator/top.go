package aggregator

import (
	"container/heap"
	"sort"

	"wb_test/internal/domain"
)

type minHeap []domain.TopItem

func (h minHeap) Len() int {
	return len(h)
}

func (h minHeap) Less(i, j int) bool {
	if h[i].Count == h[j].Count {
		return h[i].Query > h[j].Query
	}
	return h[i].Count < h[j].Count
}

func (h minHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *minHeap) Push(x any) {
	*h = append(*h, x.(domain.TopItem))
}

func (h *minHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

func topN(counts map[string]uint64, limit int) []domain.TopItem {
	if limit <= 0 || len(counts) == 0 {
		return nil
	}

	h := &minHeap{}
	heap.Init(h)
	for q, c := range counts {
		item := domain.TopItem{Query: q, Count: c}
		if h.Len() < limit {
			heap.Push(h, item)
			continue
		}
		root := (*h)[0]
		if c > root.Count || (c == root.Count && q < root.Query) {
			heap.Pop(h)
			heap.Push(h, item)
		}
	}

	out := make([]domain.TopItem, h.Len())
	copy(out, *h)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count == out[j].Count {
			return out[i].Query < out[j].Query
		}
		return out[i].Count > out[j].Count
	})
	return out
}
