package config

import (
	"encoding/csv"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Mode represents the check protocol
type Mode string

const (
	ModeHTTP Mode = "http"
	ModeTCP  Mode = "tcp"
)

// Endpoint holds config for a single target to check
type Endpoint struct {
	Name   string
	Mode   Mode
	Target string
}

// Config holds the full agent configuration
type Config struct {
	Endpoints          []Endpoint
	IntervalSeconds    int
	LogFile            string
	LogOutput          string
	HTTPTimeoutSeconds int
	TCPTimeoutSeconds  int
	WorkerPoolSize     int    // max concurrent endpoint checks
	AppEnv             string // e.g. dev, prod

	// Timestamp
	TimestampTimezone string // IANA timezone name, e.g. "Asia/Jakarta"

	// Elasticsearch (ELK) streaming
	EnableElasticsearch bool
	ElasticsearchURL    string
	ElasticsearchIndex  string
	ElasticsearchAPIKey string

	// StatsD metrics
	EnableStatsD  bool
	StatsdAddress string
	StatsdPrefix  string
}

// Load reads .env (if present) and parses all config from environment
func Load(envFile string) (*Config, error) {
	// Load .env file if it exists; ignore error (env vars may already be set)
	_ = godotenv.Load(envFile)

	csvFile := os.Getenv("ENDPOINTS_FILE")
	if csvFile == "" {
		csvFile = "./endpoints.csv"
	}

	endpoints, err := parseEndpointsCSV(csvFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load endpoints from %q: %w", csvFile, err)
	}

	interval, err := getEnvInt("INTERVAL_SECONDS", 30)
	if err != nil {
		return nil, err
	}

	logFile := os.Getenv("LOG_FILE")
	if logFile == "" {
		logFile = "./logs/hc.log"
	}

	logOutput := strings.ToLower(os.Getenv("LOG_OUTPUT"))
	if logOutput != "stdout" {
		logOutput = "file" // default
	}

	httpTimeout, err := getEnvInt("HTTP_TIMEOUT_SECONDS", 5)
	if err != nil {
		return nil, err
	}

	tcpTimeout, err := getEnvInt("TCP_TIMEOUT_SECONDS", 3)
	if err != nil {
		return nil, err
	}

	workerPool, err := getEnvInt("WORKER_POOL_SIZE", runtime.NumCPU())
	if err != nil {
		return nil, err
	}
	if workerPool < 1 {
		workerPool = 1
	}

	appEnv := os.Getenv("APP_ENV")
	if appEnv == "" {
		appEnv = "dev"
	}

	// Timestamp timezone
	timestampTZ := os.Getenv("TIMESTAMP_TIMEZONE")
	if timestampTZ == "" {
		timestampTZ = "Asia/Jakarta"
	}

	// Elasticsearch (ELK) streaming — controlled by ENABLE_ELASTICSEARCH=true
	enableES := strings.ToLower(os.Getenv("ENABLE_ELASTICSEARCH")) == "true"
	esURL := strings.TrimRight(os.Getenv("ELASTICSEARCH_URL"), "/")
	esIndex := os.Getenv("ELASTICSEARCH_INDEX")
	if esIndex == "" {
		esIndex = "hc-agent-logs"
	}
	esAPIKey := os.Getenv("ELASTICSEARCH_API_KEY")

	// StatsD metrics — controlled by ENABLE_STATSD=true
	enableStatsD := strings.ToLower(os.Getenv("ENABLE_STATSD")) == "true"
	statsdAddress := os.Getenv("STATSD_ADDRESS")
	statsdPrefix := os.Getenv("STATSD_PREFIX")
	if statsdPrefix == "" {
		statsdPrefix = "hc_agent."
	}
	if !strings.HasSuffix(statsdPrefix, ".") {
		statsdPrefix += "."
	}

	return &Config{
		Endpoints:           endpoints,
		IntervalSeconds:     interval,
		LogFile:             logFile,
		LogOutput:           logOutput,
		HTTPTimeoutSeconds:  httpTimeout,
		TCPTimeoutSeconds:   tcpTimeout,
		WorkerPoolSize:      workerPool,
		AppEnv:              appEnv,
		TimestampTimezone:   timestampTZ,
		EnableElasticsearch: enableES,
		ElasticsearchURL:    esURL,
		ElasticsearchIndex:  esIndex,
		ElasticsearchAPIKey: esAPIKey,
		EnableStatsD:        enableStatsD,
		StatsdAddress:       statsdAddress,
		StatsdPrefix:        statsdPrefix,
	}, nil
}

// parseEndpointsCSV reads a CSV file with header: name,mode,target
// Lines starting with '#' and blank lines are skipped.
func parseEndpointsCSV(path string) ([]Endpoint, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("cannot open CSV file: %w", err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.Comment = '#'
	r.TrimLeadingSpace = true

	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("CSV parse error: %w", err)
	}

	var endpoints []Endpoint
	for i, rec := range records {
		// Skip header row
		if i == 0 && strings.EqualFold(strings.TrimSpace(rec[0]), "name") {
			continue
		}
		if len(rec) != 3 {
			return nil, fmt.Errorf("row %d: expected 3 columns (name,mode,target), got %d", i+1, len(rec))
		}

		mode := Mode(strings.ToLower(strings.TrimSpace(rec[1])))
		if mode != ModeHTTP && mode != ModeTCP {
			return nil, fmt.Errorf("row %d: unsupported mode %q (must be http or tcp)", i+1, mode)
		}

		endpoints = append(endpoints, Endpoint{
			Name:   strings.TrimSpace(rec[0]),
			Mode:   mode,
			Target: strings.TrimSpace(rec[2]),
		})
	}

	if len(endpoints) == 0 {
		return nil, fmt.Errorf("no valid endpoints found in %q", path)
	}

	return endpoints, nil
}

func getEnvInt(key string, defaultVal int) (int, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return defaultVal, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("env var %s=%q is not a valid integer", key, raw)
	}
	return v, nil
}
