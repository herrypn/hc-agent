package logger

import (
	"bufio"
	"encoding/json"
	"fmt"
	"hc-agent/checker"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// LogEntry is the full structure written to the log file per check
type LogEntry struct {
	Timestamp  string         `json:"timestamp"`
	Name       string         `json:"name"`
	Mode       string         `json:"mode"`
	Target     string         `json:"target"`
	Status     checker.Status `json:"status"`
	StatusCode int            `json:"status_code,omitempty"`
	LatencyMs  int64          `json:"latency_ms"`
	Error      string         `json:"error,omitempty"`
}

// Logger writes JSON pretty log entries to a file.
// The file is kept open for the lifetime of the process and writes
// are buffered to minimise syscall overhead.
type Logger struct {
	mu  sync.Mutex
	f   *os.File
	bw  *bufio.Writer
}

// New creates a Logger, ensures the log directory exists, and opens
// the log file in append mode.
func New(logFile string) (*Logger, error) {
	dir := filepath.Dir(logFile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory %q: %w", dir, err)
	}

	f, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file %q: %w", logFile, err)
	}

	return &Logger{
		f:  f,
		bw: bufio.NewWriterSize(f, 32*1024), // 32 KB buffer
	}, nil
}

// Write appends a pretty-printed JSON log entry for the given result.
// Thread-safe; flushes the buffer after every write so entries are
// durable without closing the file.
func (l *Logger) Write(result checker.Result) error {
	entry := LogEntry{
		Timestamp:  time.Now().Format(time.RFC3339),
		Name:       result.Name,
		Mode:       result.Mode,
		Target:     result.Target,
		Status:     result.Status,
		StatusCode: result.StatusCode,
		LatencyMs:  result.LatencyMs,
		Error:      result.Error,
	}

	data, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal log entry: %w", err)
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if _, err = fmt.Fprintf(l.bw, "%s\n", data); err != nil {
		return fmt.Errorf("failed to write log entry: %w", err)
	}
	return l.bw.Flush()
}

// Close flushes any remaining buffered data and closes the log file.
func (l *Logger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.bw.Flush(); err != nil {
		return err
	}
	return l.f.Close()
}
