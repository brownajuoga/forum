package handlers

import (
<<<<<<< HEAD
	"html/template"
	"net/http"
	"strings"

	"github.com/gofrs/uuid/v5"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/services"
)

type PostHandler struct {
	service *services.PostService
}

func NewPostHandler(service *services.PostService) *PostHandler {
	return &PostHandler{service: service}
=======
	"database/sql"
	"html/template"
	"log"
	"net/http"
	"strings"
	"path/filepath"

	"github.com/gofrs/uuid/v5"
	authmiddleware "learn.zone01kisumu.ke/git/aabrown/forum/internal/api/middleware"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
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
>>>>>>> structure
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
	userIDStr := strings.TrimSpace(r.FormValue("user_id"))
=======
>>>>>>> structure
	title := strings.TrimSpace(r.FormValue("title"))
	content := strings.TrimSpace(r.FormValue("content"))
	categoryStrs := r.Form["categories"]

<<<<<<< HEAD
	userID, err := uuid.FromString(userIDStr)
	if err != nil {
		h.renderCreatePostError(w, "Invalid user ID")
=======
	userID, ok := authmiddleware.GetUserID(r)
	if !ok || userID == uuid.Nil {
		h.renderCreatePostError(w, r, "Unable to identify the logged-in user")
>>>>>>> structure
		return
	}

	post := &models.Post{
		ID:      uuid.Must(uuid.NewV4()),
		UserID:  userID,
		Title:   title,
		Content: content,
	}

	for _, cat := range categoryStrs {
		catID, err := uuid.FromString(cat)
		if err != nil {
<<<<<<< HEAD
			h.renderCreatePostError(w, "Invalid category ID: "+cat)
=======
			h.renderCreatePostError(w, r, "Invalid category ID: "+cat)
>>>>>>> structure
			return
		}
		post.Categories = append(post.Categories, models.Category{ID: catID})
	}

	if err := h.service.CreatePost(post); err != nil {
<<<<<<< HEAD
		h.renderCreatePostError(w, err.Error())
=======
		h.renderCreatePostError(w, r, err.Error())
>>>>>>> structure
		return
	}

	http.Redirect(w, r, "/posts", http.StatusSeeOther)
}

func (h *PostHandler) GetPostByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := uuid.FromString(idStr)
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

	tmpl, err := template.ParseFiles("web/templates/post.html")
=======
	root, _ := utils.FindModuleRoot()
	path := filepath.Join(root, "web", "templates", "post.html")

	tmpl, err := template.ParseFiles(path)
>>>>>>> structure
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

<<<<<<< HEAD
	tmpl.Execute(w, map[string]interface{}{
		"Post": post,
	})
=======
	comments, err := h.commentService.GetCommentsForPost(id)
	if err != nil {
		http.Error(w, "Failed to fetch comments", http.StatusInternalServerError)
		return
	}
	for _, comment := range comments {
		likes, dislikes, err := h.reactionService.GetCommentReactionCounts(comment.ID)
		if err != nil {
			http.Error(w, "Failed to fetch comment reactions", http.StatusInternalServerError)
			return
		}
		comment.LikeCount = likes
		comment.DislikeCount = dislikes
	}

	if err := tmpl.Execute(w, BuildViewData(h.db, r, map[string]interface{}{
		"Post":         post,
		"Comments":     comments,
		"CommentCount": len(comments),
	})); err != nil {
		log.Printf("post template execute error %v",err)
	}
>>>>>>> structure
}

func (h *PostHandler) ListAllPosts(w http.ResponseWriter, r *http.Request) {
	posts, err := h.service.ListAllPosts()
	if err != nil {
		http.Error(w, "Failed to fetch posts", http.StatusInternalServerError)
		return
	}
<<<<<<< HEAD

	tmpl, err := template.ParseFiles("web/templates/posts.html")
=======
	root, _ := utils.FindModuleRoot()
	path := filepath.Join(root, "web", "templates", "posts.html")
	tmpl, err := template.ParseFiles(path)
>>>>>>> structure
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

<<<<<<< HEAD
	tmpl.Execute(w, map[string]interface{}{
		"Posts": posts,
	})
=======
	if err := tmpl.Execute(w, BuildViewData(h.db, r, map[string]interface{}{
		"Posts": posts,
	})); err != nil {
		log.Printf("create_post template execute error: %v", err)
	}
>>>>>>> structure
}

func (h *PostHandler) ListPostsByUser(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("user_id")
	userID, err := uuid.FromString(idStr)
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

	tmpl, err := template.ParseFiles("web/templates/posts.html")
=======
	root, _ := utils.FindModuleRoot()
	path := filepath.Join(root, "web", "templates", "posts.html")
	tmpl, err := template.ParseFiles(path)
>>>>>>> structure
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

<<<<<<< HEAD
	tmpl.Execute(w, map[string]interface{}{
		"Posts": posts,
	})
=======
	if err := tmpl.Execute(w, BuildViewData(h.db, r, map[string]interface{}{
		"Posts": posts,
	})); err != nil {
		log.Printf("create_post template execute error: %v", err)
	}
>>>>>>> structure
}

func (h *PostHandler) ListPostsByCategory(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("category_id")
	categoryID, err := uuid.FromString(idStr)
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

	tmpl, err := template.ParseFiles("web/templates/posts.html")
=======
	root, _ := utils.FindModuleRoot()
	path := filepath.Join(root, "web", "templates", "posts.html")
	tmpl, err := template.ParseFiles(path)
>>>>>>> structure
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

<<<<<<< HEAD
	tmpl.Execute(w, map[string]interface{}{
		"Posts": posts,
	})
=======
	if err := tmpl.Execute(w, BuildViewData(h.db, r, map[string]interface{}{
		"Posts": posts,
	})); err != nil {
		log.Printf("create_post template execute error: %v", err)
	}
>>>>>>> structure
}

func (h *PostHandler) ListLikedPosts(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("user_id")
	userID, err := uuid.FromString(idStr)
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

	tmpl, err := template.ParseFiles("web/templates/posts.html")
=======
	root, _ := utils.FindModuleRoot()
	path := filepath.Join(root, "web", "templates", "posts.html")
	tmpl, err := template.ParseFiles(path)
>>>>>>> structure
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

<<<<<<< HEAD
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
=======
	if err := tmpl.Execute(w, BuildViewData(h.db, r, map[string]interface{}{
		"Posts": posts,
	})); err != nil {
		log.Printf("posts template execute error: %v", err)
	}
}

// Helper: render create post page with an error
func (h *PostHandler) renderCreatePostError(w http.ResponseWriter, r *http.Request, errorMsg string) {
	root, _ := utils.FindModuleRoot()
	path := filepath.Join(root, "web", "templates", "post.html")
	tmpl, err := template.ParseFiles(path)
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}
	currentUserID, hasCurrentUser := authmiddleware.GetUserID(r)
	if err := tmpl.Execute(w, BuildViewData(h.db, r, map[string]interface{}{
		"Error":          errorMsg,
		"CurrentUserID":  currentUserID,
		"HasCurrentUser": hasCurrentUser,
	})); err != nil {
		log.Printf("create_post template execute error: %v", err)
	}
}
>>>>>>> structure
