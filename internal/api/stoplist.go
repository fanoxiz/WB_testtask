package api

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"wb_test/internal/domain"
	"wb_test/internal/stoplist"
)

const stoplistBasePath = "/api/v1/admin/stoplist"

type StoplistRequest struct {
	Word string `json:"word"`
}

type StoplistResponse struct {
	Items []string `json:"items"`
}

func NewStoplistHandler(store stoplist.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if store == nil {
			writeJSONError(w, http.StatusInternalServerError, "stoplist not configured")
			return
		}

		path := r.URL.Path
		if path == stoplistBasePath || path == stoplistBasePath+"/" {
			switch r.Method {
			case http.MethodGet:
				writeJSON(w, http.StatusOK, StoplistResponse{Items: store.List()})
				return
			case http.MethodPost:
				var req StoplistRequest
				dec := json.NewDecoder(r.Body)
				if err := dec.Decode(&req); err != nil {
					writeJSONError(w, http.StatusBadRequest, "invalid body")
					return
				}
				word := domain.NormalizeQuery(req.Word)
				if word == "" {
					writeJSONError(w, http.StatusBadRequest, "word is empty")
					return
				}
				store.Add(word)
				w.WriteHeader(http.StatusNoContent)
				return
			default:
				methodNotAllowed(w, "GET, POST")
				return
			}
		}

		if strings.HasPrefix(path, stoplistBasePath+"/") {
			wordPart := strings.TrimPrefix(path, stoplistBasePath+"/")
			if wordPart == "" {
				writeJSONError(w, http.StatusBadRequest, "word is empty")
				return
			}
			decoded, err := url.PathUnescape(wordPart)
			if err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid word")
				return
			}
			word := domain.NormalizeQuery(decoded)
			if word == "" {
				writeJSONError(w, http.StatusBadRequest, "word is empty")
				return
			}

			switch r.Method {
			case http.MethodDelete:
				store.Remove(word)
				w.WriteHeader(http.StatusNoContent)
				return
			default:
				methodNotAllowed(w, "DELETE")
				return
			}
		}

		writeJSONError(w, http.StatusNotFound, "not found")
	}
}

func methodNotAllowed(w http.ResponseWriter, allow string) {
	w.Header().Set("Allow", allow)
	writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
}
