package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad_ValidFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.yaml")
	err := os.WriteFile(path, []byte(`
interval: "10s"
chains:
  - name: "test"
    type: "cosmos"
    rpc_urls: ["https://example.com"]
    timeout_ms: 3000
`), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Interval != "10s" {
		t.Errorf("interval: got %q", cfg.Interval)
	}
	if len(cfg.Chains) != 1 {
		t.Fatalf("chains: got %d", len(cfg.Chains))
	}
	if cfg.Chains[0].Name != "test" || cfg.Chains[0].Type != "cosmos" {
		t.Errorf("chain: got %+v", cfg.Chains[0])
	}
}

func TestValidate_EmptyChainName(t *testing.T) {
	cfg := &Config{
		Chains: []ChainConfig{{Name: "", Type: "cosmos", RPCUrls: []string{"https://x.com"}, TimeoutMs: 1000}},
	}
	err := Validate(cfg)
	if err == nil {
		t.Fatal("expected error for empty chain name")
	}
}

func TestValidate_EmptyRPCUrls(t *testing.T) {
	cfg := &Config{
		Chains: []ChainConfig{{Name: "c", Type: "cosmos", RPCUrls: nil, TimeoutMs: 1000}},
	}
	err := Validate(cfg)
	if err == nil {
		t.Fatal("expected error for empty rpc_urls")
	}
}

func TestValidate_UnknownType(t *testing.T) {
	cfg := &Config{
		Chains: []ChainConfig{{Name: "c", Type: "unknown", RPCUrls: []string{"https://x.com"}, TimeoutMs: 1000}},
	}
	err := Validate(cfg)
	if err == nil {
		t.Fatal("expected error for unknown type")
	}
}

func TestValidate_Valid(t *testing.T) {
	cfg := &Config{
		Chains: []ChainConfig{
			{Name: "cosmos", Type: "cosmos", RPCUrls: []string{"https://a.com"}, TimeoutMs: 1000},
			{Name: "sol", Type: "solana", RPCUrls: []string{"https://b.com"}, TimeoutMs: 2000},
		},
	}
	if err := Validate(cfg); err != nil {
		t.Fatal(err)
	}
}

func TestIntervalDuration(t *testing.T) {
	cfg := &Config{Interval: "20s"}
	d := cfg.IntervalDuration()
	if d.Seconds() != 20 {
		t.Errorf("got %v", d)
	}
	cfg.Interval = "invalid"
	d = cfg.IntervalDuration()
	if d != 15*1e9 {
		t.Errorf("default: got %v", d)
	}
}
