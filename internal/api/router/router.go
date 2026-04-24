package router

import (
	"database/sql"
	"net/http"

	"learn.zone01kisumu.ke/git/aabrown/forum/internal/api/middleware"
)

func NewRoutes(db *sql.DB) http.Handler {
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
	mux.Handle("/logout", auth.RequireAuth(db)(handler))

	mux.Handle("/post/new", auth.RequireAuth(db)(handler))
	mux.Handle("/post/{id}", handler)
	mux.Handle("/post/{id}/comment", auth.RequireAuth(db)(handler))
	
	mux.Handle("/reaction/post", auth.RequireAuth(db)(handler))
	mux.Handle("/reaction/comment", auth.RequireAuth(db)(handler))

	return mux
}
