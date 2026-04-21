# Forum

A web forum built with Go and SQLite. Users can register, create posts, comment, and react with likes and dislikes.

## Features

- User registration and login with session-based authentication
- Create posts with one or more categories
- Nested comments (threaded replies)
- Like and dislike posts and comments
- Filter posts by category, your own posts, or posts you've liked
- Dockerized for easy setup

## Tech Stack

| Layer | Technology |
|-------|------------|
| Backend | Go (standard library) |
| Database | SQLite via `github.com/mattn/go-sqlite3` |
| Frontend | HTML, CSS, Vanilla JS |
| Container | Docker |

## Project Structure

```
.
├── main.go
├── db/
│   ├── db.go
│   └── migrations/
│       └── schema.sql
├── models/
│   └── models.go
├── repository/
│   ├── interfaces.go
│   ├── user_repository.go
│   ├── session_repository.go
│   ├── post_repository.go
│   ├── comment_repository.go
│   ├── category_repository.go
│   └── reaction_repository.go
├── service/
│   ├── auth_service.go
│   ├── post_service.go
│   ├── comment_service.go
│   └── reaction_service.go
├── handler/
│   ├── auth_handler.go
│   ├── post_handler.go
│   ├── comment_handler.go
│   └── reaction_handler.go
├── middleware/
│   └── auth.go
├── static/
│   ├── css/
│   │   ├── base.css
│   │   ├── components.css
│   │   ├── auth.css
│   │   └── comments.css
│   └── js/
│       ├── api.js
│       ├── auth.js
│       ├── posts.js
│       ├── post.js
│       ├── create-post.js
│       └── reactions.js
├── templates/
│   ├── index.html
│   ├── post.html
│   ├── login.html
│   ├── register.html
│   └── create-post.html
├── ERD.md
├── Dockerfile
└── README.md
```

## Getting Started

### Prerequisites

- Go 1.21+
- GCC (required for `go-sqlite3` CGO compilation)
- Docker (optional)

### Run locally

```bash
# Clone the repo
git clone https://learn.zone01kisumu.ke/git/<your-username>/forum.git
cd forum

# Install dependencies
go mod tidy

# Run
go run main.go
```

The server starts at `http://localhost:8080`.

### Run with Docker

```bash
docker build -t forum .
docker run -p 8080:8080 forum
```

## Routes

| Method | Path | Description | Auth required |
|--------|------|-------------|---------------|
| GET | `/` | Homepage — post list with filters | No |
| GET | `/register` | Registration form | No |
| POST | `/register` | Handle registration | No |
| GET | `/login` | Login form | No |
| POST | `/login` | Handle login | No |
| POST | `/logout` | Clear session and redirect | Yes |
| GET | `/post/new` | Create post form | Yes |
| POST | `/post/new` | Submit new post | Yes |
| GET | `/post/{id}` | Single post with comments | No |
| POST | `/post/{id}/comment` | Submit a comment or reply | Yes |
| POST | `/reaction/post` | Like or dislike a post | Yes |
| POST | `/reaction/comment` | Like or dislike a comment | Yes |
| GET | `/static/` | Serves CSS, JS, and assets | No |

## Team

| Member | Area |
|--------|------|
| Member 1 | Database, models, schema |
| Member 2 | Auth (register, login, sessions, middleware) |
| Member 3 | Posts and categories |
| Member 4 | Comments and threading |
| Member 5 | Reactions, routing, Docker |

## License

MIT