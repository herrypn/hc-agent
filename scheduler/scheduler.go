package scheduler

import (
	"log/slog"
	"hc-agent/checker"
	"hc-agent/config"
	"hc-agent/logger"
	"hc-agent/statsd"
	"net/http"
	"sync"
	"time"
)

// Runner holds all dependencies and executes periodic health checks
type Runner struct {
	cfg        *config.Config
	logger       *logger.Logger
	statsdClient *statsd.Client
	httpClient   *http.Client
	sem        chan struct{} // semaphore: caps concurrent goroutines
}

// New creates a new Runner.
// It builds one shared HTTP client (connection pooling) and a semaphore
// sized to cfg.WorkerPoolSize so resource use stays bounded.
func New(cfg *config.Config, log *logger.Logger, sc *statsd.Client) *Runner {
	return &Runner{
		cfg:          cfg,
		logger:       log,
		statsdClient: sc,
		httpClient:   checker.NewHTTPClient(cfg.HTTPTimeoutSeconds),
		sem:          make(chan struct{}, cfg.WorkerPoolSize),
	}
}

// RunOnce runs all endpoint checks concurrently, capped at WorkerPoolSize
// simultaneous goroutines, then waits for all to finish.
func (r *Runner) RunOnce() {
	var wg sync.WaitGroup
	for _, ep := range r.cfg.Endpoints {
		wg.Add(1)
		go func(ep config.Endpoint) {
			defer wg.Done()

			// Acquire a slot from the semaphore (blocks if pool is full)
			r.sem <- struct{}{}
			defer func() { <-r.sem }()

			var result checker.Result
			switch ep.Mode {
			case config.ModeHTTP:
				result = checker.HTTPCheck(ep.Name, ep.Target, r.httpClient)
			case config.ModeTCP:
				result = checker.TCPCheck(ep.Name, ep.Target, r.cfg.TCPTimeoutSeconds)
			default:
				slog.Warn("Unknown mode for endpoint, skipping", "mode", ep.Mode, "name", ep.Name)
				return
			}

			if result.Status == checker.StatusDown {
				slog.Error("Check failed", "mode", result.Mode, "name", result.Name, "target", result.Target, "latency_ms", result.LatencyMs, "error", result.Error)
			} else {
				slog.Info("Check success", "mode", result.Mode, "name", result.Name, "target", result.Target, "latency_ms", result.LatencyMs)
			}

			if err := r.logger.Write(result); err != nil {
				slog.Error("Failed to write log", "error", err)
			}
			
			if r.statsdClient != nil {
				r.statsdClient.Send(result)
			}
		}(ep)
	}
	wg.Wait()
}

// Start runs checks immediately then on every tick until stop is closed.
func (r *Runner) Start(stop <-chan struct{}) {
	slog.Info("Health check agent started", "interval", r.cfg.IntervalSeconds, "endpoints", len(r.cfg.Endpoints), "workers", r.cfg.WorkerPoolSize)

	r.RunOnce() // immediate first run

	ticker := time.NewTicker(time.Duration(r.cfg.IntervalSeconds) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			slog.Info("Running checks", "time", time.Now().Format(time.RFC3339))
			r.RunOnce()
		case <-stop:
			slog.Info("Agent shutting down gracefully")
			return
		}
	}
}
