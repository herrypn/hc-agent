package checker

import (
	"net"
	"time"
)

// TCPCheck dials the target (host:port) over TCP.
// Returns UP if connection succeeds, DOWN otherwise.
func TCPCheck(name, target string, timeoutSec int) Result {
	start := time.Now()
	conn, err := net.DialTimeout("tcp", target, time.Duration(timeoutSec)*time.Second)
	latency := time.Since(start).Milliseconds()

	result := Result{
		Name:      name,
		Mode:      "tcp",
		Target:    target,
		LatencyMs: latency,
	}

	if err != nil {
		result.Status = StatusDown
		result.Error = err.Error()
		return result
	}
	conn.Close()
	result.Status = StatusUp
	return result
}
