# Forum

A web forum built with Go and SQLite. Users can register, create posts, comment, and react with likes and dislikes.

## Features

- User registration and login with session-based authentication
- Passwords hashed with bcrypt
- Create posts with category tags
- Nested comment threads (up to 4 levels deep)
- Like and dislike posts and comments
- Filter posts by category, your own posts, or posts you've liked
- Responsive UI, no JavaScript frameworks

## Tech Stack

| Layer     | Technology                          |
|-----------|-------------------------------------|
| Backend   | Go (standard library)               |
| Database  | SQLite via `github.com/mattn/go-sqlite3` |
| Frontend  | HTML, CSS, Vanilla JS               |
| Container | Docker                              |

## Project Structure
```
forum/
├── cmd/server/
│   └── main.go
├── data/
│   └── forum.db
├── deployments/
│   └── Dockerfile
├── docs/
│   └── erd.md
├── internal/
│   ├── api/
│   │   ├── handlers/
│   │   ├── middleware/
│   │   └── router/
│   ├── auth/
│   ├── database/
│   ├── models/
│   ├── repositories/
│   ├── services/
│   └── utils/
├── web/
│   ├── static/css/
│   └── templates/
├── tests/
├── go.mod
└── go.sum
```

## Getting Started

### Prerequisites

- Go 1.24+
- GCC (required for `go-sqlite3` CGO compilation)
- Docker (optional)

### Run locally

```bash
git clone https://learn.zone01kisumu.ke/git/aabrown/forum.git
cd forum
go mod tidy
go run cmd/server/main.go
```

The server starts at `http://localhost:8080`.

### Run with Docker

```bash
docker build -t forum .
docker run -p 8080:8080 -v $(pwd)/data:/app/data forum
```


## Testing

```bash
# Run all tests
go test ./...

# Run by package
go test ./tests/repo_tests/...
go test ./tests/service_tests/...
go test ./tests/handler_tests/...
```
