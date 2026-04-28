package checker

// Status represents the health state of an endpoint
type Status string

const (
	StatusUp   Status = "UP"
	StatusDown Status = "DOWN"
)

// Result holds the outcome of a single health check
type Result struct {
	Name       string `json:"name"`
	Mode       string `json:"mode"`
	Target     string `json:"target"`
	Status     Status `json:"status"`
	StatusCode int    `json:"status_code,omitempty"`
	LatencyMs  int64  `json:"latency_ms"`
	Error      string `json:"error,omitempty"`
}
