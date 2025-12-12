package store

import (
	"sync"
	"time"
)

const maxHistoryPerChain = 200

// ChainStatus is the current status for one chain.
type ChainStatus struct {
	ChainName           string    `json:"chain_name"`
	Type                string    `json:"type"`
	RPCURL              string    `json:"rpc_url"`
	Timestamp           time.Time `json:"timestamp"`
	Healthy             bool      `json:"healthy"`
	LastError           string    `json:"last_error,omitempty"`
	LatencyMs           int64     `json:"latency_ms"`
	BlockHeight         int64     `json:"block_height,omitempty"`
	Slot                int64     `json:"slot,omitempty"`
	PeerCount           int       `json:"peer_count,omitempty"`
	ConsecutiveFailures int       `json:"consecutive_failures"`
}

// Store holds current status and history per chain.
type Store struct {
	mu      sync.RWMutex
	current map[string]ChainStatus
	history map[string][]ChainStatus
}

// New creates a new Store.
func New() *Store {
	return &Store{
		current: make(map[string]ChainStatus),
		history: make(map[string][]ChainStatus),
	}
}

// Record saves a status and appends to history.
func (s *Store) Record(st ChainStatus) {
	s.mu.Lock()
	defer s.mu.Unlock()
	name := st.ChainName
	s.current[name] = st
	list := s.history[name]
	list = append(list, st)
	if len(list) > maxHistoryPerChain {
		list = list[len(list)-maxHistoryPerChain:]
	}
	s.history[name] = list
}

// Current returns a copy of current status for all chains.
func (s *Store) Current() []ChainStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]ChainStatus, 0, len(s.current))
	for _, st := range s.current {
		out = append(out, st)
	}
	return out
}

// History returns up to limit recent statuses for a chain.
func (s *Store) History(chain string, limit int) []ChainStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := s.history[chain]
	if limit <= 0 || limit > len(list) {
		limit = len(list)
	}
	if limit == 0 {
		return nil
	}
	out := make([]ChainStatus, limit)
	copy(out, list[len(list)-limit:])
	return out
}
