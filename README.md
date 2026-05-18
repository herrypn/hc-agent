# hc-agent — Health Check Agent

A lightweight, high-concurrency Go agent that periodically checks multiple HTTP and TCP endpoints and writes structured JSON results to a log file, stdout, or Elasticsearch.

## Features

- ✅ Multiple endpoints via **CSV file**
- 🌐 **HTTP mode** — GET request; 1xx–3xx = UP, else DOWN
- 🔌 **TCP mode** — dial `host:port`; connect = UP, else DOWN
- ⚙️ **Env-file config** — all settings in `.env`
- 📝 **JSON log** — each check appended as a JSON object (file or stdout)
- 🐳 **Docker Support** — ready to run via `docker-compose`
- 🚀 **High Concurrency** — configurable worker pool size for 1000+ endpoints
- 📊 **ELK Streaming** — async log streaming to Elasticsearch (toggle on/off via `ENABLE_ELASTICSEARCH`)
- 📈 **StatsD Metrics** — push latency & status metrics via UDP (toggle on/off via `ENABLE_STATSD`)
- 🕐 **ISO 8601 Timestamps** — configurable timezone (default `Asia/Jakarta`)
- ⏱️ **Periodic execution** — configurable interval; runs immediately on start
- 🛑 **Graceful shutdown** — Ctrl+C / SIGTERM handled cleanly

---

## Prerequisites

Before building, make sure the following tools are installed on your system.

### 1. Go 1.21+

This project requires **Go 1.21 or later**.

**Check your version:**
```bash
go version
# Expected: go version go1.21.x ...
```

**Install Go:**

| OS | Method |
|---|---|
| **macOS** | `brew install go` or download from [go.dev/dl](https://go.dev/dl/) |
| **Linux** | `sudo apt install golang-go` (Ubuntu/Debian) or `sudo dnf install golang` (Fedora/RHEL) or download from [go.dev/dl](https://go.dev/dl/) |
| **Windows** | Download installer from [go.dev/dl](https://go.dev/dl/) |

After installing, ensure Go's binary directory is in your `PATH`:
```bash
export PATH=$PATH:$(go env GOPATH)/bin
```

> Add that line to your `~/.bashrc`, `~/.zshrc`, or equivalent shell profile to persist it.

---

### 2. Git

Required to clone the repository.

```bash
git --version
```

**Install Git:**
- **macOS**: `brew install git` or install Xcode Command Line Tools: `xcode-select --install`
- **Linux**: `sudo apt install git` / `sudo dnf install git`
- **Windows**: [git-scm.com/downloads](https://git-scm.com/downloads)

---

### 3. Make _(optional, for `make` commands)_

`make` is optional — all commands can also be run directly with `go`.

```bash
make --version
```

- **macOS**: included with Xcode Command Line Tools (`xcode-select --install`)
- **Linux**: `sudo apt install make` / `sudo dnf install make`
- **Windows**: install via [GnuWin32](http://gnuwin32.sourceforge.net/packages/make.htm) or use `go` commands directly

---

## Build

The project can be built for multiple environments.

### Option 1: Native Go (Cross-Compile)

You can build for any platform by setting the `GOOS` and `GOARCH` environment variables.

| Target Platform | Command |
|---|---|
| **macOS (Intel/AMD64)** | `GOOS=darwin GOARCH=amd64 go build -o hc-agent-darwin-amd64 .` |
| **macOS (Apple Silicon)** | `GOOS=darwin GOARCH=arm64 go build -o hc-agent-darwin-arm64 .` |
| **Linux (AMD64)** | `GOOS=linux GOARCH=amd64 go build -o hc-agent-linux-amd64 .` |
| **Linux (ARM64)** | `GOOS=linux GOARCH=arm64 go build -o hc-agent-linux-arm64 .` |
| **Linux (ARMv7)** (Raspberry Pi 3/4) | `GOOS=linux GOARCH=arm GOARM=7 go build -o hc-agent-linux-armv7 .` |
| **Windows (AMD64)** | `GOOS=windows GOARCH=amd64 go build -o hc-agent-windows-amd64.exe .` |
| **Windows (ARM64)** | `GOOS=windows GOARCH=arm64 go build -o hc-agent-windows-arm64.exe .` |

> Note: To reduce the binary size, you can append `-ldflags "-s -w"` to the build command (this removes debugging symbols).

### Option 2: Using Make

If you have `make` installed, there are pre-configured cross-compile targets that automatically build stripped binaries into the `dist/` directory.

```bash
# Build for your current local OS and output as 'hc-agent'
make build

# Build for all platforms (outputs to dist/)
make build-all

# Or build individual platforms:
make build-mac-arm64
make build-linux-amd64
make build-windows-amd64
```
Check the `Makefile` for the full list of supported targets.

---

## Configuration

### 1. Copy env template

```bash
cp .env.example .env
```

### 2. Edit `.env`

```env
# Path to CSV file listing endpoints (see below)
ENDPOINTS_FILE=./endpoints.csv

# How often to run checks (seconds)
INTERVAL_SECONDS=30

# Environment name (e.g., dev, prod) added to logs and metric prefix
APP_ENV=prod

# Output log file path (directory is created automatically)
LOG_FILE=./logs/hc.log

# Set to "stdout" to print JSON logs to standard output instead of a file (useful for Kubernetes/Docker)
LOG_OUTPUT=file

# HTTP GET timeout (seconds)
HTTP_TIMEOUT_SECONDS=5

# TCP dial timeout (seconds)
TCP_TIMEOUT_SECONDS=3

# Max concurrent workers for checking endpoints
WORKER_POOL_SIZE=1000

# ── StatsD Metrics ────────────────────────────
# Set to "true" to enable StatsD metric export
ENABLE_STATSD=false
# UDP address for StatsD server (e.g., 127.0.0.1:8125)
STATSD_ADDRESS=
# Prefix for metrics sent to StatsD
STATSD_PREFIX=hc_agent.

# ── Elasticsearch (ELK) Streaming ─────────────
# Set to "true" to enable async log streaming to Elasticsearch
ENABLE_ELASTICSEARCH=false
# URL to Elasticsearch (e.g., http://localhost:9200)
ELASTICSEARCH_URL=
# Elasticsearch Index Name
ELASTICSEARCH_INDEX=hc-agent-logs
# API Key for authentication (Authorization: ApiKey <KEY>)
ELASTICSEARCH_API_KEY=

# ── Timestamp ─────────────────────────────────
# IANA timezone for ISO 8601 log timestamps (default: Asia/Jakarta)
TIMESTAMP_TIMEZONE=Asia/Jakarta
```

#### Feature Toggles

| Variable | Values | Default | Description |
|---|---|---|---|
| `ENABLE_STATSD` | `true` / `false` | `false` | Enable StatsD metric export via UDP |
| `ENABLE_ELASTICSEARCH` | `true` / `false` | `false` | Enable async log streaming to Elasticsearch |
| `TIMESTAMP_TIMEZONE` | Any IANA timezone | `Asia/Jakarta` | Timezone for ISO 8601 timestamps in log entries |

### 3. Edit `endpoints.csv`

```bash
cp endpoints.csv.example endpoints.csv
```

CSV format — first row is the required header:

```csv
name,mode,target
Google,http,https://www.google.com
GitHub,http,https://github.com
Redis,tcp,localhost:6379
MyAPI,http,http://localhost:8080/health
```

| Column | Values | Description |
|---|---|---|
| `name` | Any label | Display name for the endpoint |
| `mode` | `http` or `tcp` | Check protocol |
| `target` | URL or `host:port` | What to check |

> Lines starting with `#` in the CSV are treated as comments and ignored.

---

## Run

```bash
# Run directly
./hc-agent

# Or via Make
make run

# Or without building first
go run main.go

# Or via Docker Compose
docker compose up -d --build
```

### Example output

```
📋 Log file: ./logs/hc.log
📡 Endpoints:
   • [http] Google → https://www.google.com
   • [http] GitHub → https://github.com
   • [tcp] Redis   → localhost:6379
🚀 Health check agent started — interval: 30s, endpoints: 3
✅ [http] Google (https://www.google.com) — 237ms
✅ [http] GitHub (https://github.com) — 289ms
❌ [tcp] Redis (localhost:6379) — 3ms — error: connection refused

🔄 Running checks at 2026-04-28T14:30:00+07:00
...
^C
🛑 Agent shutting down gracefully.
```

### Stop

Press **Ctrl+C** or send `SIGTERM` to the process.

---

## Log Format

Each check appends a JSON object to the log file (or stdout):

**UP example:**
```json
{"timestamp":"2026-04-28T14:00:00+07:00","env":"prod","name":"Google","mode":"http","target":"https://www.google.com","status":"UP","status_code":200,"latency_ms":237}
```

**DOWN example:**
```json
{"timestamp":"2026-04-28T14:00:01+07:00","env":"prod","name":"Redis","mode":"tcp","target":"localhost:6379","status":"DOWN","latency_ms":3,"error":"dial tcp 127.0.0.1:6379: connect: connection refused"}
```

---

## Make Targets

| Target | Description |
|---|---|
| `make run` | Run via `go run main.go` |
| `make build` | Compile binary to `./hc-agent` for your current OS |
| `make build-all` | Cross-compile for all supported architectures to `dist/` |
| `make tidy` | Tidy Go dependencies |
| `make clean` | Remove binaries and `logs/` directory |

*(See `Makefile` for individual platform build targets like `build-linux-amd64`)*

---

## Project Structure

```
hc-agent/
├── main.go                  # Entry point
├── Dockerfile               # Docker build instructions
├── docker-compose.yml       # Docker Compose configuration
├── endpoints.csv            # Your endpoint list (not committed)
├── endpoints.csv.example    # Endpoint list template
├── .env                     # Your config (not committed)
├── .env copy.example        # Config template
├── Makefile
├── config/
│   └── config.go            # Env + CSV parsing, feature toggles
├── checker/
│   ├── result.go            # Shared Result type
│   ├── http.go              # HTTP check
│   └── tcp.go               # TCP check
├── logger/
│   └── logger.go            # JSON log writer + ELK streaming
├── statsd/
│   └── statsd.go            # Async UDP StatsD client
└── scheduler/
    └── scheduler.go         # Periodic runner with worker pool
```
