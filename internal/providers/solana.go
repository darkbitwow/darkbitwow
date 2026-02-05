package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Solana JSON-RPC request/response.
type solanaReq struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      int           `json:"id"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params,omitempty"`
}

type solanaRes struct {
	Result interface{} `json:"result"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func solanaCall(ctx context.Context, client *http.Client, rpcURL, method string, params []interface{}) (interface{}, error) {
	body, err := json.Marshal(solanaReq{JSONRPC: "2.0", ID: 1, Method: method, Params: params})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, rpcURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }() //nolint:errcheck // best-effort close after read
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status: %d", resp.StatusCode)
	}
	var out solanaRes
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	if out.Error != nil {
		return nil, fmt.Errorf("%s", out.Error.Message)
	}
	return out.Result, nil
}

// SolanaProbe runs Solana JSON-RPC checks (getHealth, getSlot, getVersion).
func SolanaProbe(ctx context.Context, rpcURL string, timeout time.Duration) Result {
	var res Result
	res.RPCURL = rpcURL
	start := time.Now()
	client := &http.Client{Timeout: timeout}

	_, err := solanaCall(ctx, client, rpcURL, "getHealth", nil)
	if err != nil {
		res.LastError = err.Error()
		res.LatencyMs = time.Since(start).Milliseconds()
		return res
	}
	slot, err := solanaCall(ctx, client, rpcURL, "getSlot", nil)
	if err != nil {
		res.LastError = err.Error()
		res.LatencyMs = time.Since(start).Milliseconds()
		return res
	}
	switch v := slot.(type) {
	case float64:
		res.Slot = int64(v)
	case json.Number:
		if slot, err := v.Int64(); err == nil {
			res.Slot = slot
		}
	}
	_, _ = solanaCall(ctx, client, rpcURL, "getVersion", nil) //nolint:errcheck // optional version check
	res.Healthy = true
	res.LatencyMs = time.Since(start).Milliseconds()
	return res
}
