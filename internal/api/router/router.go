package router

import (
	"database/sql"
	"net/http"

	"learn.zone01kisumu.ke/git/aabrown/forum/internal/api/handlers"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/api/middleware"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/repositories"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/services"
)

func NewRoutes(db *sql.DB) http.Handler {
	// Wire up dependencies
	userRepo := repositories.NewUserRepo(db)
	sessionRepo := repositories.NewSessionRepo(db)
	authService := services.NewAuthService(userRepo, sessionRepo)
	authHandler := handlers.NewAuthHandler(authService, db)

	mux := http.NewServeMux()
	// Serve static files
    fs := http.FileServer(http.Dir("web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Auth routes
	mux.HandleFunc("/register", authHandler.RegisterPage)
	mux.HandleFunc("/register/submit", authHandler.Register)
	mux.HandleFunc("/login", authHandler.LoginPage)
	mux.HandleFunc("/login/submit", authHandler.Login)
	mux.HandleFunc("/logout", authHandler.Logout)

	// Protected routes
	requireAuth := auth.RequireAuth(db)

	mux.Handle("/post/new", requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})))
	mux.Handle("/post/{id}/comment", requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})))
	mux.Handle("/reaction/post", requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})))
	mux.Handle("/reaction/comment", requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})))

	// Public routes
	mux.HandleFunc("/post/{id}", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {})

	return mux
}