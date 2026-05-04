# Build stage
FROM golang:1.25-alpine AS builder

RUN apk add --no-cache gcc musl-dev sqlite-dev

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -o forum ./cmd/server/main.go

# Final stage
FROM alpine:latest

LABEL name="forum" \
      description="Web forum with Go and SQLite" \
      maintainers="Aaron Brown, Samuel Thuku, Favor Charles, Ryan Kikayi, Ibrahim Samwel" \
      project="Zone01 Go Curriculum" \
      language="Golang"

COPY --from=builder /app/forum /app/
COPY --from=builder /app/web /app/web
COPY --from=builder /app/data /app/data

ENV DB_PATH=/app/data/forum.db
ENV APP_ROOT=/app

WORKDIR /app

EXPOSE 8080
ENTRYPOINT ["./forum"]