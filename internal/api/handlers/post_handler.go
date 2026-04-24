package handlers

import (
<<<<<<< HEAD
	"database/sql"
	"log"
=======
	"html/template"
>>>>>>> 960f14a (feat(repository): implement PostHandler with CRUD operations for posts)
	"net/http"
	"strings"

	"github.com/gofrs/uuid/v5"
<<<<<<< HEAD
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/api/middleware"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/repositories"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/services"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/utils"
)

type PostHandler struct {
	db              *sql.DB
	service         *services.PostService
	commentService  *services.CommentService
	reactionService *services.ReactionService
}

func NewPostHandler(db *sql.DB, service *services.PostService, commentService *services.CommentService, reactionService *services.ReactionService) *PostHandler {
	return &PostHandler{db: db, service: service, commentService: commentService, reactionService: reactionService}
=======
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/services"
)

type PostHandler struct {
	service *services.PostService
}

func NewPostHandler(service *services.PostService) *PostHandler {
	return &PostHandler{service: service}
>>>>>>> 960f14a (feat(repository): implement PostHandler with CRUD operations for posts)
}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

<<<<<<< HEAD
=======
	userIDStr := strings.TrimSpace(r.FormValue("user_id"))
>>>>>>> 960f14a (feat(repository): implement PostHandler with CRUD operations for posts)
	title := strings.TrimSpace(r.FormValue("title"))
	content := strings.TrimSpace(r.FormValue("content"))
	categoryStrs := r.Form["categories"]

<<<<<<< HEAD
<<<<<<< HEAD
	userID, ok := middleware.GetUserID(r)
	if !ok || userID == uuid.Nil {
		h.renderCreatePostError(w, r, "Unable to identify the logged-in user")
=======
	userID, err := uuid.FromString(userIDStr)
	if err != nil {
		h.renderCreatePostError(w, "Invalid user ID")
>>>>>>> fc6057d (refactor(repository): update UUID parsing to use FromString method and add likes/dislikes fields to Post model)
=======
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		h.renderCreatePostError(w, "Invalid user ID")
>>>>>>> 960f14a (feat(repository): implement PostHandler with CRUD operations for posts)
		return
	}

	post := &models.Post{
		ID:      uuid.Must(uuid.NewV4()),
		UserID:  userID,
		Title:   title,
		Content: content,
	}

	for _, cat := range categoryStrs {
<<<<<<< HEAD
		catID, err := uuid.FromString(cat)
		if err != nil {
			h.renderCreatePostError(w, r, "Invalid category ID: "+cat)
=======
		catID, err := uuid.Parse(cat)
		if err != nil {
			h.renderCreatePostError(w, "Invalid category ID: "+cat)
>>>>>>> 960f14a (feat(repository): implement PostHandler with CRUD operations for posts)
			return
		}
		post.Categories = append(post.Categories, models.Category{ID: catID})
	}

	if err := h.service.CreatePost(post); err != nil {
<<<<<<< HEAD
		h.renderCreatePostError(w, r, err.Error())
=======
		h.renderCreatePostError(w, err.Error())
>>>>>>> 960f14a (feat(repository): implement PostHandler with CRUD operations for posts)
		return
	}

	http.Redirect(w, r, "/posts", http.StatusSeeOther)
}

<<<<<<< HEAD
func (h *PostHandler) GetPostCreateForm(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/post/new" {
		http.NotFound(w, r)
		return
	}
	switch r.Method {
	case http.MethodGet:
		var user *models.User
		currentUserID, hasCurrentUser := middleware.GetUserID(r)

		if hasCurrentUser && currentUserID != uuid.Nil {
			userRepo := repositories.NewUserRepo(h.db)
			user, _ = userRepo.GetUserByID(currentUserID)
		}

		utils.TemplateExecuter(w, r, "create_post", BuildViewData(h.db, r, map[string]interface{}{
			"CurrentUserID":   currentUserID,
			"HasCurrentUser":  hasCurrentUser,
			"IsAuthenticated": hasCurrentUser,
			"Username":        user.UserName,
		}))
	case http.MethodPost:
		h.CreatePost(w, r)
	default:
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}

func (h *PostHandler) GetPostByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := uuid.FromString(idStr)
=======
func (h *PostHandler) GetPostByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := uuid.Parse(idStr)
>>>>>>> 960f14a (feat(repository): implement PostHandler with CRUD operations for posts)
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	post, err := h.service.GetPostByID(id)
	if err != nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

<<<<<<< HEAD
	comments, err := h.commentService.GetCommentsForPost(id)
	if err != nil {
		http.Error(w, "Failed to fetch comments", http.StatusInternalServerError)
		return
	}

	// Build nested comment tree up to depth 3 and count total comments
	var buildTree func(c *models.Comment, currentDepth int) int
	buildTree = func(c *models.Comment, currentDepth int) int {
		// Allow up to 10 levels of nested comments
		if currentDepth >= 10 {
			return 0
		}
		total := 0
		replies, err := h.commentService.GetReplies(c.ID)
		if err != nil {
			return 0
		}
		for _, r := range replies {
			likes, dislikes, err := h.reactionService.GetCommentReactionCounts(r.ID)
			if err == nil {
				r.LikeCount = likes
				r.DislikeCount = dislikes
			}
			childCount := buildTree(r, currentDepth+1) // populate r.Replies and count descendants
			c.Replies = append(c.Replies, r)
			total++             // count this reply
			total += childCount // add count of nested replies
		}
		return total
	}

	totalCommentCount := 0
	for _, comment := range comments {
		likes, dislikes, err := h.reactionService.GetCommentReactionCounts(comment.ID)
		if err != nil {
			http.Error(w, "Failed to fetch comment reactions", http.StatusInternalServerError)
			return
		}
		comment.LikeCount = likes
		comment.DislikeCount = dislikes
		totalCommentCount++                        // count this top-level comment
		totalCommentCount += buildTree(comment, 1) // count all nested replies
	}

	// Determine authentication status
	data := map[string]interface{}{
		"Post":         post,
		"Comments":     comments,
		"CommentCount": totalCommentCount,
	}
	BuildViewData(h.db, r, data)
	isAuth := data["IsAuthenticated"].(bool)

	// Set IsAuthenticated on all comments (including nested replies)
	var setAuth func(c *models.Comment)
	setAuth = func(c *models.Comment) {
		c.IsAuthenticated = isAuth
		for _, reply := range c.Replies {
			setAuth(reply)
		}
	}
	for _, comment := range comments {
		setAuth(comment)
	}

	if err := utils.TemplateExecuter(w, r, "post", data); err != nil {
		log.Printf("post template execute error %v", err)
	}
=======
	tmpl, err := template.ParseFiles("web/templates/post.html")
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, map[string]interface{}{
		"Post": post,
	})
>>>>>>> 960f14a (feat(repository): implement PostHandler with CRUD operations for posts)
}

func (h *PostHandler) ListAllPosts(w http.ResponseWriter, r *http.Request) {
	posts, err := h.service.ListAllPosts()
	if err != nil {
		http.Error(w, "Failed to fetch posts", http.StatusInternalServerError)
		return
	}

<<<<<<< HEAD
	if err := utils.TemplateExecuter(w, r, "index", BuildViewData(h.db, r, map[string]interface{}{
		"Posts": posts,
	})); err != nil {
		log.Printf("create_post template execute error: %v", err)
	}
=======
	tmpl, err := template.ParseFiles("web/templates/posts.html")
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, map[string]interface{}{
		"Posts": posts,
	})
>>>>>>> 960f14a (feat(repository): implement PostHandler with CRUD operations for posts)
}

func (h *PostHandler) ListPostsByUser(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("user_id")
<<<<<<< HEAD
	userID, err := uuid.FromString(idStr)
=======
	userID, err := uuid.Parse(idStr)
>>>>>>> 960f14a (feat(repository): implement PostHandler with CRUD operations for posts)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	posts, err := h.service.ListPostsByUser(userID)
	if err != nil {
		http.Error(w, "Error fetching posts", http.StatusInternalServerError)
		return
	}

<<<<<<< HEAD
	if err := utils.TemplateExecuter(w, r, "index", BuildViewData(h.db, r, map[string]interface{}{
		"Posts": posts,
	})); err != nil {
		log.Printf("create_post template execute error: %v", err)
	}
=======
	tmpl, err := template.ParseFiles("web/templates/posts.html")
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, map[string]interface{}{
		"Posts": posts,
	})
>>>>>>> 960f14a (feat(repository): implement PostHandler with CRUD operations for posts)
}

func (h *PostHandler) ListPostsByCategory(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("category_id")
<<<<<<< HEAD
	categoryID, err := uuid.FromString(idStr)
=======
	categoryID, err := uuid.Parse(idStr)
>>>>>>> 960f14a (feat(repository): implement PostHandler with CRUD operations for posts)
	if err != nil {
		http.Error(w, "Invalid category ID", http.StatusBadRequest)
		return
	}

	posts, err := h.service.ListPostsByCategory(categoryID)
	if err != nil {
		http.Error(w, "Error fetching posts", http.StatusInternalServerError)
		return
	}

<<<<<<< HEAD
	if err := utils.TemplateExecuter(w, r, "index", BuildViewData(h.db, r, map[string]interface{}{
		"Posts": posts,
	})); err != nil {
		log.Printf("create_post template execute error: %v", err)
	}
=======
	tmpl, err := template.ParseFiles("web/templates/posts.html")
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, map[string]interface{}{
		"Posts": posts,
	})
>>>>>>> 960f14a (feat(repository): implement PostHandler with CRUD operations for posts)
}

func (h *PostHandler) ListLikedPosts(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("user_id")
<<<<<<< HEAD
	userID, err := uuid.FromString(idStr)
=======
	userID, err := uuid.Parse(idStr)
>>>>>>> 960f14a (feat(repository): implement PostHandler with CRUD operations for posts)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	posts, err := h.service.ListPostsLikedByUser(userID)
	if err != nil {
		http.Error(w, "Error fetching posts", http.StatusInternalServerError)
		return
	}

<<<<<<< HEAD
	if err := utils.TemplateExecuter(w, r, "index", BuildViewData(h.db, r, map[string]interface{}{
		"Posts": posts,
	})); err != nil {
		log.Printf("posts template execute error: %v", err)
	}
}

// Helper: render create post page with an error
func (h *PostHandler) renderCreatePostError(w http.ResponseWriter, r *http.Request, errorMsg string) {
	currentUserID, hasCurrentUser := middleware.GetUserID(r)
	if err := utils.TemplateExecuter(w, r, "create_post", BuildViewData(h.db, r, map[string]interface{}{
		"Error":          errorMsg,
		"CurrentUserID":  currentUserID,
		"HasCurrentUser": hasCurrentUser,
	})); err != nil {
		log.Printf("create_post template execute error: %v", err)
	}
}
=======
	tmpl, err := template.ParseFiles("web/templates/posts.html")
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, map[string]interface{}{
		"Posts": posts,
	})
}

// Helper: render create post page with an error
func (h *PostHandler) renderCreatePostError(w http.ResponseWriter, errorMsg string) {
	tmpl, _ := template.ParseFiles("web/templates/create_post.html")
	tmpl.Execute(w, map[string]interface{}{
		"Error": errorMsg,
	})
}
>>>>>>> 960f14a (feat(repository): implement PostHandler with CRUD operations for posts)
