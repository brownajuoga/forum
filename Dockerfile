# Build stage
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache gcc musl-dev sqlite

# Set working directory
WORKDIR /app

# Copy go mod files first (for dependency caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o forum ./cmd/server/main.go

# Final stage
FROM alpine:3.19

# Install runtime dependencies
RUN apk add --no-cache ca-certificates sqlite

# Create app user
RUN adduser -D -g '' appuser

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/forum .

# Copy web templates and static files
COPY --from=builder /app/web ./web

# Create data directory with proper permissions
RUN mkdir -p /app/data && chown -R appuser:appuser /app

# Switch to non-root user
USER appuser

EXPOSE 8080

# Metadata labels
LABEL org.opencontainers.image.title="Forum App"
LABEL org.opencontainers.image.description="Web forum: Go and SQLite"
LABEL org.opencontainers.image.version="1.0.0"

# Run 
CMD ["./forum"]