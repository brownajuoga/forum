package router

import (
	"database/sql"
	"html/template"
	"net/http"
	"path/filepath"

	"learn.zone01kisumu.ke/git/aabrown/forum/internal/api/handlers"
	auth "learn.zone01kisumu.ke/git/aabrown/forum/internal/api/middleware"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/repositories"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/services"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/utils"

)

func NewRoutes(db *sql.DB) http.Handler {
	// Wire up dependencies
	userRepo := repositories.NewUserRepo(db)
	sessionRepo := repositories.NewSessionRepo(db)
	postRepo := repositories.NewPostRepo(db)
	commentRepo := repositories.NewCommentRepository(db)
	categoryRepo := repositories.NewCategoryRepository(db)
	reactionRepo := repositories.NewReactionRepository(db)
	authService := services.NewAuthService(userRepo, sessionRepo)
	postService := services.NewPostService(postRepo)
	commentService := services.NewCommentService(commentRepo)
	reactionService := services.NewReactionService(reactionRepo)
	authHandler := handlers.NewAuthHandler(authService, db)
	postHandler := handlers.NewPostHandler(db, postService, commentService, reactionService)
	commentHandler := handlers.NewCommentHandler(commentService)
	reactionHandler := handlers.NewReactionHandler(reactionService)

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
			categories, err := categoryRepo.ListAllCategories()
			if err != nil {
				http.Error(w, "Failed to load categories", http.StatusInternalServerError)
				return
			}
			root, _ := utils.FindModuleRoot()
			path := filepath.Join(root, "web", "templates", "create_post.html")


			tmpl, err := template.ParseFiles(path)
			if err != nil {
				http.Error(w, "Template error", http.StatusInternalServerError)
				return
			}
			tmpl.Execute(w, handlers.BuildViewData(db, r, map[string]interface{}{
				"Categories":     categories,
				"CurrentUserID":  currentUserID,
				"HasCurrentUser": hasCurrentUser,
			}))
		case http.MethodPost:
			postHandler.CreatePost(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})))
	mux.Handle("/post/comment", requireAuth(http.HandlerFunc(commentHandler.CreateCommentHandler)))
	mux.Handle("/reaction/post", requireAuth(http.HandlerFunc(reactionHandler.SetPostReaction)))
	mux.Handle("/reaction/comment", requireAuth(http.HandlerFunc(reactionHandler.SetCommentReaction)))

	// Public routes
	mux.HandleFunc("/post", postHandler.GetPostByID)
	mux.HandleFunc("/posts", postHandler.ListAllPosts)

	mux.HandleFunc("/posts/user", postHandler.ListPostsByUser)
	mux.HandleFunc("/posts/category", postHandler.ListPostsByCategory)
	mux.HandleFunc("/posts/liked", postHandler.ListLikedPosts)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		posts, err := postService.ListAllPosts()
		if err != nil {
			http.Error(w, "Failed to fetch posts", http.StatusInternalServerError)
			return
		}
		root, _ := utils.FindModuleRoot()

		tmpl, err := template.ParseFiles(filepath.Join(root, "web", "templates", "index.html"))
		if err != nil {
			http.Error(w, "Template error", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, handlers.BuildViewData(db, r, map[string]interface{}{
			"Posts": posts,
		}))
	})

	return mux
}
