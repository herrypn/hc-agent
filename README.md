# hc-agent — Health Check Agent

A lightweight Go agent that periodically checks multiple HTTP and TCP endpoints and writes results to a JSON log file.

## Features

- ✅ Multiple endpoints via **CSV file**
- 🌐 **HTTP mode** — GET request; 1xx–3xx = UP, else DOWN
- 🔌 **TCP mode** — dial `host:port`; connect = UP, else DOWN
- ⚙️ **Env-file config** — all settings in `.env`
- 📝 **JSON pretty log** — each check appended as a JSON object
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

```bash
# Clone / navigate to the project
cd hc-agent

# Build binary
go build -o hc-agent .
```

Or using Make:

```bash
make build
```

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

# Output log file path (directory is created automatically)
LOG_FILE=./logs/hc.log

# HTTP GET timeout (seconds)
HTTP_TIMEOUT_SECONDS=5

# TCP dial timeout (seconds)
TCP_TIMEOUT_SECONDS=3
```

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

Each check appends a pretty-printed JSON object to the log file:

**UP example:**
```json
{
  "timestamp": "2026-04-28T14:00:00+07:00",
  "name": "Google",
  "mode": "http",
  "target": "https://www.google.com",
  "status": "UP",
  "status_code": 200,
  "latency_ms": 237
}
```

**DOWN example:**
```json
{
  "timestamp": "2026-04-28T14:00:01+07:00",
  "name": "Redis",
  "mode": "tcp",
  "target": "localhost:6379",
  "status": "DOWN",
  "latency_ms": 3,
  "error": "dial tcp 127.0.0.1:6379: connect: connection refused"
}
```

---

## Make Targets

| Target | Description |
|---|---|
| `make run` | Run via `go run main.go` |
| `make build` | Compile binary to `./hc-agent` |
| `make tidy` | Tidy Go dependencies |
| `make clean` | Remove binary and `logs/` directory |

---

## Project Structure

```
hc-agent/
├── main.go                  # Entry point
├── endpoints.csv            # Your endpoint list (not committed)
├── endpoints.csv.example    # Endpoint list template
├── .env                     # Your config (not committed)
├── .env.example             # Config template
├── Makefile
├── config/
│   └── config.go            # Env + CSV parsing
├── checker/
│   ├── result.go            # Shared Result type
│   ├── http.go              # HTTP check
│   └── tcp.go               # TCP check
├── logger/
│   └── logger.go            # JSON log writer
└── scheduler/
    └── scheduler.go         # Periodic runner
```
