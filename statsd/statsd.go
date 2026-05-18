package statsd

import (
	"fmt"
	"hc-agent/checker"
	"log/slog"
	"net"
	"regexp"
	"strings"
)

// Metric holds a single formatted StatsD string (e.g. "hc_agent.google.latency_ms:120|ms")
type Metric string

// Client is a lightweight asynchronous UDP StatsD client.
type Client struct {
	conn   *net.UDPConn
	prefix string
	ch     chan Metric
}

// New creates a new StatsD client. If address is empty, returns nil (disabled).
func New(address, prefix string) (*Client, error) {
	if address == "" {
		return nil, nil
	}

	addr, err := net.ResolveUDPAddr("udp", address)
	if err != nil {
		return nil, fmt.Errorf("invalid statsd address %q: %w", address, err)
	}

	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		return nil, fmt.Errorf("failed to dial statsd at %q: %w", address, err)
	}

	client := &Client{
		conn:   conn,
		prefix: prefix,
		ch:     make(chan Metric, 5000), // Buffered to prevent blocking
	}

	go client.worker()
	return client, nil
}

// worker reads metrics from the channel and sends them via UDP.
func (c *Client) worker() {
	for metric := range c.ch {
		_, err := c.conn.Write([]byte(metric))
		if err != nil {
			slog.Warn("Failed to send metric to StatsD", "error", err)
		}
	}
}

var nonAlphanumericRegex = regexp.MustCompile(`[^a-zA-Z0-9]+`)

// sanitizeName ensures the endpoint name is safe for StatsD metric paths.
func sanitizeName(name string) string {
	clean := nonAlphanumericRegex.ReplaceAllString(name, "_")
	return strings.ToLower(strings.Trim(clean, "_"))
}

// Send formats and enqueues metrics based on the check result.
func (c *Client) Send(result checker.Result) {
	if c == nil {
		return
	}

	safeName := sanitizeName(result.Name)
	basePath := fmt.Sprintf("%s%s", c.prefix, safeName)

	// 1. latency_ms (Timing)
	c.enqueue(fmt.Sprintf("%s.latency_ms:%d|ms", basePath, result.LatencyMs))

	// 2. status (Gauge: 1 for UP, 0 for DOWN)
	statusVal := 0
	if result.Status == checker.StatusUp {
		statusVal = 1
	}
	c.enqueue(fmt.Sprintf("%s.status:%d|g", basePath, statusVal))

	// 3. status_code (Gauge)
	if result.StatusCode > 0 {
		c.enqueue(fmt.Sprintf("%s.status_code:%d|g", basePath, result.StatusCode))
	}
}

// enqueue attempts to push a metric to the channel without blocking.
func (c *Client) enqueue(m string) {
	select {
	case c.ch <- Metric(m):
	default:
		// Drop metric if channel is full to avoid blocking the main check loop
		slog.Warn("StatsD channel full, dropping metric")
	}
}

// Close closes the channel and UDP connection.
func (c *Client) Close() error {
	if c == nil {
		return nil
	}
	close(c.ch)
	return c.conn.Close()
}
