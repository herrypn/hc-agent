.PHONY: run build clean tidy

## Run the agent (reads .env automatically)
run:
	go run main.go

## Build binary
build:
	go build -o hc-agent .

## Tidy dependencies
tidy:
	go mod tidy

## Clean build artifacts and logs
clean:
	rm -f hc-agent
	rm -rf logs/
