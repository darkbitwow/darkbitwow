package providers

// Result holds the outcome of a single chain probe.
type Result struct {
	Healthy     bool
	LatencyMs   int64
	BlockHeight int64
	Slot        int64
	PeerCount   int
	LastError   string
	ChainID     string
	CatchingUp  bool
	RPCURL      string
}
