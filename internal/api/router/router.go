package router

import (
	"database/sql"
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
	reactionRepo := repositories.NewReactionRepository(db)
	authService := services.NewAuthService(userRepo, sessionRepo)
	postService := services.NewPostService(postRepo)
	commentService := services.NewCommentService(commentRepo)
	reactionService := services.NewReactionService(reactionRepo)
	authHandler := handlers.NewAuthHandler(authService, db)
	postHandler := handlers.NewPostHandler(db, postService, commentService, reactionService)
	commentHandler := handlers.NewCommentHandler(commentService, postService)
	reactionHandler := handlers.NewReactionHandler(reactionService)

	mux := http.NewServeMux()
	// Serve static files
	root, _ := utils.FindModuleRoot()
	fs := http.FileServer(http.Dir(filepath.Join(root, "web", "static")))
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

	mux.Handle("/post/new", requireAuth(http.HandlerFunc(postHandler.GetPostCreateForm)))
	mux.Handle("/post/comment", requireAuth(http.HandlerFunc(commentHandler.CreateCommentHandler)))
	mux.Handle("/reaction/post", requireAuth(http.HandlerFunc(reactionHandler.SetPostReaction)))
	mux.Handle("/reaction/comment", requireAuth(http.HandlerFunc(reactionHandler.SetCommentReaction)))
	mux.Handle("/posts/user", requireAuth(http.HandlerFunc(postHandler.ListPostsByUser)))
	mux.Handle("/posts/liked", requireAuth(http.HandlerFunc(postHandler.ListLikedPosts)))
	mux.Handle("/post/edit", requireAuth(http.HandlerFunc(postHandler.GetEditPostForm)))
	mux.Handle("/post/delete", requireAuth(http.HandlerFunc(postHandler.DeletePost)))
	mux.Handle("/comment/delete", requireAuth(http.HandlerFunc(commentHandler.DeleteCommentHandler)))

	// Public routes
	mux.HandleFunc("/post", postHandler.GetPostByID)
	mux.HandleFunc("/posts/category", postHandler.ListPostsByCategory)
	mux.HandleFunc("/posts", postHandler.ListAllPosts)

	// Reply to a comment (expects parentID as form field)
	mux.Handle("/comment/reply", requireAuth(http.HandlerFunc(commentHandler.CreateReplyHandler)))

	// Default route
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

		utils.TemplateExecuter(w, r, "index", handlers.BuildViewData(db, r, map[string]interface{}{
			"Posts": posts,
		}))
	})

	return mux
}
