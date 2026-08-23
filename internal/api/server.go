package api

import (
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"time"

	"github.com/LYH2263/go-handovertoken"
)

type Server struct {
	Service *handovertoken.Service
	WebDir  string
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	web := s.WebDir
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(web))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(web, "index.html"))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, s.Service.Health())
	})
	mux.HandleFunc("/api/stats", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, s.Service.Stats())
	})
	mux.HandleFunc("/api/tokens", func(w http.ResponseWriter, r *http.Request) {
		subj := r.URL.Query().Get("subject")
		if subj != "" {
			writeJSON(w, s.Service.ListBySubject(subj))
			return
		}
		writeJSON(w, s.Service.ListActive())
	})
	mux.HandleFunc("/api/issue", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Subject string `json:"subject"`
			Issuer  string `json:"issuer"`
			Holder  string `json:"holder"`
			Payload string `json:"payload"`
			TTLSec  int    `json:"ttl_sec"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		ttl := time.Duration(req.TTLSec) * time.Second
		res, err := s.Service.Issue(r.Context(), handovertoken.IssueRequest{
			Subject: req.Subject,
			Issuer:  req.Issuer,
			Holder:  req.Holder,
			Payload: []byte(req.Payload),
			TTL:     ttl,
		})
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, res)
	})
	mux.HandleFunc("/api/consume", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			ID       string `json:"id"`
			Secret   string `json:"secret"`
			Consumer string `json:"consumer"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		res, err := s.Service.Consume(r.Context(), handovertoken.ConsumeRequest(req))
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, res)
	})
	mux.HandleFunc("/api/renew", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			ID     string `json:"id"`
			Secret string `json:"secret"`
			TTLSec int    `json:"ttl_sec"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		ttl := time.Duration(req.TTLSec) * time.Second
		tok, err := s.Service.RenewLease(r.Context(), handovertoken.RenewRequest{
			ID: req.ID, Secret: req.Secret, TTL: ttl,
		})
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, tok)
	})
	mux.HandleFunc("/api/revoke", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			ID     string `json:"id"`
			Reason string `json:"reason"`
			Actor  string `json:"actor"`
		}
		b, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(b, &req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		tok, err := s.Service.Revoke(r.Context(), handovertoken.RevokeRequest(req))
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, tok)
	})
	mux.HandleFunc("/api/sweep", func(w http.ResponseWriter, r *http.Request) {
		n, err := s.Service.SweepExpired(r.Context())
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, map[string]any{"expired": n})
	})
	mux.HandleFunc("/api/audit", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, s.Service.AuditTrail())
	})
	mux.HandleFunc("/api/token/", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Path[len("/api/token/"):]
		tok, err := s.Service.Get(id)
		if err != nil {
			http.Error(w, err.Error(), 404)
			return
		}
		writeJSON(w, tok)
	})
	mux.HandleFunc("/api/watchers", func(w http.ResponseWriter, r *http.Request) {
		st := s.Service.Stats()
		writeJSON(w, map[string]any{"watchers": st.Watchers})
	})
	return mux
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

var _ = strconv.Itoa
