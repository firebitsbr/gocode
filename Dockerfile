# Multi-stage build for optimized gocode Docker image

# Stage 1: Build
FROM golang:1.25-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git make

WORKDIR /build

# Copy go mod files first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o gocode \
    ./cmd/gocode

# Stage 2: Runtime
FROM alpine:3.19

# Install runtime dependencies
RUN apk add --no-cache \
    ca-certificates \
    git \
    bash \
    curl

# Create non-root user
RUN addgroup -g 1000 gocode && \
    adduser -D -u 1000 -G gocode gocode

# Create necessary directories
RUN mkdir -p /home/gocode/.gocode /workspace && \
    chown -R gocode:gocode /home/gocode /workspace

# Copy binary from builder
COPY --from=builder /build/gocode /usr/local/bin/gocode

# Copy example configuration
COPY gocode.yaml.example /home/gocode/.gocode/config.yaml.example

# Switch to non-root user
USER gocode
WORKDIR /workspace

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD gocode version || exit 1

# Default command
ENTRYPOINT ["gocode"]
CMD ["--help"]
