package providers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCosmosProbe_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/status":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"result":{"node_info":{"network":"cosmoshub-4"},"sync_info":{"latest_block_height":"12345","catching_up":false}}}`)) //nolint:errcheck // test mock
		case "/net_info":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"result":{"n_peers":"50"}}`)) //nolint:errcheck // test mock
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	ctx := context.Background()
	res := CosmosProbe(ctx, srv.URL, 2*time.Second)
	if !res.Healthy {
		t.Fatalf("expected healthy: %+v", res)
	}
	if res.ChainID != "cosmoshub-4" {
		t.Errorf("chain_id: got %q", res.ChainID)
	}
	if res.BlockHeight != 12345 {
		t.Errorf("block_height: got %d", res.BlockHeight)
	}
	if res.PeerCount != 50 {
		t.Errorf("peer_count: got %d", res.PeerCount)
	}
	if res.LatencyMs < 0 {
		t.Errorf("latency_ms: got %d", res.LatencyMs)
	}
}

func TestCosmosProbe_StatusFail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	ctx := context.Background()
	res := CosmosProbe(ctx, srv.URL, 2*time.Second)
	if res.Healthy {
		t.Fatal("expected unhealthy")
	}
	if res.LastError == "" {
		t.Fatal("expected last_error set")
	}
}
