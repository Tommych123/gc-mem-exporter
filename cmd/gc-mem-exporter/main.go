package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gc-mem-exporter/internal/config"
	"gc-mem-exporter/internal/server"
)

func main() {
	cfg := config.FromEnvAndFlags()

	s := server.New(server.Options{
		MetricsPath:      cfg.MetricsPath,
		EnableLoad:       cfg.EnableLoad,
		InitialGCPercent: cfg.GCPercent,
	})

	httpSrv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           s.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("listening on %s\n", cfg.Addr)
	log.Printf("healthz:  http://%s/healthz\n", hostForLog(cfg.Addr))
	log.Printf("metrics:  http://%s%s\n", hostForLog(cfg.Addr), cfg.MetricsPath)
	log.Printf("gc cfg:   http://%s/config/gc\n", hostForLog(cfg.Addr))
	log.Printf("pprof:    http://%s/debug/pprof/\n", hostForLog(cfg.Addr))
	if cfg.EnableLoad {
		log.Printf("load:     http://%s/load?mb=200&force_gc=1\n", hostForLog(cfg.Addr))
	}

	go func() {
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpSrv.Shutdown(ctx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
	log.Println("bye")
}

func hostForLog(addr string) string {
	if len(addr) > 0 && addr[0] == ':' {
		return "localhost" + addr
	}
	return addr
}
