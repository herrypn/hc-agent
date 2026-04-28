package scheduler

import (
	"fmt"
	"hc-agent/checker"
	"hc-agent/config"
	"hc-agent/logger"
	"net/http"
	"sync"
	"time"
)

// Runner holds all dependencies and executes periodic health checks
type Runner struct {
	cfg        *config.Config
	logger     *logger.Logger
	httpClient *http.Client
	sem        chan struct{} // semaphore: caps concurrent goroutines
}

// New creates a new Runner.
// It builds one shared HTTP client (connection pooling) and a semaphore
// sized to cfg.WorkerPoolSize so resource use stays bounded.
func New(cfg *config.Config, log *logger.Logger) *Runner {
	return &Runner{
		cfg:        cfg,
		logger:     log,
		httpClient: checker.NewHTTPClient(cfg.HTTPTimeoutSeconds),
		sem:        make(chan struct{}, cfg.WorkerPoolSize),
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
				fmt.Printf("[WARN] unknown mode %q for endpoint %q, skipping\n", ep.Mode, ep.Name)
				return
			}

			// Print to stdout
			icon := "✅"
			if result.Status == checker.StatusDown {
				icon = "❌"
			}
			fmt.Printf("%s [%s] %s (%s) — %dms", icon, result.Mode, result.Name, result.Target, result.LatencyMs)
			if result.Error != "" {
				fmt.Printf(" — error: %s", result.Error)
			}
			fmt.Println()

			if err := r.logger.Write(result); err != nil {
				fmt.Printf("[ERROR] failed to write log: %v\n", err)
			}
		}(ep)
	}
	wg.Wait()
}

// Start runs checks immediately then on every tick until stop is closed.
func (r *Runner) Start(stop <-chan struct{}) {
	fmt.Printf("🚀 Health check agent started — interval: %ds, endpoints: %d, workers: %d\n",
		r.cfg.IntervalSeconds, len(r.cfg.Endpoints), r.cfg.WorkerPoolSize)

	r.RunOnce() // immediate first run

	ticker := time.NewTicker(time.Duration(r.cfg.IntervalSeconds) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			fmt.Printf("\n🔄 Running checks at %s\n", time.Now().Format(time.RFC3339))
			r.RunOnce()
		case <-stop:
			fmt.Println("\n🛑 Agent shutting down gracefully.")
			return
		}
	}
}
