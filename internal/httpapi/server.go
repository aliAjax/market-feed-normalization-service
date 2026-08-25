package httpapi

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/aliAjax/market-feed-normalization-service/internal/instrument"
	"github.com/aliAjax/market-feed-normalization-service/internal/marketdata"
	"github.com/aliAjax/market-feed-normalization-service/internal/normalizer"
	"github.com/aliAjax/market-feed-normalization-service/internal/orderbook"
	"github.com/aliAjax/market-feed-normalization-service/internal/session"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

//go:embed web/*
var webFiles embed.FS

type Server struct {
	repo        *marketdata.MemoryRepository
	instruments *instrument.Repository
	sources     *normalizer.SourceRegistry
	sessions    *session.Manager
	books       *orderbook.Aggregator
	logger      *slog.Logger
	ready       bool
}

func New(repo *marketdata.MemoryRepository, ins *instrument.Repository, src *normalizer.SourceRegistry, ses *session.Manager, b *orderbook.Aggregator, l *slog.Logger) *Server {
	return &Server{repo: repo, instruments: ins, sources: src, sessions: ses, books: b, logger: l, ready: true}
}
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	assets, _ := fs.Sub(webFiles, "web")
	mux.Handle("/", http.FileServer(http.FS(assets)))
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/readyz", s.readyz)
	mux.HandleFunc("/metrics", s.metrics)
	mux.HandleFunc("/v1/sources", s.sourcesHandler)
	mux.HandleFunc("/v1/instruments", s.instrumentHandler)
	mux.HandleFunc("/v1/quotes/", s.quote)
	mux.HandleFunc("/v1/orderbooks/", s.book)
	mux.HandleFunc("/v1/sessions/", s.session)
	mux.HandleFunc("/v1/subscriptions", s.subscription)
	mux.HandleFunc("/v1/replays", s.replay)
	mux.HandleFunc("/v1/gaps", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, []any{}) })
	return middleware(mux)
}
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]string{"status": "ok"})
}
func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	if !s.ready {
		http.Error(w, "not ready", 503)
		return
	}
	writeJSON(w, map[string]string{"status": "ready"})
}
func (s *Server) metrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintln(w, "fix_events_ingested_total 0")
}
func (s *Server) sourcesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var v normalizer.Source
		if json.NewDecoder(r.Body).Decode(&v) != nil {
			http.Error(w, "invalid json", 400)
			return
		}
		if v.ID == "" {
			v.ID = fmt.Sprintf("source-%d", time.Now().UnixNano())
		}
		v.Enabled = true
		s.sources.Put(v)
		writeStatus(w, v, 201)
		return
	}
	writeJSON(w, s.sources.List())
}
func (s *Server) instrumentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var v instrument.Instrument
		if json.NewDecoder(r.Body).Decode(&v) != nil || v.Symbol == "" {
			http.Error(w, "invalid instrument", 400)
			return
		}
		s.instruments.Put(v)
		writeStatus(w, v, 201)
		return
	}
	writeJSON(w, s.instruments.List())
}
func (s *Server) quote(w http.ResponseWriter, r *http.Request) {
	sym := strings.TrimPrefix(r.URL.Path, "/v1/quotes/")
	if r.Method == http.MethodPost || r.Method == http.MethodPut {
		var q marketdata.Quote
		if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
			http.Error(w, "invalid quote", http.StatusBadRequest)
			return
		}
		if q.Symbol == "" {
			q.Symbol = sym
		}
		q.Symbol = marketdata.NormalizeSymbol(q.Symbol)
		if q.Timestamp.IsZero() {
			q.Timestamp = time.Now().UTC()
		}
		if err := marketdata.ValidateQuote(q); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := s.repo.SaveQuote(r.Context(), q); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeStatus(w, q, http.StatusCreated)
		return
	}
	q, e := s.repo.Quote(r.Context(), sym)
	if errors.Is(e, marketdata.ErrNotFound) {
		http.Error(w, "not found", 404)
		return
	}
	if e != nil {
		http.Error(w, e.Error(), 500)
		return
	}
	writeJSON(w, q)
}
func (s *Server) book(w http.ResponseWriter, r *http.Request) {
	sym := strings.TrimPrefix(r.URL.Path, "/v1/orderbooks/")
	b, e := s.repo.Book(r.Context(), sym)
	if errors.Is(e, marketdata.ErrNotFound) {
		b = s.books.Book(sym).Snapshot(10)
	}
	writeJSON(w, b)
}
func (s *Server) session(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(r.URL.Path, "/v1/sessions/")
	if strings.HasSuffix(p, "/connect") {
		id := strings.TrimSuffix(p, "/connect")
		v, e := s.sessions.Connect(r.Context(), id)
		if e != nil {
			http.Error(w, e.Error(), 500)
			return
		}
		writeJSON(w, v)
		return
	}
	if r.Method == "POST" {
		var c session.Config
		if json.NewDecoder(r.Body).Decode(&c) != nil {
			http.Error(w, "invalid", 400)
			return
		}
		c.ID = p
		v, e := s.sessions.Register(r.Context(), c)
		if e != nil {
			http.Error(w, e.Error(), 500)
			return
		}
		writeStatus(w, v, 201)
		return
	}
	http.NotFound(w, r)
}
func (s *Server) subscription(w http.ResponseWriter, r *http.Request) {
	writeStatus(w, map[string]string{"status": "accepted"}, 202)
}
func (s *Server) replay(w http.ResponseWriter, r *http.Request) {
	writeStatus(w, map[string]string{"status": "started"}, 202)
}
func middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-ID", fmt.Sprintf("%d", time.Now().UnixNano()))
		if r.Method != "GET" && r.ContentLength > 1<<20 {
			http.Error(w, "request too large", 413)
			return
		}
		defer func() {
			if recover() != nil {
				http.Error(w, "internal error", 500)
			}
		}()
		ctx, c := context.WithTimeout(r.Context(), 10*time.Second)
		defer c()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
func writeStatus(w http.ResponseWriter, v any, status int) { w.WriteHeader(status); writeJSON(w, v) }
