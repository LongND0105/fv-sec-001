# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy source files
COPY go.mod .
COPY main.go .
COPY main_test.go .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o aggregator main.go

# Runtime stage
FROM alpine:latest

WORKDIR /app

# Install ca-certificates for potential HTTPS needs
RUN apk --no-cache add ca-certificates

# Copy binary from builder
COPY --from=builder /app/aggregator .

# Create results directory
RUN mkdir -p /app/results

# Default command
ENTRYPOINT ["./aggregator"]
CMD ["--input", "/data/ad_data.csv", "--output", "/app/results"]
