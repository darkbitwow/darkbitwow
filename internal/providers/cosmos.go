package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Cosmos status response (subset we need).
type cosmosStatus struct {
	Result struct {
		NodeInfo struct {
			Network string `json:"network"`
		} `json:"node_info"`
		SyncInfo struct {
			LatestBlockHeight string `json:"latest_block_height"`
			CatchingUp        bool   `json:"catching_up"`
		} `json:"sync_info"`
	} `json:"result"`
}

// Cosmos net_info response (subset).
type cosmosNetInfo struct {
	Result struct {
		NPeers string `json:"n_peers"`
	} `json:"result"`
}

// CosmosProbe runs CometBFT/Tendermint RPC checks.
func CosmosProbe(ctx context.Context, rpcURL string, timeout time.Duration) Result {
	var res Result
	res.RPCURL = rpcURL
	start := time.Now()
	client := &http.Client{Timeout: timeout}

	// GET /status
	statusURL := rpcURL + "/status"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, statusURL, nil)
	if err != nil {
		res.LastError = err.Error()
		return res
	}
	resp, err := client.Do(req)
	if err != nil {
		res.LastError = err.Error()
		res.LatencyMs = time.Since(start).Milliseconds()
		return res
	}
	defer func() { _ = resp.Body.Close() }() //nolint:errcheck // best-effort close after read
	if resp.StatusCode != http.StatusOK {
		res.LastError = fmt.Sprintf("status: %d", resp.StatusCode)
		res.LatencyMs = time.Since(start).Milliseconds()
		return res
	}
	var st cosmosStatus
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		res.LastError = "decode status: " + err.Error()
		res.LatencyMs = time.Since(start).Milliseconds()
		return res
	}
	res.ChainID = st.Result.NodeInfo.Network
	res.CatchingUp = st.Result.SyncInfo.CatchingUp
	if h := st.Result.SyncInfo.LatestBlockHeight; h != "" {
		var height int64
		if _, err := fmt.Sscanf(h, "%d", &height); err == nil {
			res.BlockHeight = height
		}
	}

	// GET /net_info
	netURL := rpcURL + "/net_info"
	req2, err := http.NewRequestWithContext(ctx, http.MethodGet, netURL, nil)
	if err != nil {
		res.Healthy = true
		res.LatencyMs = time.Since(start).Milliseconds()
		return res
	}
	resp2, err := client.Do(req2)
	if err != nil {
		res.Healthy = true
		res.LatencyMs = time.Since(start).Milliseconds()
		return res
	}
	defer func() { _ = resp2.Body.Close() }() //nolint:errcheck // best-effort close after read
	if resp2.StatusCode == http.StatusOK {
		var ni cosmosNetInfo
		if json.NewDecoder(resp2.Body).Decode(&ni) == nil {
			var n int
			if _, err := fmt.Sscanf(ni.Result.NPeers, "%d", &n); err == nil {
				res.PeerCount = n
			}
		}
	}

	res.Healthy = true
	res.LatencyMs = time.Since(start).Milliseconds()
	return res
}
