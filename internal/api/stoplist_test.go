package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"wb_test/internal/stoplist"
)

func TestStoplistHandlerLifecycle(t *testing.T) {
	store := stoplist.New(nil)
	h := NewStoplistHandler(store)

	body := []byte(`{"word":"Spam Word"}`)
	req := httptest.NewRequest(http.MethodPost, stoplistBasePath, bytes.NewReader(body))
	rec := httptest.NewRecorder()
	h(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("post status = %d, want %d", rec.Code, http.StatusNoContent)
	}

	getReq := httptest.NewRequest(http.MethodGet, stoplistBasePath, nil)
	getRec := httptest.NewRecorder()
	h(getRec, getReq)

	if getRec.Code != http.StatusOK {
		t.Fatalf("get status = %d, want %d", getRec.Code, http.StatusOK)
	}

	var resp StoplistResponse
	if err := json.NewDecoder(getRec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if len(resp.Items) != 1 || resp.Items[0] != "spam word" {
		t.Fatalf("items = %v, want [spam word]", resp.Items)
	}

	deleteReq := httptest.NewRequest(http.MethodDelete, stoplistBasePath+"/spam%20word", nil)
	deleteRec := httptest.NewRecorder()
	h(deleteRec, deleteReq)

	if deleteRec.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, want %d", deleteRec.Code, http.StatusNoContent)
	}

	getRec = httptest.NewRecorder()
	h(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("get status = %d, want %d", getRec.Code, http.StatusOK)
	}
	resp = StoplistResponse{}
	if err := json.NewDecoder(getRec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if len(resp.Items) != 0 {
		t.Fatalf("items = %v, want empty", resp.Items)
	}
}

func TestStoplistHandlerInvalid(t *testing.T) {
	store := stoplist.New(nil)
	h := NewStoplistHandler(store)

	req := httptest.NewRequest(http.MethodPost, stoplistBasePath, bytes.NewReader([]byte(`{}`)))
	rec := httptest.NewRecorder()
	h(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("empty word status = %d, want %d", rec.Code, http.StatusBadRequest)
	}

	req = httptest.NewRequest(http.MethodPut, stoplistBasePath, nil)
	rec = httptest.NewRecorder()
	h(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("method status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}

	req = httptest.NewRequest(http.MethodGet, stoplistBasePath+"/word", nil)
	rec = httptest.NewRecorder()
	h(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("item method status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
