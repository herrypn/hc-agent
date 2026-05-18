package main

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"hc-agent/config"
	"hc-agent/logger"
	"hc-agent/scheduler"
	"hc-agent/statsd"
)

func main() {
	// Initialize default slog logger to JSON format
	loggerHandler := slog.NewJSONHandler(os.Stdout, nil)
	slog.SetDefault(slog.New(loggerHandler))

	// Load config from .env (falls back to real env vars)
	cfg, err := config.Load(".env")
	if err != nil {
		slog.Error("Config error", "error", err)
		os.Exit(1)
	}

	// Initialize logger (file stays open for lifetime of process)
	log, err := logger.New(cfg)
	if err != nil {
		slog.Error("Logger error", "error", err)
		os.Exit(1)
	}
	defer log.Close()

	if cfg.LogOutput == "stdout" {
		slog.Info("Log Output configured", "target", "stdout")
	} else {
		slog.Info("Log Output configured", "target", "file", "file", cfg.LogFile)
	}

	// Timestamp timezone
	slog.Info("Timestamp configured", "timezone", cfg.TimestampTimezone)

	// StatsD on/off
	statsdPrefix := cfg.StatsdPrefix
	if cfg.AppEnv != "" {
		statsdPrefix += cfg.AppEnv + "."
	}

	var statsdClient *statsd.Client
	if cfg.EnableStatsD {
		statsdClient, err = statsd.New(cfg.StatsdAddress, statsdPrefix)
		if err != nil {
			slog.Error("StatsD error", "error", err)
		}
		if statsdClient != nil {
			defer statsdClient.Close()
			slog.Info("StatsD enabled", "address", cfg.StatsdAddress, "prefix", statsdPrefix)
		}
	} else {
		slog.Info("StatsD disabled")
	}

	// Elasticsearch (ELK) on/off
	if cfg.EnableElasticsearch {
		slog.Info("Elasticsearch streaming enabled", "url", cfg.ElasticsearchURL, "index", cfg.ElasticsearchIndex)
	} else {
		slog.Info("Elasticsearch streaming disabled")
	}

	slog.Info("System configured", "workers", cfg.WorkerPoolSize, "endpoints_count", len(cfg.Endpoints))
	for _, ep := range cfg.Endpoints {
		slog.Info("Endpoint loaded", "mode", ep.Mode, "name", ep.Name, "target", ep.Target)
	}

	// Setup graceful shutdown
	stop := make(chan struct{})
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigs
		close(stop)
	}()

	// Start scheduler (blocks until stop)
	runner := scheduler.New(cfg, log, statsdClient)
	runner.Start(stop)
}
