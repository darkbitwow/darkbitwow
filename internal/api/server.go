package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorusys/chainwatch/internal/config"
	"github.com/gorusys/chainwatch/internal/store"
)

// Server is the REST API server.
type Server struct {
	cfg   *config.Config
	store *store.Store
	mux   *http.ServeMux
}

// NewServer builds an API server.
func NewServer(cfg *config.Config, st *store.Store) *Server {
	s := &Server{cfg: cfg, store: st, mux: http.NewServeMux()}
	s.mux.HandleFunc("/healthz", s.healthz)
	s.mux.HandleFunc("/v1/chains", s.v1Chains)
	s.mux.HandleFunc("/v1/status", s.v1Status)
	s.mux.HandleFunc("/v1/status/history", s.v1StatusHistory)
	return s
}

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (s *Server) v1Chains(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	chains := make([]map[string]interface{}, 0, len(s.cfg.Chains))
	for _, c := range s.cfg.Chains {
		chains = append(chains, map[string]interface{}{
			"name": c.Name,
			"type": c.Type,
			"tags": c.Tags,
		})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"chains": chains})
}

func (s *Server) v1Status(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	current := s.store.Current()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"status": current})
}

func (s *Server) v1StatusHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	chain := r.URL.Query().Get("chain")
	if chain == "" {
		http.Error(w, "chain query required", http.StatusBadRequest)
		return
	}
	limit := 100
	if l := r.URL.Query().Get("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}
	history := s.store.History(chain, limit)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{"history": history})
}
