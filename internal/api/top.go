package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"wb_test/internal/aggregator"
	"wb_test/internal/topcache"
)

const defaultTopN = 10

type TopResponse struct {
	Items       []aggregator.Item `json:"items"`
	GeneratedAt time.Time         `json:"generated_at"`
}

func NewTopHandler(cache *topcache.Cache, maxN int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if cache == nil {
			writeJSONError(w, http.StatusInternalServerError, "cache not configured")
			return
		}
		limit := defaultTopN
		if maxN > 0 && limit > maxN {
			limit = maxN
		}

		if raw := r.URL.Query().Get("n"); raw != "" {
			parsed, err := strconv.Atoi(raw)
			if err != nil || parsed < 1 || (maxN > 0 && parsed > maxN) {
				writeJSONError(w, http.StatusBadRequest, "invalid n")
				return
			}
			limit = parsed
		}

		snap := cache.Load()
		items := snap.Items
		if limit < len(items) {
			items = items[:limit]
		}

		result := make([]aggregator.Item, len(items))
		copy(result, items)

		writeJSON(w, http.StatusOK, TopResponse{
			Items:       result,
			GeneratedAt: snap.GeneratedAt,
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
