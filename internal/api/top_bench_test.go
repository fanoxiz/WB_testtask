package api

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"wb_test/internal/aggregator"
	"wb_test/internal/benchdata"
	"wb_test/internal/topcache"
)

func BenchmarkTopHandler(b *testing.B) {
	sizes := benchdata.SnapshotSizes()
	limits := benchdata.TopLimits()
	parallels := []int{1, 2, 4, 8}

	for _, size := range sizes {
		if testing.Short() && size > 1000 {
			continue
		}
		cache, err := topcache.New(size)
		if err != nil {
			b.Fatalf("New() error = %v", err)
		}
		items := makeItems(size)
		cache.Store(items, benchdata.BaseTime())
		h := NewTopHandler(cache, size)

		for _, limit := range limits {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/trends/top?n="+strconv.Itoa(limit), nil)
			for _, par := range parallels {
				label := fmt.Sprintf("size/%d/n/%d/par/%d", size, limit, par)
				b.Run(label, func(b *testing.B) {
					b.ReportAllocs()
					b.ResetTimer()
					b.SetParallelism(par)
					b.RunParallel(func(pb *testing.PB) {
						for pb.Next() {
							rec := httptest.NewRecorder()
							h(rec, req)
							_ = rec.Result()
						}
					})
				})
			}
		}
	}
}

func BenchmarkTopHandlerHTTP(b *testing.B) {
	sizes := benchdata.SnapshotSizes()
	limits := benchdata.TopLimits()
	parallels := []int{1, 2, 4, 8}

	for _, size := range sizes {
		if testing.Short() && size > 1000 {
			continue
		}
		cache, err := topcache.New(size)
		if err != nil {
			b.Fatalf("New() error = %v", err)
		}
		items := makeItems(size)
		cache.Store(items, benchdata.BaseTime())
		h := NewTopHandler(cache, size)

		mux := http.NewServeMux()
		mux.HandleFunc("/api/v1/trends/top", h)
		srv := httptest.NewServer(mux)
		client := srv.Client()
		client.Timeout = 2 * time.Second

		for _, limit := range limits {
			url := srv.URL + "/api/v1/trends/top?n=" + strconv.Itoa(limit)
			for _, par := range parallels {
				label := fmt.Sprintf("size/%d/n/%d/par/%d", size, limit, par)
				b.Run(label, func(b *testing.B) {
					b.ReportAllocs()
					b.ResetTimer()
					b.SetParallelism(par)
					b.RunParallel(func(pb *testing.PB) {
						for pb.Next() {
							resp, err := client.Get(url)
							if err != nil {
								b.Errorf("http get error: %v", err)
								return
							}
							_, _ = io.Copy(io.Discard, resp.Body)
							_ = resp.Body.Close()
							if resp.StatusCode != http.StatusOK {
								b.Errorf("status = %d", resp.StatusCode)
								return
							}
						}
					})
				})
			}
		}
		srv.Close()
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
