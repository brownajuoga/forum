# Build stage
FROM golang:1.25-alpine AS builder

# Install build dependencies for CGO
RUN apk add --no-cache gcc musl-dev sqlite-dev

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .

# Enable CGO for SQLite
RUN CGO_ENABLED=1 go build -o forum ./cmd/server/main.go

# Final stage
FROM alpine:latest

LABEL name="forum" \
      description="Web forum with Go and SQLite" \
      maintainers="Aaron Brown" \
      project="Zone01 Go Curriculum" \
      language="Golang"

# Install SQLite runtime
RUN apk add --no-cache sqlite

COPY --from=builder /app/forum /app/
COPY --from=builder /app/web /app/web

WORKDIR /app
EXPOSE 8080
ENTRYPOINT ["./forum"]