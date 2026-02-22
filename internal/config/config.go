package config

import (
	"flag"
	"os"
	"strconv"
)

type Config struct {
	Addr        string
	GCPercent   int
	MetricsPath string
	EnableLoad  bool
}

func FromEnvAndFlags() Config {
	defAddr := getEnv("ADDR", ":8080")
	defGC := getEnvInt("GC_PERCENT", 100)
	defMetricsPath := getEnv("METRICS_PATH", "/metrics")
	defEnableLoad := getEnvBool("ENABLE_LOAD", true)

	var cfg Config
	flag.StringVar(&cfg.Addr, "addr", defAddr, "HTTP listen address (e.g. :8080)")
	flag.IntVar(&cfg.GCPercent, "gc-percent", defGC, "initial GCPercent (debug.SetGCPercent)")
	flag.StringVar(&cfg.MetricsPath, "metrics-path", defMetricsPath, "path to expose Prometheus metrics")
	flag.BoolVar(&cfg.EnableLoad, "enable-load", defEnableLoad, "enable /load endpoint")
	flag.Parse()

	return cfg
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return i
}

func getEnvBool(key string, def bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}
