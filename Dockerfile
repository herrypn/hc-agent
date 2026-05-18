FROM golang:alpine AS builder

WORKDIR /app

# Copy go.mod and go.sum to leverage Docker cache
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o hc-agent .

# Final minimal stage
FROM alpine:latest

WORKDIR /app

# Install tzdata for accurate timezone logging if needed
RUN apk add --no-cache tzdata

# Copy the binary from the builder stage
COPY --from=builder /app/hc-agent .

# Create directory for logs
RUN mkdir -p logs

# Run the executable
CMD ["./hc-agent"]
