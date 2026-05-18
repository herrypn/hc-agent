package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"hc-agent/config"
	"hc-agent/logger"
	"hc-agent/scheduler"
)

func main() {
	// Load config from .env (falls back to real env vars)
	cfg, err := config.Load(".env")
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Config error: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger (file stays open for lifetime of process)
	log, err := logger.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Logger error: %v\n", err)
		os.Exit(1)
	}
	defer log.Close()

	if cfg.LogOutput == "stdout" {
		fmt.Printf("📋 Log Output: stdout\n")
	} else {
		fmt.Printf("📋 Log Output: file (%s)\n", cfg.LogFile)
	}
	fmt.Printf("⚙️  Workers   : %d\n", cfg.WorkerPoolSize)
	fmt.Printf("📡 Endpoints :\n")
	for _, ep := range cfg.Endpoints {
		fmt.Printf("   • [%s] %s → %s\n", ep.Mode, ep.Name, ep.Target)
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
	runner := scheduler.New(cfg, log)
	runner.Start(stop)
}
