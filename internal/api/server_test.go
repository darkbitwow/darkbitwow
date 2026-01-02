package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorusys/chainwatch/internal/config"
	"github.com/gorusys/chainwatch/internal/store"
)

func TestHealthz(t *testing.T) {
	cfg := &config.Config{}
	st := store.New()
	srv := NewServer(cfg, st)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("code: got %d", rec.Code)
	}
	if rec.Body.String() != "ok" {
		t.Errorf("body: got %q", rec.Body.String())
	}
}

func TestV1Status(t *testing.T) {
	cfg := &config.Config{}
	st := store.New()
	st.Record(store.ChainStatus{ChainName: "test", Type: "cosmos", Healthy: true})
	srv := NewServer(cfg, st)
	req := httptest.NewRequest(http.MethodGet, "/v1/status", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("code: got %d", rec.Code)
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Errorf("content-type: got %q", rec.Header().Get("Content-Type"))
	}
}

func TestV1StatusHistory_NoChain(t *testing.T) {
	cfg := &config.Config{}
	st := store.New()
	srv := NewServer(cfg, st)
	req := httptest.NewRequest(http.MethodGet, "/v1/status/history", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("code: got %d", rec.Code)
	}
}
