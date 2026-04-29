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

RUN apk add --no-cache sqlite

# copy the built binary, web assets and database files from the builder
COPY --from=builder /app/forum /app/
COPY --from=builder /app/web /app/web
COPY --from=builder /app/internal/database /app/internal/database
# include the prebuilt data (forum.db) so the site has content
COPY --from=builder /app/data /app/data
COPY --from=builder /app/go.mod /app/
COPY --from=builder /app/go.sum /app/

# explicitly point the app to the bundled sqlite file to avoid relying on filesystem discovery
ENV DB_PATH=/app/data/forum.db

WORKDIR /app

EXPOSE 8080
ENTRYPOINT ["./forum"]