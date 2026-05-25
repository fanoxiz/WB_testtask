package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"wb_test/internal/aggregator"
	"wb_test/internal/topcache"
)

func TestTopHandlerDefaultLimit(t *testing.T) {
	cache, err := topcache.New(100)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	items := make([]aggregator.Item, 12)
	for i := range items {
		items[i] = aggregator.Item{Query: "q" + strconv.Itoa(i), Count: uint64(12 - i)}
	}
	stamp := time.Date(2026, time.May, 25, 12, 0, 0, 0, time.UTC)
	cache.Store(items, stamp)

	h := NewTopHandler(cache, 100)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/trends/top", nil)
	rec := httptest.NewRecorder()

	h(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var resp TopResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode error: %v", err)
	}

	if len(resp.Items) != defaultTopN {
		t.Fatalf("items len = %d, want %d", len(resp.Items), defaultTopN)
	}
	if !resp.GeneratedAt.Equal(stamp) {
		t.Fatalf("generated_at = %v, want %v", resp.GeneratedAt, stamp)
	}
}

func TestTopHandlerLimitParam(t *testing.T) {
	cache, err := topcache.New(10)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	cache.Store([]aggregator.Item{{Query: "a", Count: 3}, {Query: "b", Count: 2}, {Query: "c", Count: 1}}, time.Now())

	h := NewTopHandler(cache, 10)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/trends/top?n=2", nil)
	rec := httptest.NewRecorder()

	h(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var resp TopResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode error: %v", err)
	}

	if len(resp.Items) != 2 {
		t.Fatalf("items len = %d, want 2", len(resp.Items))
	}
}

func TestTopHandlerInvalidLimit(t *testing.T) {
	cache, err := topcache.New(10)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	h := NewTopHandler(cache, 10)

	cases := []string{"n=0", "n=-1", "n=abc", "n=11"}
	for _, query := range cases {
		name := query
		req := httptest.NewRequest(http.MethodGet, "/api/v1/trends/top?"+query, nil)
		rec := httptest.NewRecorder()

		h(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("%s status = %d, want %d", name, rec.Code, http.StatusBadRequest)
		}
	}
}
