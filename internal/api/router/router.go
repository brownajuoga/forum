package router

import (
	"net/http"
)

// GET  /health              	 → health check endpoint //
 
// GET  /                        → homepage (post list) // 

// GET  /register                → registration form
// POST /register                → handle registration

// GET  /login                   → login form
// POST /login                   → handle login

// POST /logout                  → clear session

// GET  /post/new                → create post form (auth required)
// POST /post/new                → submit new post (auth required)

// GET  /post/{id}               → single post + comments

// POST /post/{id}/comment       → submit comment (auth required)

// POST /reaction/post           → like/dislike a post (auth required)

// POST /reaction/comment        → like/dislike a comment (auth required)

// GET  /static/                 → serves CSS, JS, assets //

func NewRoutes() http.Handler {
	mux := http.NewServeMux()
	// Serve static files
	fs := http.FileServer(http.Dir("../internal/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})

	mux.Handle("/", handler)
	mux.Handle("/register", handler)
	mux.Handle("/login", handler)
	mux.Handle("/logout", handler)
	mux.Handle("/post/new", handler)
	mux.Handle("/post/{id}", handler)
	mux.Handle("/post/{id}/comment", handler)
	mux.Handle("/reaction/post", handler)
	mux.Handle("/reaction/comment", handler)

	return mux
}