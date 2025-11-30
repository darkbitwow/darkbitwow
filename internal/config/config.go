package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config is the root configuration.
type Config struct {
	Interval   string        `yaml:"interval"`
	Server     ServerConfig  `yaml:"server"`
	Thresholds Thresholds    `yaml:"thresholds"`
	Discord    DiscordConfig `yaml:"discord"`
	Chains     []ChainConfig `yaml:"chains"`
}

// ServerConfig holds HTTP server settings.
type ServerConfig struct {
	Host        string `yaml:"host"`
	Port        int    `yaml:"port"`
	MetricsPath string `yaml:"metrics_path"`
	EnablePprof bool   `yaml:"enable_pprof"`
	PprofBind   string `yaml:"pprof_bind"`
}

// Thresholds for alerts and cooldown.
type Thresholds struct {
	LatencyWarnMS               int `yaml:"latency_warn_ms"`
	LatencyCritMS               int `yaml:"latency_crit_ms"`
	ConsecutiveFailuresForAlert int `yaml:"consecutive_failures_for_alert"`
	CooldownSeconds             int `yaml:"cooldown_seconds"`
}

// DiscordConfig for webhook alerts.
type DiscordConfig struct {
	WebhookURL string `yaml:"webhook_url"`
	Mention    string `yaml:"mention"`
}

// ChainConfig defines one chain to monitor.
type ChainConfig struct {
	Name            string            `yaml:"name"`
	Type            string            `yaml:"type"`
	RPCUrls         []string          `yaml:"rpc_urls"`
	TimeoutMs       int               `yaml:"timeout_ms"`
	ExpectedChainID string            `yaml:"expected_chain_id"`
	Tags            map[string]string `yaml:"tags"`
}

// Load reads and parses the YAML config from path.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse yaml: %w", err)
	}
	return &cfg, nil
}

// Validate checks the config for required fields and allowed values.
func Validate(c *Config) error {
	if c == nil {
		return fmt.Errorf("config is nil")
	}
	if c.Interval != "" {
		if _, err := time.ParseDuration(c.Interval); err != nil {
			return fmt.Errorf("invalid interval %q: %w", c.Interval, err)
		}
	}
	if len(c.Chains) == 0 {
		return fmt.Errorf("at least one chain is required")
	}
	knownTypes := map[string]bool{"cosmos": true, "solana": true}
	for i, ch := range c.Chains {
		if ch.Name == "" {
			return fmt.Errorf("chain at index %d: name must not be empty", i)
		}
		if len(ch.RPCUrls) == 0 {
			return fmt.Errorf("chain %q: rpc_urls must not be empty", ch.Name)
		}
		for j, u := range ch.RPCUrls {
			if u == "" {
				return fmt.Errorf("chain %q: rpc_urls[%d] must not be empty", ch.Name, j)
			}
		}
		if !knownTypes[ch.Type] {
			return fmt.Errorf("chain %q: unknown type %q (allowed: cosmos, solana)", ch.Name, ch.Type)
		}
		if ch.TimeoutMs <= 0 {
			return fmt.Errorf("chain %q: timeout_ms must be positive", ch.Name)
		}
	}
	return nil
}

// IntervalDuration returns the parsed interval or a default.
func (c *Config) IntervalDuration() time.Duration {
	d, err := time.ParseDuration(c.Interval)
	if err != nil {
		return 15 * time.Second
	}
	return d
}
