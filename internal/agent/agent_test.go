package agent

import (
	"context"
	"testing"
	"time"

	"github.com/gorusys/chainwatch/internal/config"
	"github.com/gorusys/chainwatch/internal/store"
)

func TestRunOnce_ReturnsOnePerChain(t *testing.T) {
	cfg := &config.Config{
		Chains: []config.ChainConfig{
			{Name: "c1", Type: "cosmos", RPCUrls: []string{"https://invalid.invalid"}, TimeoutMs: 100},
			{Name: "c2", Type: "solana", RPCUrls: []string{"https://invalid.invalid"}, TimeoutMs: 100},
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	results := RunOnce(ctx, cfg)
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if results[0].ChainName != "c1" {
		t.Errorf("first chain name: got %q", results[0].ChainName)
	}
	if results[1].ChainName != "c2" {
		t.Errorf("second chain name: got %q", results[1].ChainName)
	}
}

func TestRunner_TickRecordsToStore(t *testing.T) {
	cfg := &config.Config{
		Chains: []config.ChainConfig{
			{Name: "x", Type: "cosmos", RPCUrls: []string{"https://invalid.invalid"}, TimeoutMs: 50},
		},
		Thresholds: config.Thresholds{CooldownSeconds: 1},
	}
	st := store.New()
	runner := NewRunner(cfg, st, nil, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	runner.tick(ctx)
	current := st.Current()
	if len(current) != 1 {
		t.Fatalf("expected 1 status, got %d", len(current))
	}
	if current[0].ChainName != "x" {
		t.Errorf("chain name: got %q", current[0].ChainName)
	}
}
