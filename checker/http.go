package checker

import (
	"fmt"
	"net/http"
	"time"
)

// HTTPCheck performs an HTTP GET against the given URL using the provided
// shared client (connection pooling is handled by the caller).
// Returns a Result with status UP if HTTP 1xx–3xx, DOWN otherwise.
func HTTPCheck(name, target string, client *http.Client) Result {
	start := time.Now()

	resp, err := client.Get(target)
	latency := time.Since(start).Milliseconds()

	result := Result{
		Name:      name,
		Mode:      "http",
		Target:    target,
		LatencyMs: latency,
	}

	if err != nil {
		result.Status = StatusDown
		result.Error = err.Error()
		return result
	}
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode

	if resp.StatusCode >= 100 && resp.StatusCode < 400 {
		result.Status = StatusUp
	} else {
		result.Status = StatusDown
		result.Error = fmt.Sprintf("unexpected status code %d", resp.StatusCode)
	}

	return result
}

// NewHTTPClient builds a shared, connection-pooling HTTP client.
// It does NOT follow redirects (3xx is counted as UP directly).
func NewHTTPClient(timeoutSec int) *http.Client {
	transport := &http.Transport{
		MaxIdleConns:        1000,
		MaxIdleConnsPerHost: 100,
		IdleConnTimeout:     90 * time.Second,
		DisableCompression:  false,
	}
	return &http.Client{
		Timeout:   time.Duration(timeoutSec) * time.Second,
		Transport: transport,
		// Count 3xx as UP without following the redirect
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}
