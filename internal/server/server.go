// Package server exposes the HTTP API and serves the embedded front.
package server

import (
	"context"
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"github.com/flthibaud/clean-mails/internal/config"
)

// Pinger is the subset of the store the server needs for health checks.
type Pinger interface {
	PingContext(ctx context.Context) error
}

// Server holds the dependencies of the HTTP handlers.
type Server struct {
	cfg     config.Config
	db      Pinger
	version string
	assets  fs.FS
	log     *slog.Logger
}

// New builds a Server. assets is the content of web/dist.
func New(cfg config.Config, db Pinger, version string, assets fs.FS, log *slog.Logger) *Server {
	return &Server{cfg: cfg, db: db, version: version, assets: assets, log: log}
}

// Handler returns the root HTTP handler with all routes and middleware.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})
	mux.Handle("/", spaHandler(s.assets))

	var h http.Handler = mux
	h = csrf(s.cfg.BaseURL)(h)
	h = securityHeaders(h)
	h = logRequests(s.log)(h)
	h = recoverPanics(s.log)(h)
	return h
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	dbOK := s.db.PingContext(ctx) == nil
	resp := HealthResponse{
		Status:   "ok",
		Version:  s.version,
		Database: dbOK,
		Providers: ProvidersStatus{
			Gmail:   s.cfg.Google.Configured(),
			Outlook: s.cfg.MS.Configured(),
		},
	}
	status := http.StatusOK
	if !dbOK {
		resp.Status = "degraded"
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, resp)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, ErrorResponse{Error: msg})
}
