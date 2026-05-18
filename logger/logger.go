package logger

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"hc-agent/checker"
	"hc-agent/config"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// LogEntry is the full structure written to the log file per check
type LogEntry struct {
	Timestamp  string         `json:"timestamp"`
	Env        string         `json:"env,omitempty"`
	Name       string         `json:"name"`
	Mode       string         `json:"mode"`
	Target     string         `json:"target"`
	Status     checker.Status `json:"status"`
	StatusCode int            `json:"status_code,omitempty"`
	LatencyMs  int64          `json:"latency_ms"`
	Error      string         `json:"error,omitempty"`
}

// Logger writes JSON log entries to a file or stdout.
// The file is kept open for the lifetime of the process and writes
// are buffered to minimise syscall overhead.
type Logger struct {
	mu  sync.Mutex
	f   *os.File
	bw  *bufio.Writer
	env string
	loc *time.Location // timezone for ISO 8601 timestamps

	// ES streaming
	esURL      string
	esIndex    string
	esAPIKey   string
	logChan    chan LogEntry
	httpClient *http.Client
}

// New creates a Logger, ensures the log directory exists, and opens
// the log file in append mode. If logOutput is "stdout", it writes to os.Stdout.
func New(cfg *config.Config) (*Logger, error) {
	// Resolve timezone (default: Asia/Jakarta)
	tz := cfg.TimestampTimezone
	if tz == "" {
		tz = "Asia/Jakarta"
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		slog.Warn("Invalid TIMESTAMP_TIMEZONE, falling back to UTC", "timezone", tz, "error", err)
		loc = time.UTC
	}

	var l *Logger

	if cfg.LogOutput == "stdout" {
		l = &Logger{
			f:   os.Stdout,
			bw:  bufio.NewWriterSize(os.Stdout, 32*1024),
			env: cfg.AppEnv,
			loc: loc,
		}
	} else {
		dir := filepath.Dir(cfg.LogFile)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create log directory %q: %w", dir, err)
		}

		f, err := os.OpenFile(cfg.LogFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return nil, fmt.Errorf("failed to open log file %q: %w", cfg.LogFile, err)
		}

		l = &Logger{
			f:   f,
			bw:  bufio.NewWriterSize(f, 32*1024), // 32 KB buffer
			env: cfg.AppEnv,
			loc: loc,
		}
	}

	if cfg.EnableElasticsearch && cfg.ElasticsearchURL != "" {
		l.esURL = cfg.ElasticsearchURL
		l.esIndex = cfg.ElasticsearchIndex
		l.esAPIKey = cfg.ElasticsearchAPIKey
		l.logChan = make(chan LogEntry, 5000)
		l.httpClient = &http.Client{Timeout: 5 * time.Second}
		go l.startElasticsearchWorker()
	}

	return l, nil
}

func (l *Logger) startElasticsearchWorker() {
	for entry := range l.logChan {
		data, err := json.Marshal(entry)
		if err != nil {
			slog.Error("ES worker marshal failed", "error", err)
			continue
		}

		url := fmt.Sprintf("%s/%s/_doc", l.esURL, l.esIndex)
		req, err := http.NewRequest("POST", url, bytes.NewBuffer(data))
		if err != nil {
			slog.Error("ES request creation failed", "error", err)
			continue
		}

		req.Header.Set("Content-Type", "application/json")
		if l.esAPIKey != "" {
			req.Header.Set("Authorization", "ApiKey "+l.esAPIKey)
		}

		resp, err := l.httpClient.Do(req)
		if err != nil {
			slog.Error("ES worker push failed", "error", err)
			continue
		}
		
		if resp.StatusCode >= 400 {
			slog.Error("ES worker push failed", "status", resp.StatusCode)
		}
		resp.Body.Close()
	}
}

// Write appends a JSON log entry for the given result.
// Thread-safe; flushes the buffer after every write so entries are
// durable without closing the file.
func (l *Logger) Write(result checker.Result) error {
	// ISO 8601 timestamp in the configured timezone (default: Asia/Jakarta)
	now := time.Now().In(l.loc)
	entry := LogEntry{
		Timestamp:  now.Format(time.RFC3339),
		Env:        l.env,
		Name:       result.Name,
		Mode:       result.Mode,
		Target:     result.Target,
		Status:     result.Status,
		StatusCode: result.StatusCode,
		LatencyMs:  result.LatencyMs,
		Error:      result.Error,
	}

	// Send to ES async if enabled
	if l.logChan != nil {
		select {
		case l.logChan <- entry:
		default:
			slog.Warn("Elasticsearch log channel full, dropping log entry")
		}
	}

	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("failed to marshal log entry: %w", err)
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if _, err = l.bw.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("failed to write log entry: %w", err)
	}
	return l.bw.Flush()
}

// Close flushes any remaining buffered data and closes the log file.
func (l *Logger) Close() error {
	if l.logChan != nil {
		close(l.logChan)
	}
	
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.bw.Flush(); err != nil {
		return err
	}
	if l.f != os.Stdout {
		return l.f.Close()
	}
	return nil
}
