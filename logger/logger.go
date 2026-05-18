package logger

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"hc-agent/checker"
	"hc-agent/config"
	"net/http"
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
	var l *Logger

	if cfg.LogOutput == "stdout" {
		l = &Logger{
			f:  os.Stdout,
			bw: bufio.NewWriterSize(os.Stdout, 32*1024),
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
			f:  f,
			bw: bufio.NewWriterSize(f, 32*1024), // 32 KB buffer
		}
	}

	if cfg.ElasticsearchURL != "" {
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
			fmt.Printf("[ERROR] ES worker marshal failed: %v\n", err)
			continue
		}

		url := fmt.Sprintf("%s/%s/_doc", l.esURL, l.esIndex)
		req, err := http.NewRequest("POST", url, bytes.NewBuffer(data))
		if err != nil {
			fmt.Printf("[ERROR] ES request creation failed: %v\n", err)
			continue
		}

		req.Header.Set("Content-Type", "application/json")
		if l.esAPIKey != "" {
			req.Header.Set("Authorization", "ApiKey "+l.esAPIKey)
		}

		resp, err := l.httpClient.Do(req)
		if err != nil {
			fmt.Printf("[ERROR] ES worker push failed: %v\n", err)
			continue
		}
		
		if resp.StatusCode >= 400 {
			fmt.Printf("[ERROR] ES worker push failed with status: %d\n", resp.StatusCode)
		}
		resp.Body.Close()
	}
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

	// Send to ES async if enabled
	if l.logChan != nil {
		select {
		case l.logChan <- entry:
		default:
			fmt.Println("[WARN] Elasticsearch log channel full, dropping log entry")
		}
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
