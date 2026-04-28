BINARY   := hc-agent
VERSION  := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS  := -ldflags "-s -w -X main.version=$(VERSION)"
OUT_DIR  := dist

.PHONY: run build tidy clean \
        build-all \
        build-mac-amd64 build-mac-arm64 \
        build-linux-amd64 build-linux-arm64 build-linux-arm \
        build-windows-amd64 build-windows-arm64

# ── Dev ──────────────────────────────────────────────────────────────────────

## Run the agent (reads .env automatically)
run:
	go run main.go

## Build binary for the current platform
build:
	go build $(LDFLAGS) -o $(BINARY) .

## Tidy dependencies
tidy:
	go mod tidy

## Remove binary, dist/, and logs/
clean:
	rm -f $(BINARY)
	rm -rf $(OUT_DIR) logs/

# ── Cross-compile (all targets) ───────────────────────────────────────────────

## Build for ALL supported platforms (output → dist/)
build-all: \
	build-mac-amd64 build-mac-arm64 \
	build-linux-amd64 build-linux-arm64 build-linux-arm \
	build-windows-amd64 build-windows-arm64
	@echo "\n✅  All binaries built in $(OUT_DIR)/"
	@ls -lh $(OUT_DIR)/

# ── macOS ─────────────────────────────────────────────────────────────────────

build-mac-amd64:
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(OUT_DIR)/$(BINARY)-darwin-amd64 .

build-mac-arm64:
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $(OUT_DIR)/$(BINARY)-darwin-arm64 .

# ── Linux ─────────────────────────────────────────────────────────────────────

build-linux-amd64:
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(OUT_DIR)/$(BINARY)-linux-amd64 .

build-linux-arm64:
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o $(OUT_DIR)/$(BINARY)-linux-arm64 .

## Linux ARMv7 — Raspberry Pi 3/4, older ARM SBCs
build-linux-arm:
	GOOS=linux GOARCH=arm GOARM=7 go build $(LDFLAGS) -o $(OUT_DIR)/$(BINARY)-linux-armv7 .

# ── Windows ───────────────────────────────────────────────────────────────────

build-windows-amd64:
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(OUT_DIR)/$(BINARY)-windows-amd64.exe .

build-windows-arm64:
	GOOS=windows GOARCH=arm64 go build $(LDFLAGS) -o $(OUT_DIR)/$(BINARY)-windows-arm64.exe .
