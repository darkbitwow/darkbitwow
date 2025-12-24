package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Prometheus metrics for chainwatch.
var (
	ProbeSuccess = promauto.NewGaugeVec(
		prometheus.GaugeOpts{Name: "chainwatch_probe_success", Help: "1 if last probe succeeded, 0 otherwise"},
		[]string{"chain", "type", "rpc_url"},
	)
	RPCLatencyMs = promauto.NewGaugeVec(
		prometheus.GaugeOpts{Name: "chainwatch_rpc_latency_ms", Help: "RPC latency in milliseconds"},
		[]string{"chain", "type", "rpc_url"},
	)
	BlockHeight = promauto.NewGaugeVec(
		prometheus.GaugeOpts{Name: "chainwatch_block_height", Help: "Latest block height (cosmos)"},
		[]string{"chain", "type", "rpc_url"},
	)
	Slot = promauto.NewGaugeVec(
		prometheus.GaugeOpts{Name: "chainwatch_slot", Help: "Latest slot (solana)"},
		[]string{"chain", "type", "rpc_url"},
	)
	PeerCount = promauto.NewGaugeVec(
		prometheus.GaugeOpts{Name: "chainwatch_peer_count", Help: "Number of peers (cosmos)"},
		[]string{"chain", "type", "rpc_url"},
	)
	ConsecutiveFailures = promauto.NewGaugeVec(
		prometheus.GaugeOpts{Name: "chainwatch_consecutive_failures", Help: "Consecutive probe failures"},
		[]string{"chain", "type", "rpc_url"},
	)
	BuildInfo = promauto.NewGaugeVec(
		prometheus.GaugeOpts{Name: "chainwatch_build_info", Help: "Build information"},
		[]string{"version", "commit", "date"},
	)
)

// SetBuildInfo sets the build info gauge. Call with version, commit, date (e.g. from ldflags).
func SetBuildInfo(version, commit, date string) {
	BuildInfo.WithLabelValues(version, commit, date).Set(1)
}

// Collector implements agent.Metrics.
type Collector struct{}

func (Collector) SetProbeResult(chain, chainType, rpcURL string, healthy bool, latencyMs int64, blockHeight, slot int64, peerCount int, consecutiveFailures int) {
	val := 0.0
	if healthy {
		val = 1
	}
	ProbeSuccess.WithLabelValues(chain, chainType, rpcURL).Set(val)
	RPCLatencyMs.WithLabelValues(chain, chainType, rpcURL).Set(float64(latencyMs))
	BlockHeight.WithLabelValues(chain, chainType, rpcURL).Set(float64(blockHeight))
	Slot.WithLabelValues(chain, chainType, rpcURL).Set(float64(slot))
	PeerCount.WithLabelValues(chain, chainType, rpcURL).Set(float64(peerCount))
	ConsecutiveFailures.WithLabelValues(chain, chainType, rpcURL).Set(float64(consecutiveFailures))
}
