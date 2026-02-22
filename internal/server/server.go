package server

import (
	"encoding/json"
	"net/http"
	"net/http/pprof"
	"runtime"
	"runtime/debug"
	"strconv"
	"sync/atomic"
	"time"

	"gc-mem-exporter/internal/metrics"
)

type Options struct {
	MetricsPath      string
	EnableLoad       bool
	InitialGCPercent int
}

type Server struct {
	mux *http.ServeMux

	gcPercent atomic.Int64
	opts      Options
}

func New(opts Options) *Server {
	s := &Server{
		mux:  http.NewServeMux(),
		opts: opts,
	}

	if s.opts.MetricsPath == "" {
		s.opts.MetricsPath = "/metrics"
	}
	if s.opts.InitialGCPercent == 0 {
		s.opts.InitialGCPercent = 100
	}

	debug.SetGCPercent(s.opts.InitialGCPercent)
	s.gcPercent.Store(int64(s.opts.InitialGCPercent))

	s.mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})

	s.mux.HandleFunc(s.opts.MetricsPath, func(w http.ResponseWriter, r *http.Request) {
		gc := int(s.gcPercent.Load())
		snap := metrics.Collect(gc)
		body := metrics.RenderPrometheus(snap)

		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = w.Write(body)
	})

	s.mux.HandleFunc("/config/gc", s.handleGCConfig)

	if s.opts.EnableLoad {
		s.mux.HandleFunc("/load", s.handleLoad)
	}

	registerPprof(s.mux)

	return s
}

func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) handleGCConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		resp := map[string]any{"gc_percent": s.gcPercent.Load()}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(resp)
		return

	case http.MethodPost:
		percentStr := r.URL.Query().Get("percent")
		if percentStr == "" {
			http.Error(w, "missing query param: percent", http.StatusBadRequest)
			return
		}
		p, err := strconv.Atoi(percentStr)
		if err != nil {
			http.Error(w, "invalid percent", http.StatusBadRequest)
			return
		}
		if p < -1 || p > 10000 {
			http.Error(w, "percent out of range (-1..10000)", http.StatusBadRequest)
			return
		}

		debug.SetGCPercent(p)
		s.gcPercent.Store(int64(p))

		resp := map[string]any{"gc_percent": p}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(resp)
		return

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
}

// /load?mb=100&hold_ms=0&force_gc=1
func (s *Server) handleLoad(w http.ResponseWriter, r *http.Request) {
	mb, _ := strconv.Atoi(r.URL.Query().Get("mb"))
	if mb <= 0 {
		mb = 10
	}
	if mb > 512 {
		http.Error(w, "mb too large (max 512)", http.StatusBadRequest)
		return
	}

	holdMs, _ := strconv.Atoi(r.URL.Query().Get("hold_ms"))
	forceGC := r.URL.Query().Get("force_gc") == "1"

	b := make([]byte, mb*1024*1024)
	for i := 0; i < len(b); i += 4096 {
		b[i] = byte(i)
	}

	if holdMs > 0 {
		time.Sleep(time.Duration(holdMs) * time.Millisecond)
	}

	runtime.KeepAlive(b)

	if forceGC {
		runtime.GC()
	}

	resp := map[string]any{
		"allocated_mb": mb,
		"hold_ms":      holdMs,
		"force_gc":     forceGC,
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(resp)
}

func registerPprof(mux *http.ServeMux) {
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)

	mux.Handle("/debug/pprof/goroutine", pprof.Handler("goroutine"))
	mux.Handle("/debug/pprof/heap", pprof.Handler("heap"))
	mux.Handle("/debug/pprof/threadcreate", pprof.Handler("threadcreate"))
	mux.Handle("/debug/pprof/block", pprof.Handler("block"))
}
