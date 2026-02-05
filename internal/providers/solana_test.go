package providers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSolanaProbe_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":"ok"}`)) //nolint:errcheck // test mock
	}))
	defer srv.Close()

	ctx := context.Background()
	res := SolanaProbe(ctx, srv.URL, 2*time.Second)
	if !res.Healthy {
		t.Fatalf("expected healthy: %+v", res)
	}
	if res.LatencyMs < 0 {
		t.Errorf("latency_ms: got %d", res.LatencyMs)
	}
}

func TestSolanaProbe_WithSlot(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":200100}`)) //nolint:errcheck // test mock
	}))
	defer srv.Close()

	ctx := context.Background()
	res := SolanaProbe(ctx, srv.URL, 2*time.Second)
	if !res.Healthy {
		t.Fatalf("expected healthy: %+v", res)
	}
	if res.Slot != 200100 {
		t.Errorf("slot: got %d", res.Slot)
	}
}
