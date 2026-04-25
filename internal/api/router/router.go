package router

import (
	"database/sql"
	"html/template"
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
	postRepo := repositories.NewPostRepo(db)
	authService := services.NewAuthService(userRepo, sessionRepo)
	postService := services.NewPostService(postRepo)
	authHandler := handlers.NewAuthHandler(authService, db)
	postHandler := handlers.NewPostHandler(postService)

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

	mux.Handle("/post/new", requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			currentUserID, hasCurrentUser := auth.GetUserID(r)
			tmpl, err := template.ParseFiles("web/templates/create_post.html")
			if err != nil {
				http.Error(w, "Template error", http.StatusInternalServerError)
				return
			}
			tmpl.Execute(w, map[string]interface{}{
				"CurrentUserID":  currentUserID,
				"HasCurrentUser": hasCurrentUser,
			})
		case http.MethodPost:
			postHandler.CreatePost(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})))
	mux.Handle("/post/{id}/comment", requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})))
	mux.Handle("/reaction/post", requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})))
	mux.Handle("/reaction/comment", requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})))

	// Public routes
	mux.HandleFunc("/post", postHandler.GetPostByID)
	mux.HandleFunc("/posts", postHandler.ListAllPosts)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("web/templates/index.html")
		if err != nil {
			http.Error(w, "Template error", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
	})

	return mux
}
