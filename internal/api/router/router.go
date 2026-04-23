package router

import (
	"net/http"
)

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
