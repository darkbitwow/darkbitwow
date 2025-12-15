package store

import (
	"testing"
	"time"
)

func TestStore_RecordAndCurrent(t *testing.T) {
	st := New()
	st.Record(ChainStatus{ChainName: "a", Type: "cosmos", Healthy: true, LatencyMs: 100})
	st.Record(ChainStatus{ChainName: "b", Type: "solana", Healthy: false})
	current := st.Current()
	if len(current) != 2 {
		t.Fatalf("current: got %d", len(current))
	}
}

func TestStore_History(t *testing.T) {
	st := New()
	for i := 0; i < 5; i++ {
		st.Record(ChainStatus{ChainName: "c", Timestamp: time.Now()})
	}
	h := st.History("c", 3)
	if len(h) != 3 {
		t.Errorf("history limit 3: got %d", len(h))
	}
	h = st.History("c", 0)
	if len(h) != 5 {
		t.Errorf("history limit 0 (all): got %d", len(h))
	}
}
