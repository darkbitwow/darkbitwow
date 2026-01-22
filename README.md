# chainwatch

**Cross-Chain Node Health Monitor** — monitor node/RPC health across multiple chains (Cosmos SDK CometBFT/Tendermint RPC and Solana JSON-RPC).

## Overview

chainwatch runs configurable health checks against chain RPC endpoints, stores status and history, exposes a REST API and Prometheus metrics, and can alert via Discord when nodes become unhealthy or exceed latency thresholds.

## Architecture (ASCII)

```
                    +------------------+
                    |  chainwatch      |
                    |  (CLI / serve)   |
                    +--------+---------+
                             |
         +-------------------+-------------------+
         |                   |                   |
         v                   v                   v
  +------------+     +---------------+     +-------------+
  | providers  |     | store         |     | api         |
  | (cosmos,   |     | (status +     |     | /healthz,   |
  |  solana)   |     |  history)     |     | /v1/status  |
  +------------+     +---------------+     +-------------+
         |                   |                   |
         v                   v                   v
  [ RPC endpoints ]    [ in-memory ]        [ HTTP + /metrics ]
                             |
                             v
                      +-------------+
                      | notify      |
                      | (Discord)   |
                      +-------------+
```

## Quickstart (Docker Compose)

```bash
docker compose up -d
```

- chainwatch: http://localhost:8080 (API + dashboard at `/`, metrics at `/metrics`)
- Prometheus: http://localhost:9090

Config is mounted from `./configs/example.yaml`.

## Local run

```bash
go build -o chainwatch ./cmd/chainwatch
./chainwatch validate-config --config ./configs/example.yaml
./chainwatch check --config ./configs/example.yaml
./chainwatch check --config ./configs/example.yaml --json
./chainwatch serve --config ./configs/example.yaml
```

## Config

See `configs/example.yaml`. Main fields:

| Field | Description |
|-------|-------------|
| `interval` | How often to run probes (e.g. `"15s"`) |
| `server.host` / `server.port` | HTTP bind address |
| `server.metrics_path` | Prometheus scrape path (default `/metrics`) |
| `server.enable_pprof` / `server.pprof_bind` | Optional pprof (off by default) |
| `thresholds.latency_warn_ms` / `latency_crit_ms` | Latency alert thresholds |
| `thresholds.consecutive_failures_for_alert` | Failures before Discord alert |
| `thresholds.cooldown_seconds` | Cooldown per RPC URL after failure |
| `discord.webhook_url` | Discord webhook (empty = disabled) |
| `chains` | List of chains: `name`, `type` (`cosmos` \| `solana`), `rpc_urls`, `timeout_ms`, optional `expected_chain_id` (cosmos), `tags` |

Validation rejects empty chain names, empty `rpc_urls`, and unknown `type`.

## API

| Method | Path | Description |
|--------|------|-------------|
| GET | `/healthz` | Liveness |
| GET | `/v1/chains` | List configured chains |
| GET | `/v1/status` | Current status for all chains |
| GET | `/v1/status/history?chain=<name>&limit=<n>` | History for one chain (limit 1–200) |

The web dashboard is served at `/` and fetches `/v1/status`.

## Metrics (Prometheus)

Exposed at `server.metrics_path` (default `/metrics`), with labels `chain`, `type`, `rpc_url`:

| Metric | Type | Description |
|--------|------|-------------|
| `chainwatch_probe_success` | gauge | 1 = last probe OK, 0 = failed |
| `chainwatch_rpc_latency_ms` | gauge | RPC latency (ms) |
| `chainwatch_block_height` | gauge | Latest block height (cosmos) |
| `chainwatch_slot` | gauge | Latest slot (solana) |
| `chainwatch_peer_count` | gauge | Peer count (cosmos) |
| `chainwatch_consecutive_failures` | gauge | Consecutive failures per RPC |
| `chainwatch_build_info` | gauge | Labels: version, commit, date |

## Adding a new provider

1. Add a new chain `type` in `internal/config` validation (e.g. `"ethereum"`).
2. Implement a probe in `internal/providers/<name>.go`: a function that takes `(ctx, rpcURL, timeout)` and returns `providers.Result` (healthy, latency, height/slot/peers, error).
3. In `internal/agent/agent.go`, extend `RunOnce` and `probeChain` to call the new provider when `ch.Type` matches.
4. Add tests under `internal/providers` using `httptest` to mock the RPC.

## Implementation choice (v1)

Cosmos and Solana probes are implemented **directly in Go** for simplicity and robustness. There is **no Rust** in v1 (no Rust workspace). This is an intentional choice for the first release.

## License

Apache-2.0. See [LICENSE](LICENSE).
