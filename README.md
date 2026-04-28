# Forum

A web forum built with Go and SQLite. Users can register, create posts, comment, and react with likes and dislikes.

### Features

- ✅ User registration and login with session-based authentication
- ✅ Password encryption using bcrypt
- ✅ Create posts with multiple category support
- ✅ Comment on posts
- ✅ Like and dislike posts and comments
- ✅ Filter posts by category
- ✅ Filter posts by user's own posts
- ✅ Filter posts by liked posts
- ✅ Session management with cookies
- ✅ Responsive modern UI
- ✅ Docker support for easy deployment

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
- Docker (optional, for containerized deployment)

### Run locally

```bash
# Clone the repo
git clone https://learn.zone01kisumu.ke/git/<your-username>/forum.git
cd forum

# Install dependencies
go mod tidy

# Run
go run cmd/server/main.go
```

The server starts at `http://localhost:8080`.

### Run with Docker

# Build and start the container
docker-compose up --build

# Stop the container
docker-compose down

# Stop and remove data volume
docker-compose down -v

## Run with Docker (without compose)
```bash
docker build -t forum .
docker run -p 8080:8080 forum
```

## Routes/API Endpoints

Method	Path	Description	Auth Required
GET	/	Homepage — post list	No
GET	/register	Registration form	No
POST	/register/submit	Handle registration	No
GET	/login	Login form	No
POST	/login/submit	Handle login	No
POST	/logout	Clear session and logout	Yes
GET	/post/new	Create post form	Yes
POST	/post/new	Submit new post	Yes
GET	/post	Single post with comments	No
GET	/posts	List all posts	No
GET	/posts/user	Filter posts by user	Yes
GET	/posts/category	Filter posts by category	No
GET	/posts/liked	Filter posts liked by user	Yes
POST	/post/comment	Submit comment	Yes
POST	/reaction/post	Like/dislike a post	Yes
POST	/reaction/comment	Like/dislike a comment	Yes
GET	/health	Health check endpoint	No
GET	/static/*	Serve static files	No

### Testing
# Run all tests
go test ./...

# Run specific package tests
go test ./tests/repo_tests/...
go test ./tests/service_tests/...
go test ./tests/handler_tests/...


### Docker Commands
Command	Description
docker-compose up --build	Build and start containers
docker-compose down	Stop containers
docker-compose down -v	Stop and remove volumes
docker-compose logs -f	View live logs
docker exec -it forum-app sh	Enter container shell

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