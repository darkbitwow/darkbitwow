package agent

import (
	"context"
	"sync"
	"time"

	"github.com/gorusys/chainwatch/internal/config"
	"github.com/gorusys/chainwatch/internal/providers"
	"github.com/gorusys/chainwatch/internal/store"
)

// Runner runs probes on a schedule and updates the store.
type Runner struct {
	cfg      *config.Config
	store    *store.Store
	notifier Notifier
	metrics  Metrics
	cooldown map[string]time.Time
	mu       sync.Mutex
}

// Notifier is implemented by the Discord notifier.
type Notifier interface {
	NotifyTransition(chainName, chainType, rpcURL string, healthy bool, latencyMs int64, blockOrSlot int64, errMsg string)
	NotifyLatencyCrit(chainName, chainType, rpcURL string, latencyMs int64)
	NotifyConsecutiveFailures(chainName, chainType, rpcURL string, count int)
}

// Metrics is implemented by the metrics package.
type Metrics interface {
	SetProbeResult(chain, chainType, rpcURL string, healthy bool, latencyMs int64, blockHeight, slot int64, peerCount int, consecutiveFailures int)
}

// NewRunner creates a new agent runner.
func NewRunner(cfg *config.Config, st *store.Store, notifier Notifier, metrics Metrics) *Runner {
	return &Runner{
		cfg:      cfg,
		store:    st,
		notifier: notifier,
		metrics:  metrics,
		cooldown: make(map[string]time.Time),
	}
}

func (r *Runner) inCooldown(rpcURL string) bool {
	r.mu.Lock()
	t, ok := r.cooldown[rpcURL]
	r.mu.Unlock()
	if !ok {
		return false
	}
	if time.Now().Before(t) {
		return true
	}
	r.mu.Lock()
	delete(r.cooldown, rpcURL)
	r.mu.Unlock()
	return false
}

func (r *Runner) setCooldown(rpcURL string) {
	d := time.Duration(r.cfg.Thresholds.CooldownSeconds) * time.Second
	r.mu.Lock()
	r.cooldown[rpcURL] = time.Now().Add(d)
	r.mu.Unlock()
}

// RunOnce runs one probe cycle and returns statuses (for CLI check). No cooldown/history.
func RunOnce(ctx context.Context, cfg *config.Config) []store.ChainStatus {
	workerLimit := len(cfg.Chains)
	if workerLimit > 8 {
		workerLimit = 8
	}
	sem := make(chan struct{}, workerLimit)
	var wg sync.WaitGroup
	results := make([]store.ChainStatus, len(cfg.Chains))
	for i := range cfg.Chains {
		ch := &cfg.Chains[i]
		idx := i
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			timeout := time.Duration(ch.TimeoutMs) * time.Millisecond
			var res providers.Result
			for _, u := range ch.RPCUrls {
				switch ch.Type {
				case "cosmos":
					res = providers.CosmosProbe(ctx, u, timeout)
				case "solana":
					res = providers.SolanaProbe(ctx, u, timeout)
				default:
					res.LastError = "unknown type"
				}
				if res.Healthy {
					break
				}
			}
			results[idx] = resultToStatus(ch.Name, ch.Type, res)
		}()
	}
	wg.Wait()
	return results
}

func resultToStatus(chainName, chainType string, res providers.Result) store.ChainStatus {
	failures := 0
	if !res.Healthy {
		failures = 1
	}
	return store.ChainStatus{
		ChainName:           chainName,
		Type:                chainType,
		RPCURL:              res.RPCURL,
		Timestamp:           time.Now(),
		Healthy:             res.Healthy,
		LastError:           res.LastError,
		LatencyMs:           res.LatencyMs,
		BlockHeight:         res.BlockHeight,
		Slot:                res.Slot,
		PeerCount:           res.PeerCount,
		ConsecutiveFailures: failures,
	}
}

// Run starts the scheduled probe loop.
func (r *Runner) Run(ctx context.Context) {
	interval := r.cfg.IntervalDuration()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	r.tick(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.tick(ctx)
		}
	}
}

func (r *Runner) tick(ctx context.Context) {
	workerLimit := len(r.cfg.Chains)
	if workerLimit > 8 {
		workerLimit = 8
	}
	sem := make(chan struct{}, workerLimit)
	var wg sync.WaitGroup
	for i := range r.cfg.Chains {
		ch := &r.cfg.Chains[i]
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			r.probeChain(ctx, ch)
		}()
	}
	wg.Wait()
}

func (r *Runner) probeChain(ctx context.Context, ch *config.ChainConfig) {
	timeout := time.Duration(ch.TimeoutMs) * time.Millisecond
	var res providers.Result
	var usedURL string
	for _, u := range ch.RPCUrls {
		if r.inCooldown(u) {
			continue
		}
		switch ch.Type {
		case "cosmos":
			res = providers.CosmosProbe(ctx, u, timeout)
		case "solana":
			res = providers.SolanaProbe(ctx, u, timeout)
		default:
			res.LastError = "unknown type"
		}
		res.RPCURL = u
		usedURL = u
		if res.Healthy {
			break
		}
		r.setCooldown(u)
	}
	prev := r.getCurrent(ch.Name)
	st := resultToStatus(ch.Name, ch.Type, res)
	st.ConsecutiveFailures = prev.ConsecutiveFailures
	if res.Healthy {
		st.ConsecutiveFailures = 0
	} else {
		st.ConsecutiveFailures++
	}
	r.store.Record(st)
	if r.metrics != nil {
		r.metrics.SetProbeResult(ch.Name, ch.Type, usedURL, st.Healthy, st.LatencyMs, st.BlockHeight, st.Slot, st.PeerCount, st.ConsecutiveFailures)
	}
	if r.notifier != nil {
		r.notify(ctx, ch, prev, st, usedURL)
	}
}

func (r *Runner) getCurrent(chainName string) store.ChainStatus {
	for _, st := range r.store.Current() {
		if st.ChainName == chainName {
			return st
		}
	}
	return store.ChainStatus{}
}

func (r *Runner) notify(ctx context.Context, ch *config.ChainConfig, prev, st store.ChainStatus, rpcURL string) {
	if prev.Healthy != st.Healthy {
		r.notifier.NotifyTransition(ch.Name, ch.Type, rpcURL, st.Healthy, st.LatencyMs, st.BlockHeight+st.Slot, st.LastError)
	}
	if st.Healthy && st.LatencyMs >= int64(r.cfg.Thresholds.LatencyCritMS) {
		r.notifier.NotifyLatencyCrit(ch.Name, ch.Type, rpcURL, st.LatencyMs)
	}
	if st.ConsecutiveFailures > 0 && st.ConsecutiveFailures == r.cfg.Thresholds.ConsecutiveFailuresForAlert {
		r.notifier.NotifyConsecutiveFailures(ch.Name, ch.Type, rpcURL, st.ConsecutiveFailures)
	}
}
